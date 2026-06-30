package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	interval := fs.Duration("interval", 5*time.Second, "delay between polling rounds")
	timeout := fs.Duration("timeout", 3*time.Second, "per-request timeout")
	once := fs.Bool("once", false, "run one polling round and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: healthpoll endpoints.ini --interval 5s")
		return 2
	}
	if *interval < 0 || *timeout <= 0 {
		fmt.Fprintln(stderr, "interval must be non-negative and timeout positive")
		return 2
	}
	cfg, err := LoadConfig(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "config: %v\n", err)
		return 1
	}
	p := NewPoller(&http.Client{Timeout: *timeout})
	for {
		results := p.PollAll(context.Background(), cfg)
		RenderTable(stdout, results)
		if *once || *interval == 0 {
			break
		}
		time.Sleep(*interval)
	}
	return 0
}
