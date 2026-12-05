package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func runScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	timeout := fs.Duration("timeout", 10*time.Second, "scan duration")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printScanUsage(os.Stdout)
			return nil
		}
		return usagef("usage: quicky scan [--timeout 10s]\n%v", err)
	}
	if fs.NArg() != 0 {
		return usagef("usage: quicky scan [--timeout 10s]")
	}
	if *timeout <= 0 {
		return usagef("usage: quicky scan [--timeout 10s]\ntimeout must be positive")
	}

	if err := quicky.MustEnable(); err != nil {
		return fmt.Errorf("enable Bluetooth: %w", err)
	}

	scanner := quicky.NewScanner()
	fmt.Println("Scanning for QCY devices...")

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	found := make(map[string]bool)
	errCh := make(chan error, 1)
	go func() {
		errCh <- scanner.Scan(func(result quicky.ScanResult) {
			addr := result.Address.String()
			if found[addr] {
				return
			}
			found[addr] = true
			printScanResult(result)
		})
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		return nil
	case <-ctx.Done():
		return stopScan(scanner)
	case <-sigCh:
		return stopScan(scanner)
	}
}

func stopScan(scanner *quicky.Scanner) error {
	if err := scanner.StopScan(); err != nil {
		return fmt.Errorf("stop scan: %w", err)
	}
	return nil
}

func printScanResult(result quicky.ScanResult) {
	fmt.Printf("[%s] RSSI: %d", result.Address.String(), result.RSSI)
	if product, ok := result.GetProductInfo(); ok {
		fmt.Printf(" | Model: %s", product.Title)
	}
	if result.Advertisement != nil {
		fmt.Printf(" | Battery: L:%d%% R:%d%% Case:%d%%",
			result.Advertisement.LeftBattery,
			result.Advertisement.RightBattery,
			result.Advertisement.BoxBattery)
		if result.Vendor != quicky.VendorStandard && result.Vendor != quicky.VendorUnknown {
			fmt.Printf(" | Vendor: %s", result.Vendor)
		}
	}
	fmt.Println()
}

func printScanUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: quicky scan [--timeout 10s]")
	fmt.Fprintln(w, "Scan for nearby QCY devices. Ctrl-C stops the scan early.")
}
