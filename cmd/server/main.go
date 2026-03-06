package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/nacolis/ssh_portfolio/internal/server"
)

func main() {
	cfg := server.DefaultConfig()

	flag.StringVar(&cfg.Host, "host", cfg.Host, "listen host")
	flag.IntVar(&cfg.Port, "port", cfg.Port, "listen port")
	flag.StringVar(&cfg.HostKeyDir, "key-dir", cfg.HostKeyDir, "directory for SSH host keys")
	flag.Parse()

	fmt.Printf(`
  ┌──────────────────────────────────────┐
  │  ssh portfolio                       │
  │  ssh -p %d localhost                 │
  └──────────────────────────────────────┘
`, cfg.Port)

	if err := server.Start(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
