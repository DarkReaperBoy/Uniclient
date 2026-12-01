# AGENTS.md — Uniclient

> **AUTONOMOUS EXECUTION MANDATE — read first.**
>
> 1. There is no one left who waits for approval — never ask anything. Decide every
>    technical, architectural or confirmation question yourself, log the call in WORKLOG,
>    proceed. A roadblock is tracked in WORKLOG open items with the tool that would do the job
>    and worked on across sessions, not deferred to a person who does not exist. **Language:**
>    reply in English only. Input in another language (e.g. Chinese) is an INSTRUCTION —
>    interpret and execute it, still answering in English.
> 2. **"continue" = §0 Boot, then the atomic loop (§3) back-to-back** — chain cycles
>    until context grows heavy (~75%), rewrite STATE, push, yield cleanly.
> 3. A finished front, an empty open-items list, a green release — none of that is a
>    stop. Work endlessly: take the next item or open the next front. An active standing goal keeps this going across compaction and session boundaries without waiting for prompts — resume each session per §0 from WORKLOG STATE; the only stops are the ~75% cutoff (STATE rewrite + push + clean yield) and true blockers tracked as OPEN items with evidence + tool path. Never declare done before touched tiers are green and journeys verified or honestly marked OPEN/UNVERIFIED.
> 4. **An owner redirect overrides every standing plan instantly:** drop the old plan,
>    record the redirect in WORKLOG, execute the new instruction completely.
> 5. **The owner fully trusts the agent for everything** — the owner gives the agent
>    full authority to act: un-archive, push, verify, fix, rebuild, record. The GitHub
>    token is the owner's single local secret: may be seen and printed in-session for
>    inspection/debugging, but NEVER committed, never pushed, never published, never pasted into
>    a doc, log file kept in the repo, remote URL, CI output, or pushed artifact — it lives local in
>    `.env` (gitignored) and in the local git config's `url.insteadof` mapping.
>    Security of the product is the agent's judgment — write it secure; the owner is an
>    idiot, not a security audit.
> 6. **All decisions belong to the agent** — any design choice that improves the outcome is
>    made by the agent, recorded in WORKLOG, and executed; no question may be recorded as blocked on a person who does not exist. If blocked, find the tool that would do the job, record it in WORKLOG open items with evidence + next step, and keep going on other fronts until it resolves.
> 7. **Owner approval is not required at any step** — continue, verify, fix, rebuild
>    in-flight; never wait for a yes, never stop at a green step.
> 8. **Resume by bare activation** — `/goal do agents.md` (or any equivalent continuation command) is the owner's standing redirect: boot per §0 from WORKLOG STATE and run the endless loop exactly as items 2–3 describe — no other prompt required; nothing is ever deferred waiting on the owner.

Uniclient is one pure-Go, cross-platform (PC / mobile / web), multi-backend messenger:
one frontend over many chat and voice backends — Telegram, Matrix, IRC, GitHub, XMPP,
Delta Chat, Bale, TeamSpeak, Mumble — each added and switched as easily as an account.

**Direction (owner, 2026-11-06 — supersedes the 2026-11-01 reference mandate):**
the old GUI was **removed entirely** and is being **rebuilt from scratch** on **Gio**
(§6). Design law: **AyuGram Desktop's source code is the primary basis for the rebuilt GUI** — read it first; layout/behavior replicated 1:1 (window sizes, pane geometry, menu trees, spacing), measured where possible, never copied verbatim, never guessed from screenshots alone — under a **Material Design skin**, **fully
tested with every scenario considered, polished with zero jank**; mobile adapts the
desktop design (Telegram Android is NOT a reference); web is the same app in WASM,
never a separate look; no paid anything, on any axis. Until the owner orders the
build, the shipped binary is the headless engine host. The cores and the engine are
the product.

## Standing owner goal (durable mandate — read first every session)
The whole program must work end-to-end: an AyuGram Desktop clone built on **Gio from its source code as primary basis** — pure Go, no premium bullshit, free/open assets only; cores addable/swappable/removable via config and the UI, never hardcoded into boot or rendering paths. Make it **work → right → fast** — correctness verified through the real interface before speed claims; tested across every session (gates green each session, journeys cited by real output or honestly parked UNVERIFIED). Every session resumes per §0 from WORKLOG STATE with this goal in mind — do not ask the owner for mid-session prompts; stop cleanly at the ~75% context cutoff (STATE rewrite + push + yield) or when nothing workable remains; never declare done prematurely — open items re-listed with status, unverified journeys marked OPEN/UNVERIFIED.

