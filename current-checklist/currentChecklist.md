# Current Checklist

The organisational checklist for the current working period. It is not a scope gate, task tracker, roadmap, or completion record — the issues are the tasks, and `development-docs/productRoadmap.md` is the scope. Move a finished checklist into `current-checklist/archives/` when a new working period begins if the history is worth keeping.

## Working period: towards 1.0 — a phased plan for the open issues

Written on 2026-12-05 from the 104 issues then open. Each phase is a set of pull requests, one subject each; the order inside a phase is the suggested order. The stages named are those of `development-docs/productRoadmap.md` §5 and §7. Closing an issue is the maintainer's call once its change is merged.

### Phase 1 — easy fixes and the sharper security defects (done on `claude/modest-tesla-dkuh4c`, GWatch 0.8.15 / agent 0.8.11)

- [x] Closed as already done on `main`: #210, #211 (0.8.12), #225 (the roadmap was rewritten as `productRoadmap.md`)
- [x] #295 An agent enrolled with `--token --insecure` pins the server's key on first use
- [x] #299 Sign-in history is for administrators; a failed sign-in no longer records a name no account has
- [x] #204 `repo` and `workDir` refuse placeholders the sender of a request chooses
- [x] #208 A new backup password must be at least 8 characters
- [x] #250 Wallboard token guesses are rate-limited; the token is accepted in a header
- [x] #300 Webhooks and notifications share two HTTP transports
- [x] #302 Opening a wallboard link no longer overwrites the saved theme and accent
- [x] #216 The blank chart and the metric picker say the same thing
- [x] #217 A development build is not offered a release on first open
- [x] #201 `toolchain` directive in `go.mod` and `mcp/go.mod`

### Phase 2 — Stage 1 (Trust): the rest of the security and alert-correctness defects

- [ ] **First: scan for further issues and adjust this plan.** Run `govulncheck` (root and `mcp/`), `staticcheck`, `npm audit`, `make ci` and the Playwright suite; run a security review of everything merged since the 17 November audit (`e5360f3`); re-check each open defect issue below against the code, since line numbers in them are from 0.8.5–0.8.12; file an issue for each new finding and slot it into a phase here. Look in particular at what Phase 1 did not cover in the issues it touched: `passwordCheckNotRun` and the other `auditAuthFailure` callers for user-typed text, other callers of `Expand` on a path, and other routes with a credential in the query string.
- [ ] #200 Harden the agent's self-written systemd unit. Decide first how a self-updating agent writes its own binary under `ProtectSystem=strict` (`ReadWritePaths=` for the install directory), and prove it with the systemd lifecycle job in the nightly tier.
- [ ] #296 Pausing a check that is down sends the resolve (PagerDuty and Opsgenie incidents stay open today)
- [ ] #298 Triggers honour flapping, acknowledgement and dependency suppression; a bounded worker pool
- [ ] #297 A burst of alerts during an SMTP outage must not hold every scheduler slot
- [ ] #301 The three database calls still made under the engine lock
- [ ] #206 Viewers can read script code and the service log
- [ ] #203 Hook token in the query string; #249 cap accepted hook calls
- [ ] #251 Authorise on the routed pattern; #252 event-stream write deadline and subscriber cap
- [ ] #205 Warn when forwarding headers arrive without `--trusted-proxies`
- [ ] #209 Legacy access password: notice once accounts exist (the November audit adds that it is still a live administrator credential)
- [ ] #304 Absolute session lifetime, API-key expiry, restore staging out of system temp
- [ ] #303 Modals survive navigation; unsaved-changes guard; indicators on a failed poll
- [ ] #287 The agent's `https://` default and examples
- [ ] #288, #202, #271 A command to create the first administrator or reset a password; then require sign-in locally once an account exists; then Docker's first run
- [ ] #253 Dependabot for Go, npm and Docker; digests; SBOM; CodeQL
- [ ] #272 A CI check that `mcp/VERSION` and the newest `mcp/v*` tag agree (the tag itself is the maintainer's)

### Phase 3 — Stage 2 (the first five minutes): phone layout, first run, small fixes

- [ ] #254, #255, #256 The header on a phone (sideways scroll, missing title, Help and the gear), then #257, #258
- [ ] #263 with #220 (default ping check), #266 Discover prefilled
- [ ] #264, #265, #260, #261, #267 Network map and Present small fixes
- [ ] #219 Accessibility notes; the rest of #220
- [ ] #268, #269, #270 Restore and map-layout backend fixes
- [ ] #224 The per-platform hardware matrix in the documents
- [ ] #274 Keep `marketing/` and `brand/` out of the Docker build context (moving them is the maintainer's); #275 Windows installer re-run
- [ ] #213, #221 Test clock and mock-contract coverage

### Phase 4 — security features that need a design first

Each needs an architecture plan (ask before creating one, `AGENTS.md` §15).

- [ ] #294 Serve HTTPS itself (P1 in the November audit; the server half of #287)
- [ ] #276 Two-factor sign-in; #277 OIDC (trusted-header sign-in first); #313 LDAP

### Phase 5 — Stage 3 (what people expect from a monitor in this class)

