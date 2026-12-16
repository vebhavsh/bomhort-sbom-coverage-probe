# bomhort-sbom-coverage-probe

A lightweight, zero-dependency Go CLI built while exploring [BOMHort's Dependency Intelligence mentorship](https://github.com/seebom-labs/BOMHort) (`#509`, `#510`, `#529`). It measures live external source coverage and failure modes across real SPDX SBOMs against:

- **`deps.dev` (`v3alpha/purlbatch` + single-PURL fallback):** Version resolution, `isDefault` (outdated signal for `#509`), and `publishedAt` / `isDeprecated` (publication status for `#529`).
- **`endoflife.date` API v1 (`/api/v1/identifiers/purl` + `/api/v1/products/`):** Exact PURL matching vs. naive short-name/alias matching (`#510`).

## Corpus & Summary (Run: 2026-12-16)

| SBOM | Components | Unique PURLs | `deps.dev` Supported Queried | Resolved (`%` of supported) | Outdated (`isDefault=false`) | `publishedAt` Present | `endoflife.date` Exact vs. Naive |
|---|---:|---:|---:|---:|---:|---:|---|
| `bomhort-self.spdx.json` (Syft scan of BOMHort) | 171 | 158 | 138 (`20 github` skipped) | 133 (96.4%) | 71 (53.4%) | 133 (100%) | 1 exact / 1 naive |
| `bomhort-license-golden.spdx.json` | 23 | 22 | 20 (`composer, generic` skipped) | 4 (20.0%) | 3 (75.0%) | 4 (100%) | 0 / 0 |
| `cncf-tooling-repo.spdx.json` | 51 | 20 | 14 (`6 generic` skipped) | 3 (21.4%) | 1 (33.3%) | 3 (100%) | 0 / 0 |
| `cncf-tooling-ci.spdx.json` | 29 | 0 | 0 | 0 (0.0%) | 0 | 0 | 0 / 0 |

Full raw output is saved in [`results.md`](./results.md).

## Key Takeaways for Dependency Intelligence Design

1. **Pre-filtering and batch isolation are mandatory for `deps.dev`:** Sending unsupported ecosystems (`generic`, `composer`, `github`) or a single malformed PURL (such as the Yarn Berry patch PURL `pkg:npm/fsevents@patch:...` in `license_golden.spdx.json`) causes `purlbatch` to reject the entire batch with HTTP 400. Pre-filtering by ecosystem and falling back to per-PURL lookup on 400 recovered 133/138 supported PURLs cleanly on `bomhort-self.spdx.json`.
2. **Exact PURL matching avoids `endoflife.date` false positives:** Across 490 products and 997 exact PURL mappings on `endoflife.date` API v1, exact PURL matching correctly mapped `pkg:npm/%40angular/core -> angular` on BOMHort's own SBOM, whereas naive short-name matching falsely mapped `pkg:golang/github.com/json-iterator/go` (`short="go"`) to the `go` language runtime.
3. **Unresolved packages need distinct reasons:** Missing results fell into distinct categories—missing PURLs (`cncf-tooling-ci.spdx.json`: 29/29), unsupported ecosystems (`github:20` Actions/repos), first-party/local packages (`pkg:npm/bomhort-docs@0.1.0`), unversioned fixtures (`@v0.0.0-unknown`), and upstream modules not indexed on `deps.dev` (`ClickHouse/ch-go@v0.76.0`).

## Run Locally

```bash
go vet ./...
go run . sboms/cncf-tooling-repo.spdx.json sboms/cncf-tooling-ci.spdx.json sboms/bomhort-license-golden.spdx.json sboms/bomhort-self.spdx.json