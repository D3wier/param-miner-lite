# param-miner-lite

Lightweight hidden parameter discovery tool for bug bounty hunters. Finds undocumented parameters by mining JS files, Wayback Machine archives, and common wordlists, then probes for reflection and behavior changes.

## Features

- **Multi-source discovery** — Extracts parameters from JS files, HTML forms, URL history (Wayback/CommonCrawl), and wordlists
- **Smart probing** — Detects reflected parameters, status code changes, content length differences, and header changes
- **Fast** — Concurrent requests with configurable parallelism
- **Low false-positive rate** — Baseline comparison with statistical significance checks
- **Single binary** — No dependencies, drop it in your PATH
- **Pipeline-friendly** — Reads URLs from stdin, outputs clean results

## Installation

```bash
go install github.com/D3wier/param-miner-lite/cmd/param-miner-lite@latest
```

Or download a binary from [Releases](https://github.com/D3wier/param-miner-lite/releases).

## Usage

```bash
# Basic scan
param-miner-lite -u https://example.com/page

# Scan with custom wordlist
param-miner-lite -u https://example.com/api/v1/user -w params.txt

# Mine params from JS files first
param-miner-lite -u https://example.com/app -js

# Pipeline mode (read URLs from stdin)
cat urls.txt | param-miner-lite -stdin

# Aggressive mode (more params per request)
param-miner-lite -u https://example.com -chunk 50

# Output to file
param-miner-lite -u https://example.com -o results.json
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-u` | | Target URL |
| `-stdin` | false | Read URLs from stdin |
| `-w` | built-in | Custom parameter wordlist |
| `-js` | false | Extract params from linked JS files |
| `-wayback` | false | Pull params from Wayback Machine |
| `-chunk` | 20 | Parameters per request |
| `-threads` | 10 | Concurrent requests |
| `-timeout` | 10 | Request timeout (seconds) |
| `-mc` | all | Match status codes (comma-separated) |
| `-diff` | 10 | Min content-length difference threshold |
| `-headers` | | Custom headers (key:value, comma-separated) |
| `-cookie` | | Cookie header value |
| `-method` | GET | HTTP method |
| `-o` | stdout | Output file (JSON format) |
| `-silent` | false | Suppress banner and info |
| `-v` | false | Verbose output |

## How It Works

1. **Baseline** — Sends a request with a random non-existent parameter to establish baseline response
2. **Discovery** — Collects candidate parameters from configured sources
3. **Chunked probing** — Sends parameters in batches, comparing responses to baseline
4. **Narrowing** — When a chunk triggers a difference, binary-searches to find the specific parameter
5. **Validation** — Confirms findings with individual requests and checks for reflection

## Output

```json
{
  "url": "https://example.com/page",
  "found_params": [
    {
      "name": "debug",
      "type": "reflected",
      "evidence": "parameter value reflected in response body",
      "impact": "high"
    },
    {
      "name": "admin",
      "type": "behavior_change",
      "evidence": "status code changed from 200 to 403",
      "impact": "medium"
    }
  ],
  "total_tested": 2847,
  "requests_made": 156
}
```

## Built-in Wordlist

The tool ships with a curated wordlist of ~3000 common hidden parameters collected from:
- Public bug bounty reports
- Common framework debug/admin parameters
- API versioning and feature flag patterns

## License

MIT License — see [LICENSE](LICENSE)
