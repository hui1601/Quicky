package main

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

func audioLanguageCommand(args []string) (deviceAction, error) {
	const usage = "audio-language <language>"
	if err := checkArgs(args, 1, -1, usage); err != nil {
		return nil, err
	}
	lang := strings.Join(args, " ")
	if lang == "" || len([]byte(lang)) > 255 {
		return nil, usagef("usage: quicky device <mac> %s\nlanguage must be 1-255 bytes", usage)
	}
	return func(c *quicky.Client) error {
		if err := c.SetAudioLanguage(lang); err != nil {
			return err
		}
		fmt.Printf("Audio language set to %s\n", lang)
		return nil
	}, nil
}

func musicStatusCommand(args []string) (deviceAction, error) {
	const usage = "music-status <id> <playing|paused> [playMode]"
	if err := checkArgs(args, 2, 3, usage); err != nil {
		return nil, err
	}
	id, err := parseUint32(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nid: %v", usage, err)
	}
	playing, err := parsePlayState(args[1])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	playMode := byte(0)
	if len(args) == 3 {
		playMode, err = parseByte(args[2])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nplayMode: %v", usage, err)
		}
	}
	return func(c *quicky.Client) error {
		if err := c.SetMusicStatus(id, playing, playMode); err != nil {
			return err
		}
		fmt.Printf("Music status sent (id=%d, playing=%v, playMode=%d)\n", id, playing, playMode)
		return nil
	}, nil
}

func musicInfoCommand(args []string) (deviceAction, error) {
	const usage = "music-info <startToneId> <musicId>:<total>..."
	if err := checkArgs(args, 2, -1, usage); err != nil {
		return nil, err
	}
	startID, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nstartToneId: %v", usage, err)
	}
	if len(args)-1 > 42 {
		return nil, usagef("usage: quicky device <mac> %s\nat most 42 files fit in one command", usage)
	}
	files := make([]quicky.MusicFile, 0, len(args)-1)
	for _, arg := range args[1:] {
		parts := strings.Split(arg, ":")
		if len(parts) != 2 {
			return nil, usagef("usage: quicky device <mac> %s\ninvalid file %q (expected musicId:total)", usage, arg)
		}
		id, err := parseUint32(parts[0])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nmusicId: %v", usage, err)
		}
		total, err := parseUint16(parts[1])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\ntotal: %v", usage, err)
		}
		files = append(files, quicky.MusicFile{MusicID: id, Total: total})
	}
	return func(c *quicky.Client) error {
		if err := c.SetMusicInfo(startID, files); err != nil {
			return err
		}
		fmt.Printf("Music info sent (start=%d, files=%d)\n", startID, len(files))
		return nil
	}, nil
}

func musicControlCommand(args []string) (deviceAction, error) {
	const usage = "music-control <0-255>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	action, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.MusicControl(quicky.MusicAction(action)); err != nil {
			return err
		}
		fmt.Printf("Music control action 0x%02X sent\n", action)
		return nil
	}, nil
}
