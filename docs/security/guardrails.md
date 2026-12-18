# Security guardrails

Constraints this system must keep. Checked on every change by the
`choky:guardrails-verify` skill; guardrails marked `semgrep` are also enforced
on every edit by the rules in `security/semgrep/`.

Last reviewed: 2026-12-18

## System

`peparse` is a Go command-line scraper. An operator starts it with a JSON
configuration file listing URLs and, for each, the HTML elements and attributes
to extract. A pool of workers fetches every URL on a fixed period, tokenizes
the response with `golang.org/x/net/html`, and a printer goroutine writes the
extracted values to stdout as JSON. It has no listener, no data store and no
credentials of its own. It runs wherever the operator runs it — a laptop or a
server — with that user's network position. The repository is built, linted
and tested by GitHub Actions; the test workflow also commits a coverage badge
back to the branch.

### Assets

| Asset | Sensitivity | Where it lives |
|---|---|---|
| The host's network position (what the process can reach: loopback, private ranges, cloud metadata) | High when run on a server or in a cloud account | The machine running `peparse` |
| The stdout stream | Integrity matters: downstream consumers parse it as JSON | Process stdout |
| Process availability (workers, memory) | Medium: a stalled or killed process silently stops collecting | The running process |
| The configuration file | Low to medium: target list; may embed tokens in URLs | Operator's disk; `cmd/peparse/configuration.json` is git-ignored |
| The repository and its `GITHUB_TOKEN` | High: write access means code execution for everyone who builds from `main` | GitHub, workflow runs |

### Entry points and trust boundaries

| Entry point | Who can reach it | Boundary crossed |
|---|---|---|
| CLI flags `-period`, `-workers`, `-configuration` | The operator | None: same user as the process |
| Configuration file (`internal/config`) | Whoever can write the file; normally the operator, sometimes a deployment system | File content → URLs the process will fetch |
| HTTP responses: status, redirects, headers, body (`internal/worker`, `internal/parse`) | Any server named in the configuration, any server those redirect to, and anyone on the network path for `http://` URLs | Untrusted remote → process memory, worker time and stdout |
| Pull requests | Any GitHub user, including forks | Untrusted code → CI runners and the workflow token |
| Third-party actions referenced by `uses:` | The maintainers of those action repositories, and anyone who compromises them | External code → CI runner with the workflow token |

## Threats

| Id | Threat | Why it is credible here |
|---|---|---|
| T-01 | A target server stalls the connection or streams an endless or huge body, parking workers or exhausting memory. | `worker` calls `http.Get`, which uses `http.DefaultClient` with no timeout, and hands the raw body to the tokenizer, whose buffer grows without limit on a single oversized token. `-workers` stalled servers stop all collection. |
| T-02 | A target server redirects the fetch to an address only the host can reach (loopback, RFC 1918, `169.254.169.254`), and the extracted content is printed. | The default client follows up to ten redirects to any host. The operator vets the URL in the configuration, not where it redirects to. Output goes to stdout and from there to wherever the operator pipes it. |
| T-03 | Diagnostics interleave with data on stdout, so a consumer reads corrupted or attacker-shaped records. | Fetch and parse errors are written with `fmt.Printf` to stdout without a newline, next to the JSON lines. The parse error text includes tokenizer errors, which depend on remote input. |
| T-04 | A third-party action is repointed to malicious code and runs with the workflow token. | `test.yaml` uses `tj-actions/*@v2`/`@v12`, `ad-m/github-push-action@master` and `lint.yaml` uses `golangci/golangci-lint-action@v3`: all mutable references. Tag repointing of a `tj-actions` action is a known, real incident class. |
| T-05 | Code from a pull request runs in a job whose token can write to the repository. | `build.yaml` and `test.yaml` declare no `permissions`, so they get the repository default; `test.yaml` runs PR code (`go test`) and then pushes a commit with `github.token` in the same job. |

## Guardrails

### GR-001 — Outbound HTTP has a timeout

- **Statement:** Every outbound HTTP request MUST be made through an `http.Client` constructed with an explicit `Timeout`; the code MUST NOT use `http.Get`, `http.Head`, `http.Post`, `http.PostForm` or `http.DefaultClient`.
- **Mitigates:** T-01
- **Applies to:** all Go code (`cmd/`, `internal/`)
- **Verification:** `semgrep` (`security/semgrep/gr-001.yml`)
- **Status:** active

