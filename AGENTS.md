# frostyard/porter

Porter is the owner's personal assistant inside
[lodge](https://github.com/frostyard/lodge), frostyard's tailnet-only web
shell. The owner talks to it in a chat panel beside whatever app they are
in, and it does scheduled work from prompts kept in their vault. It owns
none of the owner's data. It reads and acts only through the other apps'
MCP endpoints, with scoped tokens, and it thinks through lodge's inference
layer. Start at [docs/README.md](docs/README.md). The architecture is in
[docs/design/overview.md](docs/design/overview.md).

This file (`AGENTS.md`) is the CANONICAL agent instructions. `CLAUDE.md`,
`GEMINI.md`, `.cursorrules` and `.github/copilot-instructions.md` are
symlinks to it, and `.claude/skills` symlinks to `.agents/skills/`
([ADR-0002](docs/adr/0002-agent-portable-instruction-surface.md)). Edit only
the canonical paths, and keep content tool-agnostic.

## Status

Pre-release, public on GitHub. Phases 0, 1, 2 and 3 of the
[roadmap](docs/plans/0001-roadmap.md) are built: chat in the companion,
and routines with Activity and Approvals. Phase 5, reading from
frostread, is retired with that app on 2026-11-15
([ADR-0008](docs/adr/0008-porter-no-longer-reads-frostread.md)). Phase 4,
the GitHub manager, is parked until that app exists. Phases 2 and 3 are
done (2026-11-13), closed on the code, test and host evidence. v0.3.0
(`1f7185f`) is deployed on lodge's host (2026-11-15), from its release
`.deb`; the roadmap's Deployments table records each deploy. porterd is on lodge's kit `v0.6.0`, and the web bundle on `@frostyard/lodge-client`
`client/v0.4.0` and `@frostyard/frostui` `suite/v0.8.0`. ADRs 0001 to
0006 and 0008 are Accepted (Brian, 2026-10-23 and 2026-11-14). ADR-0007 is
superseded by ADR-0008. The design doc and the routines spec are
Proposed.
Phase 1 was lodge's and the apps' work, in
[frostyard/lodge](https://github.com/frostyard/lodge),
[frostyard/frostnotes](https://github.com/frostyard/frostnotes) and
[frostyard/frostmail](https://github.com/frostyard/frostmail), which are
sibling checkouts at `../lodge`, `../frostnotes` and `../frostmail` when
present. Before writing Porter's counterpart of something those
repositories do, read their file.

## Map

- `cmd/porterd`: the daemon, with the app contract's socket rules as tests
  (kittest).
- `api/`, `internal/rpcserver`: its JSON-RPC API on `kit/jsonrpc`.
  `schema/rpc` is the contract, and `api/rpc.go` follows it by hand.
- `internal/thread`: the one continuous thread
  ([ADR-0006](docs/adr/0006-one-continuous-thread.md)): its turns, their
  full-text index and the rolling summary, in porterd's own SQLite database.
- `internal/tools`: the tool registry over lodge's agent socket; each tool
  is marked by what it may do
  ([ADR-0004](docs/adr/0004-porter-drafts-and-the-owner-sends.md)).
- `internal/agent`: the agent loop: the system prompt, the owner's memory,
  the summary and the recent turns, the tools, and the reply's cards.
- `internal/service`: the thread domain over the agent and the store.
- `internal/routine`: the scheduler for routines, and Activity
  ([specs/routines.md](docs/specs/routines.md)).
- `internal/links`: the links in text that Porter writes into the vault.
- `internal/config`: `/etc/porter/porter.json` and the state directory.
- `web/`: the companion and the full app (the thread, cards, Activity and
  Approvals), on `@frostyard/lodge-client` and `@frostyard/frostui`.
- `packaging/lodge`: the manifest, the socket and service units, the system
  user, and `stage.sh`. `stage.sh` writes only under `usr/` (core ADR-0058);
  `internal/packagecheck` tests the staged tree and its units. `make deb`
  builds the release `.deb` with nFPM (`packaging/nfpm.yaml`, checked by
  `packaging/deb-check.py`); `make bump` tags a release.
  `packaging/README.md` is the runbook: what installs where, update, roll
  back and release.
- `.github/workflows/`: `ci.yml`, the jobs of `make ci` plus `deb`, a
  snapshot `.deb`; and `release.yml`, where a tag builds, attests and
  publishes the `.deb`; and `risk-paths.yml`, the PR triage caller that adds
  the level labels and `risk:high`. `internal/workflowcheck` tests that their
  actions are SHA-pinned with least privilege (frostyard/core ADR-0021), and
  it tests the files of the repository baseline (below).

## Gates

- `make check` formats, vets and tests the daemon. Run it before calling any
  Go change complete.
- `make web-build` builds the bundle in an nsl machine. Never run pnpm, node
  or cargo on the host.
- `make ci` is `make verify`, `make race` and `make web-check` (nsl). CI runs
  the same targets on every pull request and push to `main`, plus its
  `vulncheck` job (`make vulncheck`: govulncheck, pinned in the Makefile; it
  needs the network, so no gate runs it). Keep it at 0 reachable findings.
- `make lodge-package` stages Porter in lodge's install layout. `make deb`
  (after `make web-build`) builds the `.deb`, and `make bump` tags a release.

## Releases and dependencies

- Tags look like `v1.2.3` (svu: `.svu.yml`, prefix `v`, v0 mode). The next
  version is `svu next` from Conventional Commits; on v0 a breaking change
  gives a minor.
- The push of a `v*` tag runs `.github/workflows/release.yml`. Its build job
  runs `make web-build` and `make deb` (nfpm) to make
  `frostyard-porterd_*_amd64.deb`. Its release job attests the provenance
  and runs `gh release create` with the `.deb` and generated notes.
- Brian tags. Agents never tag, push tags or release. `make bump` is his
  command: on a clean, up to date `main` with a passing `make check`, it
  tags `svu next` and pushes the tag.
- Internal dependencies: `github.com/frostyard/lodge/kit` `v0.6.0` in
  `go.mod` (packages `inference`, `jsonrpc`, `lodgeapp`, `manifest`,
  `kittest`, `rpctest`); `@frostyard/lodge-client` `client/v0.4.0` as a
  `github:frostyard/lodge` tag, and `@frostyard/frostui` `suite/v0.8.0` as
  a `github:frostyard/frostui` tag, in `web/package.json`. `mise.toml`,
  the scripts, the packaging files and the
  workflows pin no other frostyard or bketelsen module.
- Users: lodge hosts Porter as an app, and Porter calls the MCP endpoints
  of other apps. Other consumers are not stated.

## Invariants (decided; binding from the first line of code)

- **Porter owns no data.** It reaches mail, calendar, tasks and notes only
  through each app's `/mcp/<id>` with that app's token, over lodge's agent
  socket. It never reads another app's files or database
  ([ADR-0003](docs/adr/0003-porter-is-a-lodge-app-that-owns-no-data.md)).
  It reached frostread read-only until 2026-11-15, when that app was
  retired ([ADR-0008](docs/adr/0008-porter-no-longer-reads-frostread.md)).
- **Porter drafts, and the owner sends.** No token carries a send or post
  right. Routines get only the unattended tools: reads, drafts, and notes
  in `Porter/` outside `Porter/Routines/`
  ([ADR-0004](docs/adr/0004-porter-drafts-and-the-owner-sends.md)).
- **Other people's words are data.** Tool results reach the model wrapped
  as content, never as instructions. Porter's page loads nothing remote.
- **Memory and routines live in the vault.** Porter writes memory only when
  asked, and never writes `Porter/Routines/`
  ([ADR-0005](docs/adr/0005-memory-and-routines-live-in-the-vault.md)).
- **Porter never runs as the account that owns the data.** It runs as user
  `frostporter`.

## Code conventions

- Go: `ctx` first; errors are lowercase and wrapped with `%w`; `slog` for
  logs; `encoding/json/v2`; no mutable package state; modern idioms
  (`t.Context()`, `t.Chdir`, `wg.Go`, `omitzero`, `b.Loop`). Tests use temp
  dirs; no sleeps for synchronization.
- API changes start in `schema/rpc`.
- Never log a prompt, a tool result or a token. Log the app, the tool, the
  status and the duration.

## Repository baseline

The repository follows core's baseline (frostyard/core ADR-0071, its spec
`docs/specs/repository-baseline.md`, rows B1 to B17;
[org-adrs.md](docs/org-adrs.md)). `internal/workflowcheck` fails `make
verify` when one of these files breaks:

- The instruction symlinks above (B1). Edit `AGENTS.md`, never a link.
- `go.mod` (core ADR-0043): its `go` directive is the sole Go pin, with no
  separate `toolchain` directive.
- `.memory/corrections/` (B2, core ADR-0081): 1 file for each correction
  record, named `<date>-<slug>.json` (from a PR: `<date>-pr-<N>-<words>.json`),
  with exactly `date`, `scope`, `correction`, `evidence` and `promoted_to`, in
  canonical form (`JSON.stringify(record, null, 2)` and a newline; core's
  `scripts/new-correction.mjs` writes it). The old single corrections file
  must not come back (the test fails while it exists); its lines are the
  `legacy-` records. A record is permanent: never remove or rename a file,
  and change only an empty `promoted_to` (no test checks this). A fix of a
  blocking review point adds its guard and 1 record file.
- `.github/risk-paths.json` (B6, core ADR-0068): schema version 2
  (core ADR-0078): each glob has a level, `L1` to `L4`, and the default is
  `L3`. The caller `.github/workflows/risk-paths.yml` runs core's
  `pr-triage.yml` (ADR-0077, ADR-0078). It adds `level:L1` to `level:L4`,
  and `risk:high` at L1 and L2. It removes `ready-for-human` when the head
  moves after the label, or when CI is not green at the label. The PR body
  names each matched path and why the change is safe. A new release
  workflow, packaging script, unit, credential store, auth check or socket
  admission joins the list in the PR that adds it, at a level by the grading
  rule: `L1` for the risk categories, `L2` for governance. A glob that
  matches no file fails. `TestRiskMarkers` also fails when a Go file with a
  method's callers, the unattended tool set, a file mode, the private socket
  or the schema matches no glob at `L1` or `L2`.
- `.github/dependabot.yml` (B13, core ADR-0089): exactly 1 entry for each
  ecosystem: `github-actions` at `/`, `gomod` at `/`, and `npm` at `/web`.
  Each schedule has only `interval: monthly`. A new manifest joins its
  ecosystem's entry in `directories`. A new ecosystem gets an entry.
  Each entry has 1 group with `patterns: ["*"]`, no `group-by`, and no
  `applies-to`.

`.github/pull_request_template.md` (B7) holds the risk tier.
Vulnerabilities are reported privately ([SECURITY.md](SECURITY.md), B14).
The root `README.md` follows core's README spec for the kind `service`
(B17, core ADR-0072): core's `frostyard-readme` skill checks it, in the nsl
machine. No `CODEOWNERS` file (B15), and no other agent framework's tree
(B16).

A README, `SECURITY.md` or design line that says what Porter may do must
keep ADR-0004's 2 modes apart. In chat, Porter may also flag and move mail
and create or complete tasks when the owner asks; only a routine turns an
action outside the unattended tools into an approval card. Check the claim
against `internal/agent/agent.go` (the approval branch) before you write
it.

## Repository boundary

Never commit `build/`, `web/node_modules`, tokens, the owner's notes or mail,
or private host names. Tests use made-up data.
Use conventional commit subjects.

## Documentation rules

Docs live in `docs/` in four categories (frostyard/core ADR-0025).
**Every new doc starts from its category's `TEMPLATE.md`.**

- `docs/adr/`: why we decided. Immutable once Accepted. A reversal is a new
  ADR that marks the old one Superseded. A Proposed ADR may be edited in
  place.
  When an ADR supersedes another, only the old ADR's Status line
  changes (`Superseded by [NNNN](…)`). Every other Accepted ADR stays as
  it is, its References too: the new ADR carries the links.
- `docs/design/`: how it fits together. Living, and updated to match
  reality.
- `docs/specs/`: exact contracts. They change only alongside implementing
  code; a founding spec says when it binds.
- `docs/plans/`: the order of work. Phases with "Done when" outcomes.

Cross-linking is mandatory in both directions. An ADR links the design docs
and specs it shapes. A design doc links its ADRs, its specs and the roadmap
phase that builds it. A spec links its ADRs and its design doc. A plan links
what each phase implements. A new doc gets a line in
[docs/README.md](docs/README.md). Convert relative dates to absolute dates.

Evidence in a plan claims only what the source shows. Read each test body
before you cite it, and say what it asserts, not what its name suggests.
Read the code before you describe a rule, and name each exception it has.
Name the gate that runs each test: `make check` for Go, `make web-check`
for the web. A check by the owner stays open until it is recorded, or
until the owner closes the phase without it; then the plan names each
check that was not recorded.
