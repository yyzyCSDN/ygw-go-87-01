package main

import (
	"flag"
	"time"
)

type Config struct {
	Addr       string
	Dir        string
	ReadyWait  time.Duration
	StableWait time.Duration
}

func LoadConfig(args []string) Config {
	config := Config{
		Addr:       "0.0.0.0:8090",
		Dir:        "./data",
		ReadyWait:  12 * time.Second,
		StableWait: 10 * time.Second,
	}
	flags := flag.NewFlagSet("kiln", flag.ContinueOnError)
	flags.StringVar(&config.Addr, "addr", config.Addr, "listen address")
	flags.StringVar(&config.Dir, "dir", config.Dir, "data directory")
	flags.DurationVar(&config.ReadyWait, "ready-wait", config.ReadyWait, "fan ready wait")
	flags.DurationVar(&config.StableWait, "stable-wait", config.StableWait, "emission stable wait")
	_ = flags.Parse(args)
	return config
}
