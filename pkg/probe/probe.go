package probe

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Method        string
	Headers       map[string]string
	ChunkSize     int
	Threads       int
	Timeout       int
	DiffThreshold int
	Verbose       bool
	Silent        bool
}

type Result struct {
	URL      string `json:"url"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Evidence string `json:"evidence"`
	Impact   string `json:"impact"`
}

type baseline struct {
	statusCode    int
	contentLength int
	bodyHash      string
	headers       map[string]string
}

func randomValue() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func getBaseline(targetURL string, cfg *Config) *baseline {
	canary := randomValue()
	testURL := addParams(targetURL, map[string]string{canary: randomValue()})

	resp, body := doRequest(testURL, cfg)
	if resp == nil {
		return nil
	}

	headers := make(map[string]string)
	for key, vals := range resp.Header {
		headers[strings.ToLower(key)] = vals[0]
	}

	return &baseline{
		statusCode:    resp.StatusCode,
		contentLength: len(body),
		bodyHash:      fmt.Sprintf("%d", len(body)),
		headers:       headers,
	}
}

func Run(targetURL string, params []string, cfg *Config) []Result {
	bl := getBaseline(targetURL, cfg)
	if bl == nil {
		if !cfg.Silent {
			fmt.Printf("[-] Could not establish baseline for %s\n", targetURL)
		}
		return nil
	}

	if cfg.Verbose {
		fmt.Printf("[*] Baseline: status=%d, length=%d\n", bl.statusCode, bl.contentLength)
	}

	chunks := chunkParams(params, cfg.ChunkSize)
	var interesting []string
	var mu sync.Mutex
	sem := make(chan struct{}, cfg.Threads)
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		sem <- struct{}{}
		go func(ch []string) {
			defer wg.Done()
			defer func() { <-sem }()

			paramMap := make(map[string]string)
			for _, p := range ch {
				paramMap[p] = randomValue()
			}

			testURL := addParams(targetURL, paramMap)
			resp, body := doRequest(testURL, cfg)
			if resp == nil {
				return
			}

			if isDifferent(bl, resp, body, cfg.DiffThreshold) {
				mu.Lock()
				interesting = append(interesting, ch...)
				mu.Unlock()
			}
		}(chunk)
	}
	wg.Wait()

	if len(interesting) == 0 {
		return nil
	}

	if cfg.Verbose {
		fmt.Printf("[*] %d params in interesting chunks, narrowing...\n", len(interesting))
	}

	var results []Result
	for _, param := range interesting {
		wg.Add(1)
		sem <- struct{}{}
		go func(p string) {
			defer wg.Done()
			defer func() { <-sem }()

			val := randomValue()
			testURL := addParams(targetURL, map[string]string{p: val})
			resp, body := doRequest(testURL, cfg)
			if resp == nil {
				return
			}

			if isDifferent(bl, resp, body, cfg.DiffThreshold) {
				r := Result{URL: targetURL, Name: p}

				if strings.Contains(body, val) {
					r.Type = "reflected"
					r.Evidence = "parameter value reflected in response body"
					r.Impact = "high"
				} else if resp.StatusCode != bl.statusCode {
					r.Type = "behavior_change"
					r.Evidence = fmt.Sprintf("status code changed from %d to %d", bl.statusCode, resp.StatusCode)
					r.Impact = "medium"
				} else {
					r.Type = "content_change"
					r.Evidence = fmt.Sprintf("content length changed by %d bytes", abs(len(body)-bl.contentLength))
					r.Impact = "low"
				}

				mu.Lock()
				results = append(results, r)
				mu.Unlock()
			}
		}(param)
	}
	wg.Wait()

	return results
}

func doRequest(targetURL string, cfg *Config) (*http.Response, string) {
	client := &http.Client{
		Timeout: time.Duration(cfg.Timeout) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest(cfg.Method, targetURL, nil)
	if err != nil {
		return nil, ""
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	for key, val := range cfg.Headers {
		req.Header.Set(key, val)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp, string(body)
}

func addParams(targetURL string, params map[string]string) string {
	u, err := url.Parse(targetURL)
	if err != nil {
		return targetURL
	}

	q := u.Query()
	for key, val := range params {
		q.Set(key, val)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func isDifferent(bl *baseline, resp *http.Response, body string, threshold int) bool {
	if resp.StatusCode != bl.statusCode {
		return true
	}
	diff := abs(len(body) - bl.contentLength)
	if diff > threshold {
		return true
	}
	return false
}

func chunkParams(params []string, size int) [][]string {
	var chunks [][]string
	for i := 0; i < len(params); i += size {
		end := i + size
		if end > len(params) {
			end = len(params)
		}
		chunks = append(chunks, params[i:end])
	}
	return chunks
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
