# bomhort-sbom-coverage-probe

A zero-dependency Go CLI and `httptest` test suite built while exploring [BOMHort's Dependency Intelligence mentorship](https://github.com/seebom-labs/BOMHort) (`#509`, `#510`, `#529`). It measures live external source coverage and failure modes across real SPDX SBOMs against:

- **`deps.dev` (`v3alpha/purlbatch` + single-PURL fallback):** Version resolution, `isDefault` (outdated indicator for `#509`), and `publishedAt` / `isDeprecated` (publication metadata for `#529`).
- **`endoflife.date` API v1 (`/api/v1/identifiers/purl` + `/api/v1/products/`):** Exact PURL matching vs. naive short-name/alias matching (`#510`).

## Corpus & Summary (Run: 2026-12-16)

| SBOM | Components | Unique PURLs | `deps.dev` Supported Queried | Resolved (% of supported) | Non-Default (`isDefault=false`) | `publishedAt` Present | Deprecated (`isDeprecated=true`) | `endoflife.date` Matches |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| `bomhort-self.spdx.json` (Syft scan of BOMHort) | 171 | 158 | 138 (`20 github` skipped) | 133 (96.4%) | 71 (53.4%) | 133 (100%) | 0 | 1 exact PURL, 1 naive-name false positive |
| `bomhort-license-golden.spdx.json` | 23 | 22 | 20 (`composer, generic` skipped) | 4 (20.0%) | 3 (75.0%) | 4 (100%) | 1 (`pkg:npm/npm-pkg@2.0.0`) | 0 exact, 0 naive |
| `cncf-tooling-repo.spdx.json` | 51 | 20 | 14 (`6 generic` skipped) | 3 (21.4%) | 1 (33.3%) | 3 (100%) | 0 | 0 exact, 0 naive |
| `cncf-tooling-ci.spdx.json` | 29 | 0 | 0 | 0 (0.0%) | 0 | 0 | 0 | 0 exact, 0 naive |

Full raw output is saved in [`results.md`](./results.md).

## Key Takeaways for Dependency Intelligence Design

1. **Batch-poisoning isolation on `deps.dev`:** Sending unsupported ecosystems (`generic`, `composer`, `github`) or a single malformed PURL (the Yarn Berry patch string `pkg:npm/fsevents@patch:...` in `license_golden.spdx.json`) causes `purlbatch` to reject the entire batch with HTTP 400. Pre-filtering by supported ecosystem and falling back to per-PURL lookup on 400 recovered 133/138 supported PURLs on `bomhort-self.spdx.json`, while transient HTTP 5xx errors stay explicitly `not-evaluated`.
2. **Why fixture coverage is much lower than a real codebase SBOM:** `bomhort-license-golden.spdx.json` (4/20) intentionally contains synthetic test package names (`flaky-crate`, `acme/lib`, `clearlydefined-pkg`, `${project.groupId}/golden-core@unknown`), and `cncf-tooling-repo.spdx.json` (3/14) mostly contains internal/fixture Go modules stamped `@v0.0.0-unknown`. Reporting real-codebase coverage alongside fixture coverage avoids inflating expectations.
3. **Exact PURL matching avoids `endoflife.date` false positives:** Across 490 products and 997 exact PURL mappings on `endoflife.date` API v1, exact PURL matching mapped `pkg:npm/%40angular/core -> angular` on BOMHort's SBOM, whereas naive short-name matching falsely mapped `pkg:golang/github.com/json-iterator/go` (`short="go"`) to the `go` language runtime.
4. **Distinct unresolved states:** Missing results split cleanly into no PURL (`cncf-tooling-ci.spdx.json`: 29/29), unsupported ecosystems (`github:20`), first-party packages (`pkg:npm/bomhort-docs@0.1.0`), unversioned fixtures (`@v0.0.0-unknown`), and Go modules not returned by `deps.dev` (`ClickHouse/ch-go@v0.76.0`).

## Run Locally & Test

```bash
# Run unit tests (httptest mocks for 400 fallback, 503 transient failure, and EOL matching)
go vet ./...
go test -v -count=1 ./...

# Run live coverage probe against the tracked SPDX corpus
go run . sboms/cncf-tooling-repo.spdx.json sboms/cncf-tooling-ci.spdx.json sboms/bomhort-license-golden.spdx.json sboms/bomhort-self.spdx.json