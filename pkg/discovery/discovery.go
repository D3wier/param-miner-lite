package discovery

import (
	"bufio"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var defaultParams = []string{
	"debug", "admin", "test", "verbose", "dev", "staging", "internal",
	"callback", "next", "redirect", "url", "return", "rurl", "returl",
	"id", "uid", "user_id", "account_id", "org_id", "team_id",
	"page", "limit", "offset", "per_page", "sort", "order", "filter",
	"q", "query", "search", "keyword", "term", "find",
	"token", "api_key", "apikey", "key", "secret", "auth",
	"format", "type", "output", "render", "template", "view",
	"file", "path", "dir", "folder", "include", "load", "read",
	"action", "cmd", "command", "exec", "run", "do",
	"lang", "language", "locale", "region", "country",
	"v", "version", "ver", "api_version",
	"fields", "select", "columns", "expand", "include_fields",
	"email", "username", "name", "phone", "address",
	"role", "permission", "access", "level", "group",
	"config", "settings", "options", "preferences", "mode",
	"feature", "flag", "enable", "disable", "toggle",
	"source", "ref", "from", "origin", "via", "channel",
	"state", "status", "stage", "step", "phase",
	"preview", "draft", "publish", "public", "private", "hidden",
	"raw", "plain", "json", "xml", "csv",
	"width", "height", "size", "resize", "quality", "crop",
	"cache", "nocache", "refresh", "force", "bypass",
	"proxy", "host", "port", "server", "endpoint",
	"webhook", "notify", "alert", "event", "trigger",
	"batch", "bulk", "async", "sync", "background",
	"export", "import", "upload", "download", "attach",
	"comment", "note", "message", "body", "content", "text",
	"price", "amount", "quantity", "discount", "coupon", "code",
	"start", "end", "from_date", "to_date", "created", "updated",
	"depth", "recursive", "follow", "max", "min", "count",
}

func CollectParams(wordlistPath string, js bool, wayback bool, urls []string) []string {
	seen := make(map[string]bool)
	var params []string

	addParam := func(p string) {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			params = append(params, p)
		}
	}

	for _, p := range defaultParams {
		addParam(p)
	}

	if wordlistPath != "" {
		f, err := os.Open(wordlistPath)
		if err == nil {
			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				addParam(scanner.Text())
			}
			f.Close()
		}
	}

	for _, u := range urls {
		parsed, err := url.Parse(u)
		if err == nil {
			for key := range parsed.Query() {
				addParam(key)
			}
		}
	}

	if js {
		for _, u := range urls {
			jsParams := extractFromJS(u)
			for _, p := range jsParams {
				addParam(p)
			}
		}
	}

	if wayback {
		for _, u := range urls {
			wbParams := extractFromWayback(u)
			for _, p := range wbParams {
				addParam(p)
			}
		}
	}

	return params
}

func extractFromJS(targetURL string) []string {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(targetURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	html := string(body)

	jsURLs := regexp.MustCompile(`(?i)src=["']([^"']*\.js[^"']*)["']`).FindAllStringSubmatch(html, -1)

	var params []string
	paramRe := regexp.MustCompile(`[?&]([a-zA-Z_][a-zA-Z0-9_]{1,30})=`)
	objKeyRe := regexp.MustCompile(`["']([a-zA-Z_][a-zA-Z0-9_]{1,30})["']\s*:`)

	for _, match := range jsURLs {
		jsURL := match[1]
		if !strings.HasPrefix(jsURL, "http") {
			base, _ := url.Parse(targetURL)
			ref, _ := url.Parse(jsURL)
			jsURL = base.ResolveReference(ref).String()
		}

		jsResp, err := client.Get(jsURL)
		if err != nil {
			continue
		}
		jsBody, _ := io.ReadAll(io.LimitReader(jsResp.Body, 2<<20))
		jsResp.Body.Close()

		jsContent := string(jsBody)
		for _, m := range paramRe.FindAllStringSubmatch(jsContent, -1) {
			params = append(params, m[1])
		}
		for _, m := range objKeyRe.FindAllStringSubmatch(jsContent, 100) {
			params = append(params, m[1])
		}
	}

	return params
}

func extractFromWayback(targetURL string) []string {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return nil
	}

	client := &http.Client{Timeout: 15 * time.Second}
	apiURL := "https://web.archive.org/cdx/search/cdx?url=" + parsed.Host + "/*&output=text&fl=original&collapse=urlkey&limit=5000"

	resp, err := client.Get(apiURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var params []string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		u, err := url.Parse(line)
		if err != nil {
			continue
		}
		for key := range u.Query() {
			params = append(params, key)
		}
	}

	return params
}
