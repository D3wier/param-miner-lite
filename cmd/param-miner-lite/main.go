package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/D3wier/param-miner-lite/pkg/discovery"
	"github.com/D3wier/param-miner-lite/pkg/probe"
)

var banner = `
  ____                           __  __ _
 |  _ \ __ _ _ __ __ _ _ __ ___|  \/  (_)_ __   ___ _ __
 | |_) / _' | '__/ _' | '_ ' _ \ |\/| | | '_ \ / _ \ '__|
 |  __/ (_| | | | (_| | | | | | | |  | | | | | |  __/ |
 |_|   \__,_|_|  \__,_|_| |_| |_|_|  |_|_|_| |_|\___|_|   lite
`

type Config struct {
	URL       string
	Stdin     bool
	Wordlist  string
	JS        bool
	Wayback   bool
	Chunk     int
	Threads   int
	Timeout   int
	MatchCode string
	Diff      int
	Headers   string
	Cookie    string
	Method    string
	Output    string
	Silent    bool
	Verbose   bool
}

func main() {
	cfg := &Config{}
	flag.StringVar(&cfg.URL, "u", "", "Target URL")
	flag.BoolVar(&cfg.Stdin, "stdin", false, "Read URLs from stdin")
	flag.StringVar(&cfg.Wordlist, "w", "", "Custom parameter wordlist")
	flag.BoolVar(&cfg.JS, "js", false, "Extract params from JS files")
	flag.BoolVar(&cfg.Wayback, "wayback", false, "Pull params from Wayback Machine")
	flag.IntVar(&cfg.Chunk, "chunk", 20, "Parameters per request")
	flag.IntVar(&cfg.Threads, "threads", 10, "Concurrent requests")
	flag.IntVar(&cfg.Timeout, "timeout", 10, "Request timeout (seconds)")
	flag.StringVar(&cfg.MatchCode, "mc", "", "Match status codes")
	flag.IntVar(&cfg.Diff, "diff", 10, "Min content-length difference threshold")
	flag.StringVar(&cfg.Headers, "headers", "", "Custom headers (key:value)")
	flag.StringVar(&cfg.Cookie, "cookie", "", "Cookie header")
	flag.StringVar(&cfg.Method, "method", "GET", "HTTP method")
	flag.StringVar(&cfg.Output, "o", "", "Output file (JSON)")
	flag.BoolVar(&cfg.Silent, "silent", false, "Suppress banner")
	flag.BoolVar(&cfg.Verbose, "v", false, "Verbose output")
	flag.Parse()

	if !cfg.Silent {
		fmt.Print(banner)
	}

	var urls []string
	if cfg.Stdin {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				urls = append(urls, line)
			}
		}
	} else if cfg.URL != "" {
		urls = append(urls, cfg.URL)
	} else {
		fmt.Fprintln(os.Stderr, "Error: provide -u <url> or -stdin")
		os.Exit(1)
	}

	headers := make(map[string]string)
	if cfg.Cookie != "" {
		headers["Cookie"] = cfg.Cookie
	}
	if cfg.Headers != "" {
		for _, h := range strings.Split(cfg.Headers, ",") {
			parts := strings.SplitN(h, ":", 2)
			if len(parts) == 2 {
				headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
	}

	params := discovery.CollectParams(cfg.Wordlist, cfg.JS, cfg.Wayback, urls)

	if !cfg.Silent {
		fmt.Printf("[*] Collected %d candidate parameters\n", len(params))
	}

	probeConfig := &probe.Config{
		Method:    cfg.Method,
		Headers:   headers,
		ChunkSize: cfg.Chunk,
		Threads:   cfg.Threads,
		Timeout:   cfg.Timeout,
		DiffThreshold: cfg.Diff,
		Verbose:   cfg.Verbose,
		Silent:    cfg.Silent,
	}

	var allResults []probe.Result
	for _, u := range urls {
		results := probe.Run(u, params, probeConfig)
		allResults = append(allResults, results...)
	}

	if cfg.Output != "" {
		data, _ := json.MarshalIndent(allResults, "", "  ")
		os.WriteFile(cfg.Output, data, 0644)
		if !cfg.Silent {
			fmt.Printf("[+] Results written to %s\n", cfg.Output)
		}
	} else {
		for _, r := range allResults {
			fmt.Printf("[+] FOUND: %s (type: %s) — %s\n", r.Name, r.Type, r.Evidence)
		}
	}

	if !cfg.Silent {
		fmt.Printf("\n[*] Done. Found %d hidden parameters.\n", len(allResults))
	}
}