- [ ] Alerts: #305 repeat while down, #227 webhook channel and Apprise, #307 routing and quiet hours, #306 escalation, #279 acknowledge from the notification, #284 rule hold timers
- [ ] Checks: #280 push (heartbeat), #310 protocol checks, #316 Prometheus scrape, #311 multi-step HTTP, #317 forecasting
- [ ] Integrations: #278 Prometheus endpoint, #273 MCP incident and maintenance tools, #285 Home Assistant, #281 Uptime Kuma import, #282 declarative configuration, #283 Proxmox, #226 status page
- [ ] Interface: #259 search and command palette

### Phase 6 — Stage 4 (the network map) and Stage 5 (underneath)

- [ ] Map: #262 large maps, #236, #237, #238, #239, then #230's children #231, #232, #234, #235
- [ ] Underneath: #212 writers on PostgreSQL and MySQL, #214, #215 code health, #223 apt/dnf repository

### Needs a scope decision before any work (they cross `productRoadmap.md` §10)

- #309 SNMP traps and syslog (SNMP's shape says no trap listener)
- #312 Scheduled re-discovery and new-device notices; #233 topology discovery (discovery's shape says a sweep a person starts, nothing scheduled)
- #314 Roles between viewer and administrator (full role-based access is rejected)
- #315 High availability (a second GWatch is rejected; the "dead man's switch" heartbeat in it is not)
- #308 Quorum across collectors (collectors' shape)

### Maintainers only

- [ ] #247 Is the signing-key migration done? If so the workflow and `cmd/gwatch-seal-secret` can be deleted (agents do not touch signing without being asked)
- [ ] #248, #207 A spare offline key; where signing runs
- [ ] #222 Publish a release that matches `VERSION`; #272 tag `mcp/v0.1.2`
- [ ] #10, #286 Licence decision and launch plan; #120 Authenticode identity
- Tracking issues #199, #230 and #293 close when their children have

## Handover notes

Agents record notes for the next session here (see `AGENTS.md` §10), newest first, and remove them when they no longer apply.

- 2026-12-05 — Claude Code: Phase 1 of the plan above, on `claude/modest-tesla-dkuh4c` (GWatch 0.8.15, gwatch-agent 0.8.11, after `main` took 0.8.14 and 0.8.10 for the Playwright upgrade; a patch bump chosen by default, not confirmed with the maintainer). Closed #210, #211, #225. #295, #299, #204, #208, #250, #300, #302, #216, #217 and #201 are fixed here and can be closed once this is merged. Run: `go vet`, `go test ./...` (root and `mcp/`), `npm test`, `npm run typecheck`, the Markdown link check. Not run: Playwright, PostgreSQL/MySQL (the new `type NOT IN` clause in `ListEvents` relies on CI's database jobs), Windows/macOS, a real agent against a real self-signed server (#295 is covered by a test with two `httptest` TLS servers). Behaviour to know about: an action saved with `{{body}}`, `{{message}}` or `{{query.*}}` in `repo` or `workDir` now fails instead of running; #217 hides the badge and the prompt for a development build but adds no "development build" line to Monitor health (Settings › Updates already says it); #201 pins `toolchain go1.26.11`, which needs raising with each Go patch release.
- 2026-12-05 — Claude Code: CI split into pull-request (`ci.yml`), nightly-when-main-changed (`nightly.yml`) and release (`release.yml`) tiers, each check running once, on `claude/elegant-pascal-g8uqzr`. Advanced GWatch to 0.8.13 and gwatch-agent to 0.8.9 (Release version validation counts a release-workflow change against both apps). Nightly failures on `main` open or update a `nightly-failure` issue (`scripts/ci/nightly-report.sh`), closed by the next passing run. Not verified: the nightly and release tiers have not run yet, and actionlint/shellcheck could not be installed here; `scripts/ci/nightly-status.sh` and `nightly-report.sh` were tested against a stubbed `gh` only. The 0.8.11 and 0.8.12 CHANGELOG headings still say "not yet released" although both were published. The first real release after this merges needs a nightly run on the release commit first (`nightly-passed`). govulncheck now runs only at release time; the old weekly schedule that also scanned is gone.
- 2026-11-14 — Claude Code: 0.8.12 / agent 0.8.8 on `claude/nice-shannon-qo6fq6` (alert outbox, re-check interval, flap detection, short-lived certificates, DNS-lookup hint, rollup percentiles, #210, #211, `testing/synctest`). Version is a patch bump by default; the maintainer may prefer 0.9.0 for this much. Not verified locally: PostgreSQL/MySQL (the new `alert_outbox` table and `rollups.latency_hist` column rely on CI's database jobs), Windows/macOS. Left for later: #211's suggested free-disk-space check in the retention loop; `evaluateDownLocked`'s acknowledged-incident read under the engine lock (mentioned in #210); per-check overrides for the re-check interval; CSV history export does not include percentiles. #210 and #211 can be closed once this is merged.
- 2026-11-10 — Claude Code: Spec-Driven Docs set up. Items marked "Inferred — maintainer to confirm" in `development-docs/` need a maintainer's review. #225 (refresh the roadmap) is addressed by the new `productRoadmap.md` and can be closed once this change is merged.