### GR-002 — Response bodies are bounded

- **Statement:** A remote response body MUST be wrapped in `io.LimitReader` before it is passed to the HTML tokenizer or read into memory.
- **Mitigates:** T-01
- **Applies to:** all Go code that touches `http.Response.Body`
- **Verification:** `semgrep` (`security/semgrep/gr-002.yml`)
- **Status:** active

### GR-003 — Only http and https URLs are fetched

- **Statement:** Configuration loading MUST reject any resource whose URL does not parse or whose scheme is not `http` or `https`, before any worker starts.
- **Mitigates:** T-02
- **Applies to:** `internal/config`
- **Verification:** `review`
- **Evidence for review:** `checkMandatoryFields` (or its successor) calls `url.Parse` on every `resource.Url` and returns an error unless `Scheme` is `http` or `https` and `Host` is non-empty; a test in `internal/config` covers a rejected scheme. No code path builds a fetch URL from anything other than a validated configuration entry.
- **Status:** active

### GR-004 — No fetches to internal addresses

- **Statement:** The HTTP client MUST refuse to connect to loopback, private (RFC 1918, RFC 4193), link-local and unspecified addresses, checked on the resolved IP at dial time so that it also covers redirects and DNS answers; it MUST follow at most 5 redirects.
- **Mitigates:** T-02
- **Applies to:** the shared HTTP client in `internal/worker` (or wherever it is constructed)
- **Verification:** `review`
- **Evidence for review:** the client's `Transport` uses a `net.Dialer` with a `Control` function (or an equivalent custom `DialContext`) that rejects those ranges using the IP actually being dialled, not the hostname; `CheckRedirect` caps the count at 5; a test dials `127.0.0.1` through the client and gets an error. Any opt-out is an explicit CLI flag that defaults to off.
- **Status:** active (confirmed by the repository owner, 2026-12-18)

### GR-005 — stdout carries only JSON

- **Statement:** The only bytes written to stdout MUST be the output of `json.Marshal` followed by a newline; every diagnostic and error message MUST go to stderr.
- **Mitigates:** T-03
- **Applies to:** `cmd/`, `internal/`
- **Verification:** `review`
- **Evidence for review:** in the diff, every `fmt.Print*` / `os.Stdout` write takes its argument from `parse.Serialize` (or another `json.Marshal` result); every error path uses `fmt.Fprint*(os.Stderr, …)` or `log`. No remote-derived string is formatted into a stdout write.
- **Status:** active

### GR-006 — Third-party actions are pinned to a commit

- **Statement:** Every `uses:` reference to an action outside the `actions/` organisation MUST name a full 40-character commit SHA.
- **Mitigates:** T-04
- **Applies to:** `.github/workflows/`, `.github/actions/`
- **Verification:** `semgrep` (`security/semgrep/gr-006.yml`)
- **Status:** active

### GR-007 — Workflows declare their permissions

- **Statement:** Every workflow MUST declare a top-level `permissions:` block.
- **Mitigates:** T-05
- **Applies to:** `.github/workflows/`
- **Verification:** `semgrep` (`security/semgrep/gr-007.yml`)
- **Status:** active

### GR-008 — Pull-request jobs cannot write

- **Statement:** A job that can be triggered by `pull_request` MUST NOT hold any `write` permission and MUST NOT push commits; writing back to the repository is allowed only in a job restricted to `push` on `main`.
- **Mitigates:** T-05
- **Applies to:** `.github/workflows/`
- **Verification:** `review`
- **Evidence for review:** for each workflow with a `pull_request` (or `pull_request_target`) trigger, the effective permissions of every job are `read` or `none`; any job with `contents: write` or a push step carries `if: github.event_name == 'push'` (or lives in a workflow without a pull-request trigger) and does not check out or run pull-request code.
- **Status:** active (confirmed by the repository owner, 2026-12-18)

## Accepted risks

Threats deliberately left without a guardrail, with who accepted them and when.

| Threat | Why accepted | Accepted by | Date |
|---|---|---|---|
| | | | |
