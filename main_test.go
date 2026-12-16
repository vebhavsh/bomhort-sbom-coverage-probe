package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueryDepsDev_Batch400FallbackAndSignals(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3alpha/purlbatch":
			// Simulate deps.dev rejecting the entire batch because of one malformed PURL
			http.Error(w, "invalid purl", http.StatusBadRequest)
			return
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v3alpha/purl/"):
			raw := strings.TrimPrefix(r.URL.Path, "/v3alpha/purl/")
			switch {
			case strings.Contains(raw, "fsevents@patch"):
				http.Error(w, "invalid purl", http.StatusBadRequest)
			case strings.Contains(raw, "npm-pkg@2.0.0"):
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{
					"version": {
						"versionKey": {"system": "NPM", "name": "npm-pkg", "version": "2.0.0"},
						"publishedAt": "2024-01-10T00:00:00Z",
						"isDefault": false,
						"isDeprecated": true
					}
				}`))
			case strings.Contains(raw, "good@1.0.0"):
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{
					"version": {
						"versionKey": {"system": "NPM", "name": "good", "version": "1.0.0"},
						"publishedAt": "2025-02-01T00:00:00Z",
						"isDefault": true,
						"isDeprecated": false
					}
				}`))
			default:
				http.NotFound(w, r)
			}
			return
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origBatch, origSingle := depsDevPurlBatchURL, depsDevSinglePurlURL
	depsDevPurlBatchURL = srv.URL + "/v3alpha/purlbatch"
	depsDevSinglePurlURL = srv.URL + "/v3alpha/purl/"
	t.Cleanup(func() {
		depsDevPurlBatchURL = origBatch
		depsDevSinglePurlURL = origSingle
	})

	purls := []string{
		"pkg:github/seebom-labs/bomhort@main",       // unsupported ecosystem -> skipped
		"pkg:npm/good@1.0.0",                        // resolved, default
		"pkg:npm/npm-pkg@2.0.0",                     // resolved, outdated + deprecated
		"pkg:npm/fsevents@patch:fsevents@2.3.3",     // malformed -> isolated HTTP 400
		"pkg:golang/github.com/acme/missing@v1.0.0", // not found -> HTTP 404
	}

	got := queryDepsDev(context.Background(), srv.Client(), purls)

	if got.UnsupportedEco != 1 {
		t.Fatalf("UnsupportedEco = %d, want 1", got.UnsupportedEco)
	}
	if got.BatchFallbacks != 1 {
		t.Fatalf("BatchFallbacks = %d, want 1", got.BatchFallbacks)
	}
	if got.VersionResolved != 2 {
		t.Fatalf("VersionResolved = %d, want 2", got.VersionResolved)
	}
	if got.InvalidPURL != 1 {
		t.Fatalf("InvalidPURL = %d, want 1", got.InvalidPURL)
	}
	if got.NotFound != 1 {
		t.Fatalf("NotFound = %d, want 1", got.NotFound)
	}
	if got.NotEvaluated != 0 {
		t.Fatalf("NotEvaluated = %d, want 0", got.NotEvaluated)
	}
	if got.OutdatedSignal != 1 || got.DeprecatedSignal != 1 || got.HasPublishedAt != 2 {
		t.Fatalf("signals = (outdated=%d, deprecated=%d, publishedAt=%d), want (1, 1, 2)",
			got.OutdatedSignal, got.DeprecatedSignal, got.HasPublishedAt)
	}
}

func TestQueryDepsDev_TransientFailureIsNotEvaluated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	origBatch := depsDevPurlBatchURL
	depsDevPurlBatchURL = srv.URL + "/v3alpha/purlbatch"
	t.Cleanup(func() { depsDevPurlBatchURL = origBatch })

	got := queryDepsDev(context.Background(), srv.Client(), []string{
		"pkg:npm/lodash@4.17.21",
		"pkg:pypi/requests@2.31.0",
	})

	if got.NotEvaluated != 2 {
		t.Fatalf("NotEvaluated = %d, want 2", got.NotEvaluated)
	}
	if got.NotFound != 0 {
		t.Fatalf("NotFound = %d, want 0 (transient 503 must never become a negative result)", got.NotFound)
	}
}

func TestEvaluateEOL_ExactPURLVsNaiveNameCollision(t *testing.T) {
	cat := eolCatalog{
		PURLToProduct: map[string]string{
			"pkg:npm/%40angular/core": "angular",
		},
		NameToProduct: map[string]string{
			"go":      "go",
			"angular": "angular",
		},
		Available: true,
	}

	got := evaluateEOL([]string{
		"pkg:npm/%40angular/core@19.0.0",
		"pkg:golang/github.com/json-iterator/go@v1.1.12",
	}, cat)

	if len(got.ExactPURLMatches) != 1 || !strings.Contains(got.ExactPURLMatches[0], "angular") {
		t.Fatalf("ExactPURLMatches = %v, want 1 angular match", got.ExactPURLMatches)
	}
	if len(got.NaiveNameMatches) != 1 || !strings.Contains(got.NaiveNameMatches[0], `short="go"`) {
		t.Fatalf("NaiveNameMatches = %v, want 1 naive go collision", got.NaiveNameMatches)
	}
}
