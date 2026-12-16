package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	depsDevPurlBatchURL  = "https://api.deps.dev/v3alpha/purlbatch"
	depsDevSinglePurlURL = "https://api.deps.dev/v3alpha/purl/"
	eolPurlIndexURL      = "https://endoflife.date/api/v1/identifiers/purl"
	eolProductsURL       = "https://endoflife.date/api/v1/products/"
	maxRespBytes         = 16 << 20
	batchSize            = 100
)

// Ecosystems supported by deps.dev PURL endpoints
var depsDevSupportedEco = map[string]bool{
	"cargo":    true,
	"golang":   true,
	"maven":    true,
	"npm":      true,
	"nuget":    true,
	"pypi":     true,
	"rubygems": true,
}

// --- SBOM parsing (SPDX 2.x + CycloneDX) ---

type spdxDoc struct {
	SPDXVersion string `json:"spdxVersion"`
	Packages    []struct {
		Name         string `json:"name"`
		VersionInfo  string `json:"versionInfo"`
		ExternalRefs []struct {
			ReferenceType    string `json:"referenceType"`
			ReferenceLocator string `json:"referenceLocator"`
		} `json:"externalRefs"`
	} `json:"packages"`
}

type cdxDoc struct {
	BOMFormat  string `json:"bomFormat"`
	Components []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		PURL    string `json:"purl"`
	} `json:"components"`
}

type sbomSummary struct {
	File        string
	Format      string
	TotalPkgs   int
	MissingPURL int
	UniquePURLs []string
	ByEcosystem map[string]int
}

func loadSBOM(path string) (*sbomSummary, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	s := &sbomSummary{
		File:        filepath.Base(path),
		ByEcosystem: make(map[string]int),
	}
	seen := make(map[string]struct{})

	var spdx spdxDoc
	if err := json.Unmarshal(data, &spdx); err == nil && (spdx.SPDXVersion != "" || len(spdx.Packages) > 0) {
		s.Format = "SPDX"
		s.TotalPkgs = len(spdx.Packages)
		for _, pkg := range spdx.Packages {
			found := ""
			for _, ref := range pkg.ExternalRefs {
				if ref.ReferenceType == "purl" && strings.HasPrefix(ref.ReferenceLocator, "pkg:") {
					found = strings.TrimSpace(ref.ReferenceLocator)
					break
				}
			}
			if found == "" {
				s.MissingPURL++
				continue
			}
			if _, ok := seen[found]; !ok {
				seen[found] = struct{}{}
				s.UniquePURLs = append(s.UniquePURLs, found)
				s.ByEcosystem[purlEcosystem(found)]++
			}
		}
		sort.Strings(s.UniquePURLs)
		return s, nil
	}

	var cdx cdxDoc
	if err := json.Unmarshal(data, &cdx); err == nil && (cdx.BOMFormat != "" || len(cdx.Components) > 0) {
		s.Format = "CycloneDX"
		s.TotalPkgs = len(cdx.Components)
		for _, comp := range cdx.Components {
			p := strings.TrimSpace(comp.PURL)
			if !strings.HasPrefix(p, "pkg:") {
				s.MissingPURL++
				continue
			}
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				s.UniquePURLs = append(s.UniquePURLs, p)
				s.ByEcosystem[purlEcosystem(p)]++
			}
		}
		sort.Strings(s.UniquePURLs)
		return s, nil
	}

	return nil, fmt.Errorf("unrecognized SBOM JSON format in %s", path)
}

func purlEcosystem(purl string) string {
	rest := strings.TrimPrefix(purl, "pkg:")
	if idx := strings.IndexByte(rest, '/'); idx > 0 {
		return strings.ToLower(rest[:idx])
	}
	return "unknown"
}

