# BOMHort Dependency Intelligence -- Live Source Coverage Probe
Run date: 2026-12-16T10:33:28Z

endoflife.date API v1 loaded: 490 tracked products, 997 exact PURL mappings

## cncf-tooling-repo.spdx.json (SPDX)
- Total components: **51** | Missing PURL: **31** | Unique PURLs: **20**
- Ecosystems: `golang:9, generic:6, npm:2, cargo:1, maven:1, pypi:1`
- **deps.dev (`purlbatch`)**: supported queried **14 / 20** | unsupported ecosystems skipped: **6** (`generic:6`)
  - Version resolved: **3 / 14 supported (21.4%)** | **15.0% of all unique PURLs**
  - Package-only: 0 | Not-found: 11 | Invalid PURL (400): 0 | Not-evaluated: 0 | Batch->single fallbacks: 0
  - `#509` outdated signal (`isDefault=false`): **1 / 3 resolved (33.3%)**
  - `#529` publication metadata: `publishedAt` on **3 (100.0%)**, `isDeprecated=true` on **0**
  - Not-found breakdown: `golang:7, npm:2, cargo:1, maven:1` (with `?`/`#` qualifiers/subpaths: 0)
  - Sample not-found PURLs:
    - `pkg:cargo/cbom-fixture@0.0.0`
    - `pkg:golang/example.org/cbom-fixture@v0.0.0-unknown`
    - `pkg:golang/example.org/cbom-second-module@v0.0.0-unknown`
    - `pkg:golang/github.com/cncf/cncf-automation/supply-chain/util/discover-repos@v0.0.0-unknown`
    - `pkg:golang/github.com/cncf/cncf-automation/supply-chain/util/extract-projects@v0.0.0-unknown`
    - `pkg:golang/github.com/cncf/sbom/util/generate-index@v0.0.0-unknown`
  - Sample outdated (`isDefault=false`):
    - `pkg:golang/gopkg.in/check.v1@v0.0.0-20161208181325-20d25e280405`
- **endoflife.date (`#510`)**: exact PURL matches: **0** | naive short-name/alias matches (false-positive check): **0**

## cncf-tooling-ci.spdx.json (SPDX)
- Total components: **29** | Missing PURL: **29** | Unique PURLs: **0**
- Ecosystems: ``
- **deps.dev (`purlbatch`)**: supported queried **0 / 0** | unsupported ecosystems skipped: **0** (``)
  - Version resolved: **0 / 0 supported (0.0%)** | **0.0% of all unique PURLs**
  - Package-only: 0 | Not-found: 0 | Invalid PURL (400): 0 | Not-evaluated: 0 | Batch->single fallbacks: 0
  - `#509` outdated signal (`isDefault=false`): **0 / 0 resolved (0.0%)**
  - `#529` publication metadata: `publishedAt` on **0 (0.0%)**, `isDeprecated=true` on **0**
- **endoflife.date (`#510`)**: exact PURL matches: **0** | naive short-name/alias matches (false-positive check): **0**

## bomhort-license-golden.spdx.json (SPDX)
- Total components: **23** | Missing PURL: **1** | Unique PURLs: **22**
- Ecosystems: `npm:13, maven:3, pypi:2, cargo:1, composer:1, generic:1, golang:1`
- **deps.dev (`purlbatch`)**: supported queried **20 / 22** | unsupported ecosystems skipped: **2** (`composer:1, generic:1`)
  - Version resolved: **4 / 20 supported (20.0%)** | **18.2% of all unique PURLs**
  - Package-only: 0 | Not-found: 15 | Invalid PURL (400): 1 | Not-evaluated: 0 | Batch->single fallbacks: 1
  - `#509` outdated signal (`isDefault=false`): **3 / 4 resolved (75.0%)**
  - `#529` publication metadata: `publishedAt` on **4 (100.0%)**, `isDeprecated=true` on **1**
  - Invalid PURLs (HTTP 400):
    - `pkg:npm/fsevents@patch:fsevents@npm%3A^2.3.3#optional!builtin<compat/fsevents>, fsevents@patch:fsevents@2.3.3 (invalid purl)`
  - Not-found breakdown: `npm:11, cargo:1, golang:1, maven:1, pypi:1` (with `?`/`#` qualifiers/subpaths: 0)
  - Sample not-found PURLs:
    - `pkg:cargo/flaky-crate@1.0.0`
    - `pkg:golang/github.com/acme/lib@v1.2.3`
    - `pkg:maven/${project.groupId}/golden-core@unknown`
    - `pkg:npm/%40golden/web@0.0.0-use.local`
    - `pkg:npm/clearlydefined-pkg@1.0.0`
    - `pkg:npm/declared-and@1.0.0`
  - Sample outdated (`isDefault=false`):
    - `pkg:maven/jakarta.xml.bind/jakarta.xml.bind-api@4.0.2`
    - `pkg:maven/org.apache.commons/commons-lang3@3.14.0`
    - `pkg:pypi/typing-extensions@4.0.0`
  - Sample deprecated (`isDeprecated=true`):
    - `pkg:npm/npm-pkg@2.0.0`
- **endoflife.date (`#510`)**: exact PURL matches: **0** | naive short-name/alias matches (false-positive check): **0**

## bomhort-self.spdx.json (SPDX)
- Total components: **171** | Missing PURL: **1** | Unique PURLs: **158**
- Ecosystems: `golang:122, github:20, npm:16`
- **deps.dev (`purlbatch`)**: supported queried **138 / 158** | unsupported ecosystems skipped: **20** (`github:20`)
  - Version resolved: **133 / 138 supported (96.4%)** | **84.2% of all unique PURLs**
  - Package-only: 1 | Not-found: 4 | Invalid PURL (400): 0 | Not-evaluated: 0 | Batch->single fallbacks: 1
  - `#509` outdated signal (`isDefault=false`): **71 / 133 resolved (53.4%)**
  - `#529` publication metadata: `publishedAt` on **133 (100.0%)**, `isDeprecated=true` on **0**
  - Not-found breakdown: `golang:3, npm:1` (with `?`/`#` qualifiers/subpaths: 0)
  - Sample not-found PURLs:
    - `pkg:golang/github.com/ClickHouse/ch-go@v0.76.0`
    - `pkg:golang/github.com/ClickHouse/clickhouse-go/v2@v2.52.0`
    - `pkg:golang/github.com/CycloneDX/cyclonedx-go@v0.12.0`
    - `pkg:npm/bomhort-docs@0.1.0`
  - Sample outdated (`isDefault=false`):
    - `pkg:golang/github.com/anchore/go-struct-converter@v0.1.0`
    - `pkg:golang/github.com/davecgh/go-spew@v1.1.2-0.20180830191138-d8f796af33cc`
    - `pkg:golang/github.com/emicklei/go-restful/v3@v3.13.0`
    - `pkg:golang/github.com/fxamacker/cbor/v2@v2.9.1`
    - `pkg:golang/github.com/go-openapi/jsonpointer@v1.0.0`
- **endoflife.date (`#510`)**: exact PURL matches: **1** | naive short-name/alias matches (false-positive check): **1**
  - Exact match: `pkg:npm/%40angular/core -> angular`
  - Naive name match: `pkg:golang/github.com/json-iterator/go (short="go") -> go`