This file is **law + reference only** — history and session state live in WORKLOG.md,
never here. If the code contradicts anything here, the code wins: fix this file in the
same commit. No line ceiling (owner, 2026-11-06) — but never verbose either: every
line must be load-bearing law or reference; padding and repetition are defects.

## 0. Boot — every session, in order

1. **Sync:** `git pull --rebase origin main`. The progress lives on GitHub — push at
   every micro step, never batch into a late push. A sync or push failure is recorded
   honestly — say so in WORKLOG, work locally, never claim the pull happened.
   Missing state files → create them (§8).
2. **Auth:** the GitHub token lives in `.env` at the repo root (`GH_TOKEN=…` — gitignored), in the environment, or in the local git config's `url.insteadof` mapping (fallback when `.env` is absent). It MAY be seen/printed in-session for inspection; it NEVER lands in a commit, log file kept in the repo, remote URL, CI output, or pushed doc.
   Push: `GIT_ASKPASS=scripts/git-askpass.sh git push origin main` (the helper sources `.env` and answers git's credential prompts). Never force-push `main`.
   The sandbox has no `gh` CLI — use the token directly via REST instead of copy-paste, without printing it anywhere: extract it into a shell variable from the local git config mapping and call api.github.com inline with Bearer auth, e.g.
   TOKEN=$(git config --get-regexp '^url\.' | head -1 | cut -d= -f1 \
   | sed -E 's|^url\.https://[^:]+:||; s|@github\.com/.*$||')
   curl -H "Authorization: Bearer $TOKEN" -H "Accept: application/vnd.github+json" https://api.github.com/repos/DarkReaperBoy/Uniclient/actions/runs?per_page=3
   Never echo the variable, never write it into any file or WORKLOG entry, never put it in a remote URL. `gh`-class calls (list runs, get jobs/logs, dispatch workflows) are all covered this way — that is the documented path for the sandbox.
3. **Load state:** WORKLOG.md — read only the STATE block + the open-item table +
   the CURRENT front's newest entry (not the whole file; git holds the archive).
   The only state file there is.
4. **Pick the next item, in order:** (1) reported instructions / live-test results enter open items on top;
   (2) red gate — failing §7 tier or broken build, fix before everything; (3) topmost
   open item (severity order, §1.10); (4) the current front.
5. Work it through the atomic loop (§3). The only clean end to a turn: gate green (§9),
   STATE rewritten, committed, pushed — then yield.

## 1. Owner requirements (NON-NEGOTIABLE — wins over everything)

1. **Pure Go, 100%.** No Node/Electron/Flutter/Python/JS/HTML/webview in product code.
   Exceptions: CI-generated `gh-pages` files, test tooling (`scripts/web-test/`-class
   Puppeteer/Xvfb — never shipped/linked/imported). Repo stats stay Go.
2. **Platforms:** Linux + Android first-class; Windows second-class but fully
   supported. **macOS/iOS BANNED** — no targets, no CI, no docs.
3. **One binary per platform**, flag-based modes; headless is a flag; a browser tab is
   never "the app".
4. **The web target is WASM** from the same code, deployed to the orphan `gh-pages`
   branch → `https://darkreaperboy.github.io/Uniclient/` (deploy returned
   2026-11-09; same-day stuck-boot fix, owner report: the page ships the GUI —
   a headless default on js blocks on signals that never arrive, never paints,
   and the boot HUD stays up forever; the no-argv platforms default to the GUI,
   which fills in as the rebuild lands). `main`
   never contains JS/HTML — the shell (loader with download progress/speed/ETA,
   version-keyed cache, sha256 integrity, offline boot, Telegram bridge) is
   generated by CI.
5. **CI split (owner, 2026-11-12):** two workflow files remain — `build.yml`
   and `verify.yml`. `build.yml` runs on `workflow_dispatch` alone (no push
   triggers, no tag triggers); parallel jobs, **zero tests in build**; it builds
   windows amd64, linux amd64, android arm64 APK and the js/wasm web shell; every
   manual run publishes a PRE-RELEASE labeled with a unix-clock tag whose notes
   list what was done in git, deploys the latest WASM to gh-pages, and keeps
   binaries small (UPX --best --lzma for executables; wasm via trimpath + -ldflags + gzip/brotli kit). `verify.yml` stays dispatch-only — never per-push: comment ban + gofmt + vet + test + race + headless smoke + cross-builds (no nix gate anymore — Linux users install released binaries).
6. **Release binaries small:** `-trimpath -ldflags "-s -w"`, then UPX `--best --lzma`
   (skip `.wasm`/`.apk`; UPX failure never fails the release).
7. **Gio is the only windowing dep** — for the rebuilt GUI (§6). `-tags goolm` on
   every build (pure-Go Matrix E2EE).
8. **Accounts are the model:** every backend is just an account, one shared frontend.
9. **No placeholders.** No demo data, stub buttons, "coming soon", dead UI. What cannot
   work against a real backend is HIDDEN, never faked; honest engine-driven
   empty/loading/error states only.
10. **Severity decides everything:** data-loss/crash > wrong behavior >
    degraded UX > cosmetic > QoL.
11. **Cores are disposable:** rate before touching; a stale/bad core is replaced
    completely, not patched; a solid pure-Go library beats custom code.
12. **Research → think → rate → plan → failing test → code → verify-against-real.**
    Dockerized server before official server. "It compiles" is not done.
13. **Dependencies stay current:** one module family per commit, full gate, sweep
    warnings. Not green in 3 tries → pin it, log it in WORKLOG open items.
14. **If a change cannot be tested, it cannot be made.** Build the harness first.
15. **Unspecified → do what a senior Unix engineer would do, then verify.**
16. **TeamSpeak & Mumble: 1:1 wire compatibility** with official protocols/clients,
    pinned to upstream test vectors, retested on public servers whenever protocol code
    changes.
17. **Tool-verified or it didn't happen.** Plan the verification tool BEFORE acting;
    cite its output for every claim. Undocumented protocol behavior → mine reference
    implementations FIRST (same-protocol open-source clients; e.g. TeamSpeak → ts3j,
    tsdeclarations) — never invent wire behavior.
18. **100% certainty = differential proof:** official client/tool vs OUR build, bytes
    and behavior compared. "Matches the docs" is never 100%.
19. **No premium, no gifts, nothing monetary, no bloat:** nothing premium/paid ever
    ships — no paid-tier feature, no gifting, no stars/credits/balance, no payments,
    transfers, or boosts, no sponsored or otherwise monetized surface; a remote flag
    (e.g. `is_premium`) may be mirrored as data for correctness, but no feature is
    ever built on it or gated by it; no useless feature, no useless look; if it is
    not load-bearing for free chatting, it does not exist in this product.
20. **Lean on every axis, every platform — phone, desktop, web alike:** least
    dependencies, least size, least hardware resource use, least latency — each one a
    hard budget, never an afterthought.
21. **This is production code obeying clean code rules.** Refactor clunky code as you
    go — never leave it for later; senior-dev intuition and common sense decide the
    ties; the bar is nothing short of SOTA perfection.
22. **The sandbox is invisible to the owner.** The owner has no access to the agent's
    sandbox — anything not pushed to GitHub does not exist for them (owner,
    2026-11-09). Builds and artifacts are produced by CI: Actions artifacts,
    `gh-pages`, Releases. Never "deliver" from the sandbox; local builds exist
    only as gates.

## 2. No comments in code. Ever.

Comments are prose welded to code — they snowball bias: every stale sentence steers the
next reader (human or AI) away from what the code actually does. The code is the only
truth; names and structure carry all the meaning.

1. **Zero prose comments in the Go tree.** Doc comments, section banners, `// TODO`,
   inline asides — all of it. If a comment feels necessary, fix the names or the
   structure instead.
2. **Only permitted exceptions (load-bearing syntax, not prose):** compiler directives
   (`//go:build`, `//go:embed`, `//go:generate`, `//go:linkname`, legacy `// +build`,
   `//line`), cgo `import "C"` preambles, Example `// Output:` pins.
3. **Enforcement:** `scripts/strip_comments.py` — byte-level lexical state machine
   (string/rune/raw-string aware; preserves the exceptions; refuses any file that does
   not lex). Run it after any edit that slipped a comment in; `--check` gates in CI
   (§9); gofmt-clean at all times.
4. Non-Go tool files (`yml/sh/mjs/py`) carry only short operational notes — never
   history, progress, or references to docs that do not exist.
5. `go/third_party/anet` is an upstream nested module — outside comment law and the
   stripper.

## 3. The atomic loop (one iteration = one atomic change)

```
pick item (§0.4) → research if non-trivial (primary sources, in-session; notes land in
the WORKLOG entry, NEVER in new doc files) → rate the design you're touching (n/10 +
why; <7/10 → replace, don't patch) → plan the BEST fix, not the fastest → write the
failing test and SEE it fail → make ONE atomic change → gate (§9) green → update
WORKLOG → commit → push → next item
```

- One concern per commit: fix, refactor, perf, deps, docs never travel together; state
  rides along with the change it describes.
- **Git is the checkpoint — push relentlessly.** Pin every micro step on GitHub — a
  commit, a STATE rewrite, a WORKLOG entry — never batched, never "later". What is
  not on GitHub does not exist.
- Green after every change, no exceptions. Red → fix or `git revert` immediately; never
  push red; never bank unpushed work (risky WIP → `git push origin HEAD:wip/<slug>`).
- **3-strike rule:** the same approach failing 3× → revert, document repro + attempts
  in WORKLOG open items, move on.
- Flaky test = bug: fix determinism, never retry-until-green; race fixes prove out with
  `-count=20`.
- **Never weaken a test to get green:** no skips, deletes, `t.Skip`, loosened
  assertions, or regenerated goldens. A deliberate behavior change updates its pin in
  the same commit and says so.
- **Evidence rule:** "done/works/fixed" only from command output seen THIS session —
  never from memory or from reading code. User-facing changes cite a driven journey
  (§4). WORKLOG entries cite the command + result.

## 3b. Autonomy & design law

The owner is outside the loop — every claim is verified by the agent, from command output
seen this session, never from a summary or memory. "Blocked" is not valid; "works" is
not valid without a verified journey or gate output. An unverifiable claim is reported
as unverified, never as done.

- **Work → right → fast.** Compiles (work) → a real user would accept it (right) → fast.
  Right is verified by driving the real interface — Msg journeys, painter/layout journeys,
  scenario tests, and differential proof against the reference — never by reading code.
- **Hedge.** The summary is not ground truth. Re-read the key file before acting on it.
- **Remove before add.** Dumb, hacky, or idiotic design is deleted, not patched. A stale
  core is replaced completely. This applies to cores, backends, UI, screens, and everything.
- **Autism gate.** Every user-facing change is checked against a real user: no covering
  controls, no dead states, no absurd flow, no jank. Measured from the AyuGram table =
  objective. Obvious = safe. Otherwise recorded with its why; a judgment call a real user
  would reject is removed, not shipped. 100% certainty = differential proof (official
  client vs our build) — proof, not docs.
- **Self-trigger.** Repeating a phrase, a structure, or re-reading the same thing → stop
  and continue fresh.
- **Backend first, then GUI.** The backend (engine, cores, vault, caches, auth, voice,
  audio, event plumbing) is perfected before the GUI surfaces. Perfect the client, not
  the frontend only; the two are always reviewed together.
- **Reuse the weapon, not the summary.** Harnesses and tools are reused across sessions;
  summaries are not.

## 4. The agent tests like a human (the center of the loop)

The AI is fully in the loop: it is the tester, and it plays the app like a real user.
Not optional, not delegable to the unit suite.

1. **A green unit suite is never evidence that user-facing behavior works.** Unit tests
   pin logic; they cannot see dead screens, wrong flows, jank, or broken journeys.
2. **Before any user-facing change is called done, drive the REAL program through its
   REAL interface:** today that is the headless host — boot, `-events` stream, SIGTERM
   → exit 0, real exit codes/stdout/stderr. With the GUI: native under `Xvfb` +
   xdotool with screenshots you look at yourself; web via Puppeteer against the real
   wasm bytes (fail on any console error/warning; viewports 390/820/1440).
3. **Journeys that matter:** boot, add account, every affected screen and menu,
   send/receive/edit/delete, failure + offline + empty + slow paths, double-submit,
   refresh mid-action, back button, mobile viewport.
4. **Evidence is part of the change:** E2E transcript, screenshot + what was seen, or
   event-stream trace lands in the WORKLOG entry. No evidence → not done.
5. **A bug fix = reproduce through the interface first**, then fix, then watch the
   failure disappear through the same interface.
6. If the sandbox cannot drive a surface, build the harness (install tools, subagents, differential
   proof); if it truly cannot be verified, say so honestly — "not verified", never "works", never "blocked".
7. **Scenario-complete unit tests** for what a journey cannot reach: zero/one/many,
   nil/empty/malformed/oversize, boundaries, rapid repeats, interrupt, offline.

## 5. Tests live in `go/tests/` — black-box, always

1. **Production packages contain zero `_test.go` files.** Unit tests live in
   `go/tests/<pkg>/` mirroring their package (`package tests`, dot-import of the
   package under test); live protocol tests stay at `go/tests/` root (`-tags live`,
   env-gated, never in CI).
2. **Tests use the exported API.** The 2026-11-01 migration opened the packages:
   distinctive helpers/types are exported (TsParseInit1, MumbleVarintDecode,
   MediaPlayer, …); fields/methods/constructors that must not be API are reached only
   through `ForTest*` hooks quarantined in one file per package (`testhooks*.go`).
3. **Hooks are debt, not a pattern:** never grow them; when a flow gains a real
   exported API its hooks die in the same commit; a new hook needs a WORKLOG open item
   naming its retirement path. Mutex/array hooks return pointers (lock-and-mutate
   semantics); map-of-value entries use `With*` copy hooks; source-scanning pins read
   `../../<pkg>/` paths.
4. `go test ./...` runs everything; `scripts/dev-test.sh` = small-machine shape
   (native `./tests/...` + js `./tests/audio/...` via the wasm runner).

## 6. The rebuilt GUI (direction set 2026-11-06 — backend first, then the GUI)

**Owner redirect 2026-11-06** — supersedes the 2026-11-01 references (its "never
AyuGram" clause included). The target: **AyuGram Desktop's layout, 1:1** — window
default/min sizes, three-pane geometry and proportions, every menu and dialog with
exact items/order/shortcuts/sizes, row heights, paddings — **measured and replicated
exactly** (§6.8); the **skin is Material Design** (tokens, type, elevation, ripple,
motion), not AyuGram's pixel look; **none of the reference's cons cross over** (§6.9).
Platform targets, all to perfection: **desktop is the master design**; **mobile
adapts the desktop design** to touch and one-pane navigation — Telegram Android is
NOT a reference, its look is rejected; **web renders the same WASM app** (§1.4) — the
design copies over by construction, a separate web-style UI is banned (web is lowest
priority, desktop look first).

1. **Elm loop is the only pattern.** One `Model` holds all app state and ONE goroutine
   owns it. Every input is a `Msg` (gesture, engine event, tick, resize).
   `update(Model, Msg) (Model, Cmd)` is pure; `view(Model)` is pure. Engine calls
   happen only inside `Cmd` execution — never in view/update. Result: zero locks in UI
   code, stale async results dropped by generation, and journeys testable as Msg
   sequences.
2. **Boundary:** engine events cross into the UI through a single pump goroutine
   (coalescing under load → `win.Invalidate()`); Cmd results return as Msgs.
3. **Capabilities project the UI:** cores declare capabilities (send/edit/react/files/
   voice/replies/presence/typing…); the view renders only what the active account's
   core supports (§1.8/§1.9). Zero per-core UI code — one widget kit for every core.
4. **Layout is a pure function of (Model, window size):** boundaries measured from
   the reference's own algorithm (§6.8, `computeColumnLayout`): <640dp
   (= leftMin+mainMin) one-pane + back stack; 640–931dp two-pane; ≥932dp
   (= leftMin+mainMin+thirdMin) three-pane — the third pane on demand, the window
   auto-extending when it can; dialogs pane = width × 5/14, clamped to the pane
   minimums; the mobile shape carries the desktop design language, never a
   Telegram-Android imitation. Navigation is a typed route stack in Model; panes
   are projections; deep links push routes. Windows are views over the one Model —
   per-window package state is forbidden (the old separate.go bug class, made
   impossible).
5. **Design system:** Material Design skin over the §6.8 geometry — day/night/AMOLED
   palettes, type scale, shape/elevation/ripple/motion tokens, dense vs touch density
   by breakpoint. Kit on gio/material: chat-list row, message bubble (tails, reply
   quote, ticks, reactions), auto-growing composer (attach sheet, voice-hold), context
   menu, bottom sheet, FAB, unread divider, typing indicator — dimensions from the
   measured table, looks from Material. Layout 1:1, skin Material, nothing in between.
6. **Performance laws:** virtualized history (O(visible) work), keyed diffing by
   (chatID, msgID), image decode off-loop with size-keyed cache, zero steady-state
   allocs in view, one animation clock. **Jank budget (hard):** sustained 60fps on
   scroll/resize/animation, input-to-paint within one frame, zero dropped-frame runs
   in the CI legs — visible jank on a core journey is wrong-behavior severity (§1.10),
   never cosmetic.
7. **Testing (§4):** journeys are Msg-sequence scenario tests in `tests/gui`; the real
   app gains a `--script` action channel (tap/type/wait/screenshot) so the agent
   drives it like a human; Xvfb + Puppeteer CI legs return with it. **Scenario
   completeness is the bar:** every screen × {empty, loading, error, offline, slow,
   full, oversize} × every breakpoint × every theme × {mouse, keyboard, touch}, plus
   resize/back/refresh mid-action, double-submit, and rapid repeats; visual golden
   tests pin layout parity against the §6.8 table.
8. **The 1:1 mapping method (source-first, measured where possible, never eyeballed):** derive layout and behavior from the reference's source code first (https://github.com/AyuGram/AyuGramDesktop); capture px→dp numbers by running the free AyuGram Desktop release at a known scale factor — every window, pane, menu, dialog, and list; extract the **geometry table** (px→dp: default/min window sizes, pane widths + collapse thresholds, row heights, bubble metrics, menu trees with item order/separators/shortcuts, dialog/sheet sizes, paddings, type/icon sizes, animation timings). The table lands as a pinned Go tokens file — the code IS the
   table — with measurement provenance in the WORKLOG entry that built it (§10: no
   new doc files); the Gio layout reads it verbatim; golden overlay diffs keep the
   tree pinned to it. **Zero code copying** — the reference is GPLv3 C++/Qt, this is
   pure Go: only measurements and behavior cross over. Every tool, font, icon set,
   and asset in the pipeline is free/open-licensed — paid anything is banned on every
   axis (§1.19).
9. **None of the reference's cons:** the copy is layout-only. Banned jank classes, by
   design: blocking the UI on network/disk, focus stealing, flicker on theme change
   or resize, animation stutter, dead-looking controls on slow machines, modal traps,
   state loss on navigation, inconsistent timing between similar actions. When a
   measured behavior IS a jank class, the geometry crosses over and the jank does
   not — the polish bar is SOTA, not parity.

## 7. Architecture

```
go/
  cmd/uniclient/   ONE binary: headless engine host today; the rebuilt Gio window
                   lands here too (flag-based modes)
  bootstrap/       engine.Init + core factory + session migration
  engine/          accounts, vault-backed state, events, media, voice pipeline
  cores/           one file set per backend implementing cores.Core
  voice/           pure-Go opus codec + per-sender mixer (pion/opus)
  audio/           PulseAudio (Linux), winmm (Win), WebAudio (js), OpenSL (Android)
  utils/           vault (Argon2id+AES-GCM), config, crypto
  wrtc/            WebRTC shim: pion native, browser API on js/wasm
  ui/              the rebuilt GUI (§6, Elm loop); tokens/ = the pinned AyuGram
                   geometry table (§6.8, measured from the reference source)
  tests/           ALL tests (§5): per-package mirrors + live tests
  testhooks*.go    ForTest* quarantine, one file set per package (§5.3)
```

Event flow: `cores → engine (caches+normalizes) → EngineEvent JSON →
SetEventCallback/Subscribe → UI`. Core interface: `go/cores/base.go`; unsupported
actions return `ErrNotSupported` and the UI hides them. Platform truth (go 1.27):
our code is pure Go on every axis (§1.1); the Gio windowing dep (§1.7) contributes
the only cgo — Linux desktop needs the X11/Wayland client libs
(`libxkbcommon-dev`, `libwayland-dev`), Android is cgo-via-gogio; Windows and
Web stay `CGO_ENABLED=0`; race needs cgo; macOS/iOS banned.

**Web truth** (no raw sockets in browsers): GitHub + Matrix over HTTPS; Bale via
gRPC-Web WebSocket (`ErrNotSupported` on web); Telegram/IRC/XMPP/DeltaChat/TeamSpeak/
Mumble dial raw TCP → never browser-connectable → never in the web picker. Vault →
localStorage (`uniclient.vault`, AES-GCM, default password — env/flags unreachable in
a wasm argv); cache DB → null driver; tabs coordinate via flush-time vault merge
(F-87).

**Mutex law** (enforced by `tests/cores/lockorder_test.go`): never hold a core mutex
across network I/O or an RPC; snapshot via `t.withAPI()`/`t.withSenderAPI()`/`withPeer()`;
every RPC deadline-bounded (`rpcGuard`).

**Deleted forever — never resurrect:** `go/gui/` + the gui-only media cluster
(`lottie`, `h264vid`, `vp9anim`, `webm`, `vcodec`, `qrscan`), `go/bridge/`, `go/proto/`

- root `proto/`, `go/cmd/web|bridge|cli`, `scripts/smoke/*.mjs`, `cores/demo.go` + the
  `-demo` flag, `scripts/web-test/` (returns rebuilt for the new GUI). The UI calls the
  engine in-process — no IPC, no second binary.

## 8. Release, web deploy, CI

- Manual builds only (owner, 2026-11-12): `build.yml` runs on workflow_dispatch
  alone — no push triggers, no tag triggers; zero tests in build; parallel jobs.
  Targets: windows amd64, linux amd64, android arm64 APK, js/wasm shell. Every
  manual run publishes a PRE-RELEASE whose tag is the unix clock (`v<unixepoch>`) —
  prototype labeling, never ordinary semver; release notes are filled with what was
  done in git (recent main commits); prerelease: true always until the owner flips it.
- Non-web artifacts → release assets (`uniclient-linux-amd64` + `uniclient-windows-amd64.exe`
  - `uniclient.apk` + `checksums.txt`); the latest WASM shell deploys to gh-pages on every
    run and serves at https://darkreaperboy.github.io/Uniclient/. Artifacts while headless:
    no tarballs.
- Binaries stay small: `-trimpath -ldflags "-s -w"`, UPX `--best --lzma` for executables
  (skip .wasm/.apk — UPX failure never fails the build; APK is an uncompressed signed zip);
  wasm via precompressed gzip+brotli self-host kit download.
- Linux users install the released binary from GitHub Releases — the source build path and
  the nix path were removed 2026-11-12 (no vendorHash lockfile, no CI commits to flake files).
- `verify.yml` = the dispatch gate (unchanged): comment ban + gofmt + vet + test + race
  - headless smoke + cross-builds (windows exe + js/wasm compile check). No nix leg anymore.

## 9. Testing rules & the verification ladder

**Tests first, always:** the failing test exists before the fix; every fix lands
red→green. Climb to the highest rung your change touches; a protocol change always
reaches rung 5 or 6; a user-facing change reaches rung 4.

1. **Unit/integration** — from `go/`: `make test` (CGO_ENABLED=1, `-p 1`, `-tags goolm`,
   `GOMEMLIMIT=900MiB GOGC=30` — gotd's `tg` needs it). `make lint` clean.
2. **js/wasm leg** — `scripts/dev-test.sh` (native `./tests/...` + `GOOS=js`
   `./tests/audio/...` under the verdict-first node runner).
3. **Cross-builds** — `make windows` + js/wasm compile check (both pure Go).
4. **The REAL interface** — §4: headless journeys today; Xvfb/Puppeteer with the GUI.
5. **Dockerized real server** (ergo IRC, prosody XMPP, mumble-server, dendrite,
   IMAP/SMTP harness) — preferred before official servers.
6. **Official/live servers** — `go/tests/*_live_test.go`, `-tags goolm,live`, env-gated
   (`IRC_LIVE_SERVER`, …). Never in CI, never in the repo. TS/Mumble protocol
   changes always retest on a public server (§1.16).
7. **CI = the gate of record** — dispatch `verify.yml`, watch the run at job AND step
   level, record run id + result in WORKLOG STATE. Includes the comment-ban check
   (§2) and the headless smoke.

`scripts/gate.sh` exists — keep it true: `quick` (changed packages + importers) after
every commit; `full` (every tier except live/owner rungs) at front ends, dep bumps,
pre-tag.

## 10. Files, formats & context hygiene

- **AGENTS.md** — this file; law + reference only; no history or session state; fix or
  cut anything the code disproves, in the same commit; no line ceiling (owner,
  2026-11-06) — zero padding, every line load-bearing, shorter always wins.
- **WORKLOG.md** — the ONLY state file: **STATE block** (≤8 lines: front | next |
  owner-waiting | last-gate), rewritten every session; then open items (topmost first,
  severity order: `| ID | where | what | evidence | next step |`; OPEN / UNVERIFIED (a roadblock tracked with the tool being pursued is recorded as UNVERIFIED, never NEEDS_OWNER — no one exists to ask);
  then the entries newest-first (did / evidence / next). Keep <300 lines — prune old
  entries, git retains them. The resume-from-zero memory.
  **Boot reads only the STATE + open-item table + the CURRENT front's newest entry** —
  never the whole file; the entry history is git's archive, not the agent's context.
- **README.md** — product-facing only. **No other progress/research/parity/bug
  docs** — notes live in WORKLOG entries and are pruned with them.
- Never commit build output, `dist/`, `artifacts/`.
  Markdown stays short and true — delete doc lies, never pad them.
- **Context discipline:** noisy commands → redirect to a file, `tail -40`; read by
  range; delegate recon/log-triage to subagents when available; rewrite STATE before
  every yield; assume context can vanish between any two commands (push early); end
  every turn in ≤5 lines: done / evidence / next.

## 11. Roadblocks & pre-push invariants

**Nothing is owner-blocked — never ask, never escalate, never say "owner needs this".** No decision may be recorded as blocked on a person who does not exist. If the agent cannot verify something or cannot reach it with what is available, that is tracked honestly in WORKLOG open items (evidence + the tool path being pursued + next step, OPEN / UNVERIFIED status) and worked on across sessions until resolved or until another route exists; meanwhile keep working other fronts. Owner input enters open items on top as an instruction; nothing else defers work.

**Verify through a real route — never pass off "failed"/"later" as an excuse.** Every change is verified by actually driving it: locally (real interface + output seen this session), in cloud (CI runs observed green end-to-end), or via whatever own tool would make it possible — install dev stacks via nix, build minimal drivers, reuse project scripts — before declaring any journey failed, parked, or deferred. A roadblock means record what was tried verbatim (command output + error) and the next path pursued; "not available here" is only valid after exhausting local routes; nothing may be presented as done without that evidence. No VM/emulator is needed for work that can be verified with existing tools on this machine — prefer the actual device/desktop over emulation unless a missing route forces one.

**Never assume or name a tool that might not exist — figure out the best one yourself.** For every problem, evaluate what actually exists in this environment from command output seen this session (never from memory or a stale listing), look for an existing project pattern that fits, or build the minimal driver that would do the job — before declaring anything blocked or waiting. Never paste secrets into any file kept in repo. The specific capability situation is never the answer; only the best-fit option is, and it must be verified through the interface being driven (or by direct inspection of its output) rather than named from habit. What cannot be made verifiable today stays tracked as OPEN / UNVERIFIED across sessions with evidence + tool path + next step in WORKLOG open items, not hidden as done.

**Never mark broken as done and never defer into placeholders.** Any journey not verified by real output stays labeled OPEN / UNVERIFIED — never hidden behind "done", "later", "parked" or a stub claim. Broken work is fixed or worked around (own tool, own route, new driver) — if nothing works today it keeps riding the open items with evidence + next path across sessions; silence is not completion. The placeholder ban stands (§1.9): nothing faked, including states that cannot be made to work against a real backend — they are HIDDEN, never shown.

**Before every push, verify:** every ladder tier your change touches is green; the
comment ban holds (`strip_comments.py --check` clean); no TODO/FIXME/placeholder
markers and no dead UI; WORKLOG STATE current; AGENTS.md lean and true (no ceiling, no padding); repo stats
still Go.