func basePURL(purl string) string {
	p := purl
	if idx := strings.IndexByte(p, '#'); idx >= 0 {
		p = p[:idx]
	}
	if idx := strings.IndexByte(p, '?'); idx >= 0 {
		p = p[:idx]
	}
	if idx := strings.LastIndexByte(p, '@'); idx >= 0 {
		p = p[:idx]
	}
	return p
}

func purlShortName(purl string) string {
	b := basePURL(purl)
	if idx := strings.LastIndexByte(b, '/'); idx >= 0 && idx+1 < len(b) {
		return strings.ToLower(b[idx+1:])
	}
	return ""
}

// --- deps.dev client (purlbatch + single-PURL fallback on 400) ---

type purlBatchReq struct {
	Requests  []purlReqItem `json:"requests"`
	PageToken string        `json:"pageToken,omitempty"`
}

type purlReqItem struct {
	PURL string `json:"purl"`
}

type depsVersion struct {
	VersionKey struct {
		System  string `json:"system"`
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"versionKey"`
	PublishedAt  string   `json:"publishedAt"`
	IsDefault    bool     `json:"isDefault"`
	IsDeprecated bool     `json:"isDeprecated"`
	Licenses     []string `json:"licenses"`
}

type depsPackage struct {
	PackageKey struct {
		System string `json:"system"`
		Name   string `json:"name"`
	} `json:"packageKey"`
}

type purlResult struct {
	Version *depsVersion `json:"version"`
	Package *depsPackage `json:"package"`
}

type purlBatchResp struct {
	Responses []struct {
		Request struct {
			PURL string `json:"purl"`
		} `json:"request"`
		Result *purlResult `json:"result"`
	} `json:"responses"`
	NextPageToken string `json:"nextPageToken"`
}

type depsDevStats struct {
	TotalUnique      int
	UnsupportedEco   int
	UnsupportedMap   map[string]int
	Queried          int
	VersionResolved  int
	PackageOnly      int
	NotFound         int
	InvalidPURL      int
	NotEvaluated     int
	BatchFallbacks   int
	HasPublishedAt   int
	OutdatedSignal   int
	DeprecatedSignal int
	MissedWithQuals  int
	MissedByEco      map[string]int
	SampleMisses     []string
	SampleInvalid    []string
	SampleOutdated   []string
	SampleDeprecated []string
}

func recordResult(stats *depsDevStats, p string, res *purlResult) {
	if res != nil && res.Version != nil {
		v := res.Version
		stats.VersionResolved++
		if v.PublishedAt != "" {
			stats.HasPublishedAt++
		}
		if !v.IsDefault {
			stats.OutdatedSignal++
			if len(stats.SampleOutdated) < 5 {
				stats.SampleOutdated = append(stats.SampleOutdated, p)
			}
		}
		if v.IsDeprecated {
			stats.DeprecatedSignal++
			if len(stats.SampleDeprecated) < 5 {
				stats.SampleDeprecated = append(stats.SampleDeprecated, p)
			}
		}
		return
	}
	if res != nil && res.Package != nil {
		stats.PackageOnly++
		return
	}
	stats.NotFound++
	stats.MissedByEco[purlEcosystem(p)]++
	if strings.ContainsAny(p, "?#") {
		stats.MissedWithQuals++
	}
	if len(stats.SampleMisses) < 6 {
		stats.SampleMisses = append(stats.SampleMisses, p)
	}
}

func querySinglePURL(ctx context.Context, client *http.Client, p string, stats *depsDevStats) {
	endpoint := depsDevSinglePurlURL + url.PathEscape(p)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		stats.NotEvaluated++
		return
	}
	req.Header.Set("User-Agent", "bomhort-sbom-coverage-probe/0.2")

	resp, err := client.Do(req)
	if err != nil {
		stats.NotEvaluated++
		return
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxRespBytes))
	resp.Body.Close()

	if readErr != nil {
		stats.NotEvaluated++
		return
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var res purlResult
		if err := json.Unmarshal(body, &res); err != nil {
			stats.NotEvaluated++
			return
		}
		recordResult(stats, p, &res)
	case http.StatusNotFound:
		recordResult(stats, p, nil)
	case http.StatusBadRequest:
		stats.InvalidPURL++
		if len(stats.SampleInvalid) < 5 {
			stats.SampleInvalid = append(stats.SampleInvalid, fmt.Sprintf("%s (%s)", p, strings.TrimSpace(string(body))))
		}
	default:
		stats.NotEvaluated++
	}
}

func queryDepsDev(ctx context.Context, client *http.Client, purls []string) depsDevStats {
	stats := depsDevStats{
		TotalUnique:    len(purls),
		UnsupportedMap: make(map[string]int),
		MissedByEco:    make(map[string]int),
	}

	var supported []string
	for _, p := range purls {
		eco := purlEcosystem(p)
		if !depsDevSupportedEco[eco] {
			stats.UnsupportedEco++
			stats.UnsupportedMap[eco]++
			continue
		}
		supported = append(supported, p)
	}
	stats.Queried = len(supported)

	for start := 0; start < len(supported); start += batchSize {
		end := start + batchSize
		if end > len(supported) {
			end = len(supported)
		}
		chunk := supported[start:end]
		items := make([]purlReqItem, len(chunk))
		for i, p := range chunk {
			items[i] = purlReqItem{PURL: p}
		}

		pageToken := ""
		chunkHandled := 0
		needFallback := false

		for {
			payload, err := json.Marshal(purlBatchReq{
				Requests:  items,
				PageToken: pageToken,
			})
			if err != nil {
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, depsDevPurlBatchURL, bytes.NewReader(payload))
			if err != nil {
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", "bomhort-sbom-coverage-probe/0.2")

			resp, err := client.Do(req)
			if err != nil {
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxRespBytes))
			resp.Body.Close()

			if readErr != nil {
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}

			if resp.StatusCode == http.StatusBadRequest {
				// One bad PURL poisoned the batch -> isolate via per-PURL fallback
				needFallback = true
				stats.BatchFallbacks++
				break
			}

			if resp.StatusCode != http.StatusOK {
				fmt.Fprintf(os.Stderr, "[warn] deps.dev purlbatch HTTP %d: %s\n", resp.StatusCode, strings.TrimSpace(string(body)))
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}

			var parsed purlBatchResp
			if err := json.Unmarshal(body, &parsed); err != nil {
				stats.NotEvaluated += len(chunk) - chunkHandled
				break
			}

			for _, r := range parsed.Responses {
				chunkHandled++
				recordResult(&stats, r.Request.PURL, r.Result)
			}

			if parsed.NextPageToken == "" {
				break
			}
			pageToken = parsed.NextPageToken
		}

		if needFallback {
			for _, p := range chunk {
				querySinglePURL(ctx, client, p, &stats)
				time.Sleep(40 * time.Millisecond)
			}
		}
		time.Sleep(120 * time.Millisecond)
	}

	return stats
}

// --- endoflife.date API v1 client ---

type eolCatalog struct {
	PURLToProduct map[string]string
	NameToProduct map[string]string
	TotalPURLs    int
	TotalProducts int
	Available     bool
	ErrMsg        string
}

func extractProductName(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil && s != "" {
		return s
	}
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Name != "" {
		return obj.Name
	}
	return ""
}

func fetchEOLCatalog(ctx context.Context, client *http.Client) eolCatalog {
	cat := eolCatalog{
		PURLToProduct: make(map[string]string),
		NameToProduct: make(map[string]string),
	}

	req1, _ := http.NewRequestWithContext(ctx, http.MethodGet, eolPurlIndexURL, nil)
	req1.Header.Set("User-Agent", "bomhort-sbom-coverage-probe/0.2")
	resp1, err := client.Do(req1)
	if err != nil {
		cat.ErrMsg = fmt.Sprintf("identifiers/purl request failed: %v", err)
		return cat
	}
	body1, _ := io.ReadAll(io.LimitReader(resp1.Body, maxRespBytes))
	resp1.Body.Close()

	if resp1.StatusCode == http.StatusOK {
		var purlResp struct {
			Result []struct {
				Identifier string          `json:"identifier"`
				Product    json.RawMessage `json:"product"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body1, &purlResp); err == nil {
			for _, item := range purlResp.Result {
				prod := extractProductName(item.Product)
				if item.Identifier != "" && prod != "" {
					cat.PURLToProduct[strings.ToLower(item.Identifier)] = prod
				}
			}
			cat.TotalPURLs = len(cat.PURLToProduct)
		}
	}

	req2, _ := http.NewRequestWithContext(ctx, http.MethodGet, eolProductsURL, nil)
	req2.Header.Set("User-Agent", "bomhort-sbom-coverage-probe/0.2")
	resp2, err := client.Do(req2)
	if err != nil {
		cat.ErrMsg = fmt.Sprintf("products request failed: %v", err)
		return cat
	}
	body2, _ := io.ReadAll(io.LimitReader(resp2.Body, maxRespBytes))
	resp2.Body.Close()

	if resp2.StatusCode == http.StatusOK {
		var prodResp struct {
			Result []struct {
				Name    string   `json:"name"`
				Aliases []string `json:"aliases"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body2, &prodResp); err == nil {
			cat.TotalProducts = len(prodResp.Result)
			for _, p := range prodResp.Result {
				slug := strings.ToLower(p.Name)
				cat.NameToProduct[slug] = slug
				for _, alias := range p.Aliases {
					cat.NameToProduct[strings.ToLower(alias)] = slug
				}
			}
		}
	}

	cat.Available = cat.TotalPURLs > 0 || cat.TotalProducts > 0
	return cat
}

type eolStats struct {
	ExactPURLMatches []string
	NaiveNameMatches []string
}

func evaluateEOL(purls []string, cat eolCatalog) eolStats {
	var st eolStats
	for _, p := range purls {
		bp := strings.ToLower(basePURL(p))
		if prod, ok := cat.PURLToProduct[bp]; ok {
			st.ExactPURLMatches = append(st.ExactPURLMatches, fmt.Sprintf("%s -> %s", bp, prod))
			continue
		}
		short := purlShortName(p)
		if prod, ok := cat.NameToProduct[short]; ok {
			st.NaiveNameMatches = append(st.NaiveNameMatches, fmt.Sprintf("%s (short=%q) -> %s", bp, short, prod))
		}
	}
	return st
}

func pct(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) * 100.0 / float64(total)
}

func formatEcoMap(m map[string]int) string {
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v == list[j].v {
			return list[i].k < list[j].k
		}
		return list[i].v > list[j].v
	})
	var parts []string
	for _, item := range list {
		parts = append(parts, fmt.Sprintf("%s:%d", item.k, item.v))
	}
	return strings.Join(parts, ", ")
}

func main() {
	timeoutSec := flag.Int("timeout", 90, "overall HTTP timeout in seconds")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintf(os.Stderr, "Usage: go run . <sbom1.json> [sbom2.json ...]\n")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeoutSec)*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 15 * time.Second}

	fmt.Println("# BOMHort Dependency Intelligence -- Live Source Coverage Probe")
	fmt.Printf("Run date: %s\n\n", time.Now().UTC().Format(time.RFC3339))

	eolCat := fetchEOLCatalog(ctx, client)
	if eolCat.Available {
		fmt.Printf("endoflife.date API v1 loaded: %d tracked products, %d exact PURL mappings\n\n",
			eolCat.TotalProducts, eolCat.TotalPURLs)
	} else {
		fmt.Printf("endoflife.date API v1 status: NOT EVALUATED (%s)\n\n", eolCat.ErrMsg)
	}

	for _, path := range flag.Args() {
		sbom, err := loadSBOM(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading %s: %v\n", path, err)
			continue
		}

		dd := queryDepsDev(ctx, client, sbom.UniquePURLs)
		var eol eolStats
		if eolCat.Available {
			eol = evaluateEOL(sbom.UniquePURLs, eolCat)
		}

		fmt.Printf("## %s (%s)\n", sbom.File, sbom.Format)
		fmt.Printf("- Total components: **%d** | Missing PURL: **%d** | Unique PURLs: **%d**\n",
			sbom.TotalPkgs, sbom.MissingPURL, len(sbom.UniquePURLs))
		fmt.Printf("- Ecosystems: `%s`\n", formatEcoMap(sbom.ByEcosystem))
		fmt.Printf("- **deps.dev (`purlbatch`)**: supported queried **%d / %d** | unsupported ecosystems skipped: **%d** (`%s`)\n",
			dd.Queried, dd.TotalUnique, dd.UnsupportedEco, formatEcoMap(dd.UnsupportedMap))
		fmt.Printf("  - Version resolved: **%d / %d supported (%.1f%%)** | **%.1f%% of all unique PURLs**\n",
			dd.VersionResolved, dd.Queried, pct(dd.VersionResolved, dd.Queried), pct(dd.VersionResolved, dd.TotalUnique))
		fmt.Printf("  - Package-only: %d | Not-found: %d | Invalid PURL (400): %d | Not-evaluated: %d | Batch->single fallbacks: %d\n",
			dd.PackageOnly, dd.NotFound, dd.InvalidPURL, dd.NotEvaluated, dd.BatchFallbacks)
		fmt.Printf("  - `#509` outdated signal (`isDefault=false`): **%d / %d resolved (%.1f%%)**\n",
			dd.OutdatedSignal, dd.VersionResolved, pct(dd.OutdatedSignal, dd.VersionResolved))
		fmt.Printf("  - `#529` publication metadata: `publishedAt` on **%d (%.1f%%)**, `isDeprecated=true` on **%d**\n",
			dd.HasPublishedAt, pct(dd.HasPublishedAt, dd.VersionResolved), dd.DeprecatedSignal)
		if len(dd.SampleInvalid) > 0 {
			fmt.Println("  - Invalid PURLs (HTTP 400):")
			for _, u := range dd.SampleInvalid {
				fmt.Printf("    - `%s`\n", u)
			}
		}
		if dd.NotFound > 0 {
			fmt.Printf("  - Not-found breakdown: `%s` (with `?`/`#` qualifiers/subpaths: %d)\n",
				formatEcoMap(dd.MissedByEco), dd.MissedWithQuals)
			fmt.Println("  - Sample not-found PURLs:")
			for _, u := range dd.SampleMisses {
				fmt.Printf("    - `%s`\n", u)
			}
		}
		if len(dd.SampleOutdated) > 0 {
			fmt.Println("  - Sample outdated (`isDefault=false`):")
			for _, u := range dd.SampleOutdated {
				fmt.Printf("    - `%s`\n", u)
			}
		}
		if len(dd.SampleDeprecated) > 0 {
			fmt.Println("  - Sample deprecated (`isDeprecated=true`):")
			for _, u := range dd.SampleDeprecated {
				fmt.Printf("    - `%s`\n", u)
			}
		}
		if eolCat.Available {
			fmt.Printf("- **endoflife.date (`#510`)**: exact PURL matches: **%d** | naive short-name/alias matches (false-positive check): **%d**\n",
				len(eol.ExactPURLMatches), len(eol.NaiveNameMatches))
			for i, m := range eol.ExactPURLMatches {
				if i >= 6 {
					break
				}
				fmt.Printf("  - Exact match: `%s`\n", m)
			}
			for i, m := range eol.NaiveNameMatches {
				if i >= 6 {
					break
				}
				fmt.Printf("  - Naive name match: `%s`\n", m)
			}
		}
		fmt.Println()
	}
}
