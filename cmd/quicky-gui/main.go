// Command quicky-gui serves a local web GUI for controlling QCY earbuds.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/hui1601/Quicky/internal/gui"
	quicky "github.com/hui1601/Quicky/lib"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8787", "HTTP listen address")
	noOpen := flag.Bool("no-open", false, "do not open the browser")
	vendorName := flag.String("vendor", "standard", "default chipset vendor for connections")
	flag.Parse()

	vendor, err := gui.ParseVendor(*vendorName, quicky.VendorStandard)
	if err != nil {
		fmt.Fprintf(os.Stderr, "quicky-gui: %v\n", err)
		os.Exit(2)
	}

	session := gui.NewSession(vendor)
	defer session.Close()

	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "quicky-gui: listen %s: %v\n", *listen, err)
		os.Exit(1)
	}

	url := "http://" + ln.Addr().String()
	srv := &http.Server{
		Handler:           gui.NewHandler(session),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(ln)
	}()

	fmt.Printf("quicky-gui listening on %s\n", url)
	if !*noOpen {
		openBrowser(url)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-sig:
		fmt.Printf("\nshutting down (%s)\n", s)
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "quicky-gui: server: %v\n", err)
			session.Close()
			os.Exit(1)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("quicky-gui: shutdown: %v", err)
	}
	session.Close()
}

// openBrowser makes a best-effort attempt to open the URL. Headless systems
// and missing xdg-open are ignored.
func openBrowser(url string) {
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err == nil {
		_ = cmd.Process.Release()
	}
}
