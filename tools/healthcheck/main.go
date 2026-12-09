package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type IndexFile struct {
	ExtensionList struct {
		Extensions []IndexExtension `json:"extensions"`
	} `json:"extensionList"`
}

type IndexExtension struct {
	Name           string        `json:"name"`
	PackageName    string        `json:"packageName"`
	VersionName    string        `json:"versionName"`
	ContentWarning string        `json:"contentWarning"`
	Sources        []IndexSource `json:"sources"`
}

type IndexSource struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Language   string   `json:"language"`
	HomeURL    string   `json:"homeUrl"`
	MirrorURLs []string `json:"mirrorUrls"`
}

type URLCheckResult struct {
	URL       string `json:"url"`
	FinalURL  string `json:"finalUrl,omitempty"`
	Status    string `json:"status"`
	HTTPCode  int    `json:"httpCode,omitempty"`
	WAF       string `json:"waf,omitempty"`
	LatencyMs int64  `json:"latencyMs,omitempty"`
	Error     string `json:"error,omitempty"`
}

type ExtensionReport struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	PackageName    string           `json:"packageName,omitempty"`
	SourcePath     string           `json:"sourcePath"`
	Theme          string           `json:"theme,omitempty"`
	ContentWarning string           `json:"contentWarning,omitempty"`
	Languages      []string         `json:"languages"`
	Status         string           `json:"status"`
	URLs           []URLCheckResult `json:"urls"`
}

type ThemeCount struct {
	Theme       string `json:"theme"`
	Total       int    `json:"total"`
	Up          int    `json:"up"`
	UpProtected int    `json:"upProtected"`
	Down        int    `json:"down"`
}

type HealthReport struct {
	GeneratedAt      string            `json:"generatedAt"`
	ExtensionsSource string            `json:"extensionsSource"`
	IndexJSON        string            `json:"indexJson"`
	Summary          Summary           `json:"summary"`
	TopLiveThemes    []ThemeCount      `json:"topLiveThemes"`
	Extensions       []ExtensionReport `json:"extensions"`
}

type Summary struct {
	TotalExtensions          int            `json:"totalExtensions"`
	TotalUniqueURLsChecked   int            `json:"totalUniqueUrlsChecked"`
	ExtensionsByStatus       map[string]int `json:"extensionsByStatus"`
	URLsByStatus             map[string]int `json:"urlsByStatus"`
	ExtensionsWithTheme      int            `json:"extensionsWithTheme"`
	ExtensionsCustom         int            `json:"extensionsCustom"`
	LiveExtensionsWithTheme  int            `json:"liveExtensionsWithTheme"`
	LiveExtensionsCustom     int            `json:"liveExtensionsCustom"`
	LiveExtensionsSafeOrMix  int            `json:"liveExtensionsSafeOrMixed"`
	LiveExtensionsNSFW       int            `json:"liveExtensionsNsfw"`
	DurationSeconds          float64        `json:"durationSeconds"`
}

var (
	reName           = regexp.MustCompile(`(?m)^\s*name\s*=\s*"([^"]+)"`)
	reTheme          = regexp.MustCompile(`(?m)^\s*theme\s*=\s*"([^"]+)"`)
	reContentWarning = regexp.MustCompile(`(?m)^\s*contentWarning\s*=\s*ContentWarning\.([A-Z_]+)`)
	reBaseURL        = regexp.MustCompile(`(?m)baseUrl\s*=\s*"(https?://[^"]+)"`)
	reCustomURL      = regexp.MustCompile(`(?m)custom\(\s*"(https?://[^"]+)"\s*\)`)
)

func main() {
	extSourceDir := flag.String("source", "/Volumes/SSD/Projects/extensions-source", "path to extensions-source repo")
	indexPath := flag.String("index", "/Volumes/SSD/Projects/extensions/index.json", "path to extensions index.json")
	outPath := flag.String("out", "/Volumes/SSD/Projects/peko/data/sources-health.json", "output JSON path")
	concurrency := flag.Int("concurrency", 100, "max concurrent HTTP checks")
	timeoutSec := flag.Int("timeout", 12, "per-request timeout in seconds")
	flag.Parse()

	start := time.Now()

	// 1. Load index.json for resolved packageName, languages, homeUrls, mirrors
	indexByKey := make(map[string]IndexExtension)
	indexByPkg := make(map[string]IndexExtension)
	if data, err := os.ReadFile(*indexPath); err == nil {
		var idx IndexFile
		if err := json.Unmarshal(data, &idx); err == nil {
			for _, ext := range idx.ExtensionList.Extensions {
				indexByPkg[ext.PackageName] = ext
				// eu.kanade.tachiyomi.extension.<lang>.<slug>
				parts := strings.Split(ext.PackageName, ".")
				if len(parts) >= 2 {
					key := parts[len(parts)-2] + "/" + parts[len(parts)-1]
					indexByKey[key] = ext
				}
			}
		}
	}

	// 2. Walk extensions-source/src/<lang>/<slug>
	pattern := filepath.Join(*extSourceDir, "src", "*", "*")
	dirs, err := filepath.Glob(pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "glob error: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(dirs)

	type pendingExt struct {
		report ExtensionReport
		urls   []string
	}

	var pending []pendingExt
	uniqueURLs := make(map[string]struct{})

	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		rel, _ := filepath.Rel(*extSourceDir, dir)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) < 3 {
			continue
		}
		langDir := parts[1]
		slug := parts[2]
		id := langDir + "/" + slug

		gradlePath := filepath.Join(dir, "build.gradle.kts")
		if _, err := os.Stat(gradlePath); err != nil {
			gradlePath = filepath.Join(dir, "build.gradle")
		}
		gradleBytes, _ := os.ReadFile(gradlePath)
		gradleText := string(gradleBytes)

		name := slug
		if m := reName.FindStringSubmatch(gradleText); len(m) > 1 {
			name = m[1]
		}
		theme := ""
		if m := reTheme.FindStringSubmatch(gradleText); len(m) > 1 {
			theme = m[1]
		}
		cw := ""
		if m := reContentWarning.FindStringSubmatch(gradleText); len(m) > 1 {
			cw = "CONTENT_WARNING_" + m[1]
		}

		urlSet := make(map[string]struct{})
		langSet := make(map[string]struct{})
		pkgName := ""

		// Match with index.json
		if idxExt, ok := indexByKey[id]; ok {
			pkgName = idxExt.PackageName
			if idxExt.Name != "" {
				name = idxExt.Name
			}
			if idxExt.ContentWarning != "" {
				cw = idxExt.ContentWarning
			}
			for _, s := range idxExt.Sources {
				if s.Language != "" {
					langSet[s.Language] = struct{}{}
				}
				if s.HomeURL != "" {
					urlSet[strings.TrimRight(s.HomeURL, "/")] = struct{}{}
				}
				for _, mu := range s.MirrorURLs {
					if mu != "" {
						urlSet[strings.TrimRight(mu, "/")] = struct{}{}
					}
				}
			}
		}

		// Also extract URLs directly from build.gradle.kts as fallback
		if len(urlSet) == 0 {
			for _, m := range reBaseURL.FindAllStringSubmatch(gradleText, -1) {
				if len(m) > 1 {
					urlSet[strings.TrimRight(m[1], "/")] = struct{}{}
				}
			}
			for _, m := range reCustomURL.FindAllStringSubmatch(gradleText, -1) {
				if len(m) > 1 {
					urlSet[strings.TrimRight(m[1], "/")] = struct{}{}
				}
			}
		}
		if len(langSet) == 0 {
			langSet[langDir] = struct{}{}
		}

		var langs []string
		for l := range langSet {
			langs = append(langs, l)
		}
		sort.Strings(langs)

		var extURLs []string
		for u := range urlSet {
			extURLs = append(extURLs, u)
			if !isSelfHosted(u) {
				uniqueURLs[u] = struct{}{}
			}
		}
		sort.Strings(extURLs)

		pending = append(pending, pendingExt{
			report: ExtensionReport{
				ID:             id,
				Name:           name,
				PackageName:    pkgName,
				SourcePath:     filepath.ToSlash(rel),
				Theme:          theme,
				ContentWarning: cw,
				Languages:      langs,
			},
			urls: extURLs,
		})
	}

	fmt.Printf("Found %d extensions, %d unique external URLs to check...\n", len(pending), len(uniqueURLs))

	// 3. Check all unique URLs concurrently
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   8 * time.Second,
			KeepAlive: 15 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: time.Duration(*timeoutSec) * time.Second,
		MaxIdleConns:          *concurrency * 2,
		MaxIdleConnsPerHost:   4,
		DisableKeepAlives:     true,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   time.Duration(*timeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}

	urlList := make([]string, 0, len(uniqueURLs))
	for u := range uniqueURLs {
		urlList = append(urlList, u)
	}
	sort.Strings(urlList)

	results := make(map[string]URLCheckResult, len(urlList))
	var resMu sync.Mutex
	var completed int64

	jobs := make(chan string, len(urlList))
	for _, u := range urlList {
		jobs <- u
	}
	close(jobs)

	var wg sync.WaitGroup
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobs {
				r := checkURL(client, target)
				resMu.Lock()
				results[target] = r
				resMu.Unlock()
				done := atomic.AddInt64(&completed, 1)
				if done%250 == 0 || int(done) == len(urlList) {
					fmt.Printf("Checked %d/%d URLs (%.1fs)\n", done, len(urlList), time.Since(start).Seconds())
				}
			}
		}()
	}
	wg.Wait()

	// 4. Assemble report and summary
	extStatusCounts := make(map[string]int)
	urlStatusCounts := make(map[string]int)
	themeMap := make(map[string]*ThemeCount)

	for _, r := range results {
		urlStatusCounts[r.Status]++
	}

	var reports []ExtensionReport
	withTheme := 0
	custom := 0
	liveWithTheme := 0
	liveCustom := 0
	liveSafeOrMix := 0
	liveNSFW := 0

	for _, p := range pending {
		rep := p.report
		if len(p.urls) == 0 {
			rep.Status = "no_url"
		} else {
			for _, u := range p.urls {
				if isSelfHosted(u) {
					rep.URLs = append(rep.URLs, URLCheckResult{
						URL:    u,
						Status: "self_hosted",
					})
				} else {
					rep.URLs = append(rep.URLs, results[u])
				}
			}
			rep.Status = aggregateStatus(rep.URLs)
		}

		extStatusCounts[rep.Status]++
		isLive := rep.Status == "up" || rep.Status == "up_protected"

		if rep.Theme != "" {
			withTheme++
			if isLive {
				liveWithTheme++
			}
			tc, ok := themeMap[rep.Theme]
			if !ok {
				tc = &ThemeCount{Theme: rep.Theme}
				themeMap[rep.Theme] = tc
			}
			tc.Total++
			switch rep.Status {
			case "up":
				tc.Up++
			case "up_protected":
				tc.UpProtected++
			default:
				tc.Down++
			}
		} else {
			custom++
			if isLive {
				liveCustom++
			}
		}

		if isLive {
			if rep.ContentWarning == "CONTENT_WARNING_NSFW" {
				liveNSFW++
			} else {
				liveSafeOrMix++
			}
		}

		reports = append(reports, rep)
	}

	var themes []ThemeCount
	for _, tc := range themeMap {
		themes = append(themes, *tc)
	}
	sort.Slice(themes, func(i, j int) bool {
		li := themes[i].Up + themes[i].UpProtected
		lj := themes[j].Up + themes[j].UpProtected
		if li != lj {
			return li > lj
		}
		return themes[i].Total > themes[j].Total
	})

	final := HealthReport{
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		ExtensionsSource: *extSourceDir,
		IndexJSON:        *indexPath,
		Summary: Summary{
			TotalExtensions:         len(reports),
			TotalUniqueURLsChecked:  len(urlList),
			ExtensionsByStatus:      extStatusCounts,
			URLsByStatus:            urlStatusCounts,
			ExtensionsWithTheme:     withTheme,
			ExtensionsCustom:        custom,
			LiveExtensionsWithTheme: liveWithTheme,
			LiveExtensionsCustom:    liveCustom,
			LiveExtensionsSafeOrMix: liveSafeOrMix,
			LiveExtensionsNSFW:      liveNSFW,
			DurationSeconds:         time.Since(start).Seconds(),
		},
		TopLiveThemes: themes,
		Extensions:    reports,
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir error: %v\n", err)
		os.Exit(1)
	}
	outBytes, err := json.MarshalIndent(final, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal error: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, outBytes, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSaved report to %s in %.1fs\n", *outPath, time.Since(start).Seconds())
	sumBytes, _ := json.MarshalIndent(final.Summary, "", "  ")
	fmt.Println(string(sumBytes))
}

func isSelfHosted(raw string) bool {
	if strings.HasPrefix(raw, "smb://") {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "127.0.0.1" || h == "localhost" || h == "0.0.0.0" || strings.HasPrefix(h, "192.168.")
}

func checkURL(client *http.Client, target string) URLCheckResult {
	t0 := time.Now()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	if err != nil {
		return URLCheckResult{URL: target, Status: "invalid_url", Error: err.Error()}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	lat := time.Since(t0).Milliseconds()
	if err != nil {
		return URLCheckResult{
			URL:       target,
			Status:    classifyNetError(err),
			LatencyMs: lat,
			Error:     truncate(err.Error(), 180),
		}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	bodyLower := strings.ToLower(string(bodyBytes))
	server := strings.ToLower(resp.Header.Get("Server"))
	cfMitigated := strings.ToLower(resp.Header.Get("Cf-Mitigated"))
	finalURL := resp.Request.URL.String()
	if strings.TrimRight(finalURL, "/") == strings.TrimRight(target, "/") {
		finalURL = ""
	}

	waf := detectWAF(server, cfMitigated, bodyLower, resp.StatusCode)

	status := "down"
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 400:
		if waf != "" && (strings.Contains(bodyLower, "just a moment") || strings.Contains(bodyLower, "attention required") || strings.Contains(bodyLower, "cf-browser-verification")) {
			status = "up_protected"
		} else {
			status = "up"
		}
	case resp.StatusCode == 403 || resp.StatusCode == 429 || resp.StatusCode == 503:
		if waf != "" {
			status = "up_protected"
		} else if resp.StatusCode == 503 {
			status = "server_error"
		} else {
			status = "client_error"
		}
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		status = "client_error"
	case resp.StatusCode >= 500:
		status = "server_error"
	}

	return URLCheckResult{
		URL:       target,
		FinalURL:  finalURL,
		Status:    status,
		HTTPCode:  resp.StatusCode,
		WAF:       waf,
		LatencyMs: lat,
	}
}

func detectWAF(server, cfMitigated, bodyLower string, code int) string {
	if cfMitigated == "challenge" ||
		strings.Contains(bodyLower, "just a moment...") ||
		strings.Contains(bodyLower, "cf-browser-verification") ||
		strings.Contains(bodyLower, "challenges.cloudflare.com") ||
		(strings.Contains(server, "cloudflare") && (code == 403 || code == 503 || code == 429)) {
		return "cloudflare"
	}
	if strings.Contains(server, "ddos-guard") || strings.Contains(bodyLower, "ddos-guard") {
		return "ddos-guard"
	}
	if strings.Contains(server, "sucuri") || strings.Contains(bodyLower, "sucuri website firewall") {
		return "sucuri"
	}
	if strings.Contains(bodyLower, "akamaighost") || strings.Contains(server, "akamaighost") {
		return "akamai"
	}
	return ""
}

func classifyNetError(err error) string {
	msg := strings.ToLower(err.Error())
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) || strings.Contains(msg, "no such host") || strings.Contains(msg, "server misbehaving") {
		return "dns_error"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() || strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "timeout") {
		return "timeout"
	}
	if strings.Contains(msg, "x509:") || strings.Contains(msg, "tls:") || strings.Contains(msg, "certificate") {
		return "tls_error"
	}
	return "connection_error"
}

func aggregateStatus(urls []URLCheckResult) string {
	priority := map[string]int{
		"up":               1,
		"up_protected":     2,
		"self_hosted":      3,
		"client_error":     4,
		"server_error":     5,
		"tls_error":        6,
		"timeout":          7,
		"connection_error": 8,
		"dns_error":        9,
		"invalid_url":      10,
	}
	best := "no_url"
	bestP := 999
	for _, u := range urls {
		p := priority[u.Status]
		if p == 0 {
			p = 50
		}
		if p < bestP {
			bestP = p
			best = u.Status
		}
	}
	return best
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
