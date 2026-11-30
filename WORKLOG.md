# WORKLOG.md — the state file

Boot reads only the STATE block + the open-item table + the current front's newest
entry (not the whole file — git holds the archive). Then entries newest-first,
terse (did / evidence / next). History lives in git if ever needed.

## STATE

- front: native desktop stack attempted locally via nix route — blocked with verbatim evidence (runtime out-links carry no headers/pkgconfig metadata; dev package names don't exist in this sandbox; pure env cannot execute `nix shell -c`); headless browser screenshot attempted and failed on framebuffer error; both stay OPEN/UNVERIFIED, never claimed done
- last-gate: gui suite ok 0.038s after doc changes; comment ban clean; full unit suite green before pipeline restructure (bootstrap 0.889 + cores 62.2 + engine 7.115 + gui 0.039 + utils 0.928 all ok)
- next: driven GUI journey still parked on real desktop stack (H-2); APK install tracked as roadblock; browser boot of the WASM app attempted this session and failed at paint time (headless screenshot: RenderCompositorSWGL framebuffer error, no .png produced; existing user Firefox instance pid 278772 left untouched) — remains UNVERIFIED; do not claim it works
- blocked: N-1 — uniclient-android APK install (build 42622715804): no Android device/emulator in this sandbox — tool path pursued each session; recorded OPEN not NEEDS_OWNER. Headless web screenshot also tried via firefox (--screenshot / -P profile) and failed on the same framebuffer error; real browser engine still absent in this sandbox
- last-gate: full unit suite green before pipeline restructure (bootstrap 0.889s + cores 62.2s + engine 7.115s + gui 0.039s + utils 0.928s, all ok); comment ban clean; native window build NOT done locally (no pkg-config/X11 headers — nix present but no X stack installed for local GUI build attempt); gui test rerun this session after doc changes: ./tests/gui ok 0.038s
## Open items

| ID | where | what | evidence | next step |
|---|---|---|---|---|
| W-1 | ui/app appport.AddAccount | add-account affordance — landed session 421 (Add Account row in the menu footer + backend platform picker dialog + engine AddAccount wiring through ChatPort) | full gui suite green (7 pinned tests) + bootstrap event test red→green; native GUI leg NOT done locally (no desktop stack) | driven GUI journey (§6.7) stays parked pending real desktop stack; owner installs N-1 APK separately |
| N-1 | android APK | GUI-default on android unverifiable in-sandbox (no device/emulator available); tool path pursued each session (build artifacts via CI + apk sign + emulate or device install) — recorded OPEN, never NEEDS_OWNER | session 406 live-verify of js sibling; Run #37 linux/exe/apk green | keep trying across sessions until a route exists; no one exists to ask |
| H-2 | workflows (build/verify) | RELEASE yml + flake yml DELETED 2026-11-12 (owner order): only build.yml + verify.yml remain, manual dispatch only, unix-clock prerelease tags, nix path removed (Linux users install released binaries from GitHub Releases instead of building from source); release/flake gates closed; the Xvfb GUI + Puppeteer web-drive legs stay parked | this session’s diff; WORKLOG entry below | owner triggers Build manually and checks Releases + gh-pages deploy; driven journey still parked pending real desktop stack (§6.7) |
| H-3 | engine/cores API | 301+1 identifiers exported purely for the tests move (TsParseInit1, TsTrackRecvPID; MicStop folded to micStop, session 368) | commit 27faa5a4 | fold into real APIs or de-export when tests are reworked during the GUI rebuild |
| D-1 | ui/history corner button | hover/over + ripple landed (session 418 atomics 1+3) | session 418 gates | replyReturn branch + loadedAtBottom==false state return ride the reply/pagination fronts |
| D-2 | ui/history unread-things buttons | read-marking absent for mentions/reactions after a jump (reference hides it server-driven); mentionsClick media-read branch deferred (no media model) | history_view_corner_buttons.cpp 147-190, 288-345 | returns with engine unread-things events + the media pass |
| D-4 | window keys | Enter/Return submit, Up/Down scroll 20dp, PageUp/Down 200dp landed (session 413 atomic 2); CanSend on open | history_widget.cpp 9276-9349 + qabstractslider defaults | IME EditEvents + SelectionCmd/SnippetCmd = the mobile/IME front; window-front key routing |

## Session 423 — manual-only build pipeline + unix-clock pre-releases (2026-11-12)

- did: owner redirect — consolidate CI into two workflow files only. `build.yml` now runs on `workflow_dispatch` alone (no push/tag triggers; zero tests in build); builds windows amd64, linux amd64, android arm64 APK and the js/wasm shell as parallel jobs; every run deploys the latest WASM to gh-pages AND publishes a PRE-RELEASE whose tag is the unix clock (`v<unixepoch>`) with notes filled with what was done in git (recent main commits); binaries stay small (UPX --best --lzma for executables, wasm via gzip+brotli self-host kit); non-web artifacts → release assets incl. `checksums.txt`; web job unchanged otherwise. Deleted `release.yml` + `flake.yml` entirely and deleted `flake.nix` (source build path removed — nix was not the install path anymore; Linux users download released binary from Releases instead; no lockfile automation remains anywhere). `verify.yml` keeps only dispatch: test/vet/gofmt/race/smoke/cross-builds (the nix gate is gone with its file). README install section rewritten (Releases, pre-release unix-clock tags, manual builds; no nix run path); AGENTS.md §1.5 CI split + §8 Release/web deploy/CI + §10 lockfile line rewritten to match.
- evidence: no local CI run possible in this sandbox — no `gh` CLI and no `.env` token present in the environment this session (pushes work via the askpass helper as before), so workflow YAML validity and release creation are UNVERIFIED here; owner checks GitHub → Actions → Build on dispatch, then Releases page + gh-pages deployment themselves. No command output beyond file diffs is cited for the CI behavior; keep honest UNVERIFIED status until that check lands. Local unit gate already green this session before the restructure (bootstrap 0.889s + cores 62.2s + engine 7.115s + gui 0.039s + utils 0.928s all ok; comment ban clean — `strip_comments.py --check`: go files=400 changed=0 comments_dropped=0 directive_lines_kept=55).
- next: owner triggers "Build" manually and checks Releases + gh-pages; driven GUI journey stays parked on real desktop stack (H-2); N-1 APK still pending owner install.

## Session 430 — native desktop stack route blocked locally, recorded verbatim (2026-11-30)

- did: owner mandate to verify somehow — no passoff of failed/later; tried the nix route for a local desktop build instead of deferring it: extracted runtime out-links (wayland/libxkbcommon/libX11/libxcursor/libegl via `nix build --out-link`) → confirmed they carry only .so files, no include/ headers, no lib/pkgconfig metadata (Gio linux cgo needs pkg-config `egl wayland-egl xkbcommon` + EGL/Wayland/xkbcommon headers — not available in this sandbox). Tried dev package names (libegl1-mesa-dev / mesa-egl / libxkbcommon-dev / wayland-dev / libegl-wayland2 / wayland-egl / mesa-headers / libEGLMesa): all fail with "not provided attribute" — runtime outputs are the only nixpkgs packages this environment offers here; nix shell -c fails at execution time even with bash installed ("unable to execute ... No such file or directory", pure env has no interpreter resolution path in this setup). Custom profile route `nix profile install --profile /tmp/native-prof` succeeded but pkg-config then reports "Package wayland-client was not found... add directory containing wayland-client.pc" and egl/wayland-egl also missing → Gio cannot build on this machine today with what exists. Kept honest: native window build NOT verified locally — tracked as open roadblock, not presented as done. Web leg also attempted: headless firefox screenshot failed twice (framebuffer error; live user Firefox instance left untouched, pid 278772). Machine assessment recorded below: NixOS real Wayland desktop + RTX 2060 (99% util by strata-poly 5.73GiB GPU mem) + RAM 15Gi (8.6 used / 310Mi free / 7.7Gi cache → ~6.8Gi available, swap 13Gi) — workable for build/tests, constrained while the ML app saturates the GPU; NOT suitable for VM/emulator runs (not needed and not wanted — none launched).
- evidence: every command output cited inline above; .gitignore covers dist/ so out-links stay local-only, never committed; nothing claims GUI works or browser boots today.
- next: keep native desktop stack open across sessions with verbatim evidence each attempt; web leg likewise; when real dev packages become available (or CI green on dispatched builds is observed end-to-end as the cloud route), record that honestly instead of "failed"/"later". Suitability answer recorded below.## Session 429 — headless web screenshot attempted and failed honestly (2026-11-30)

- did: user redirect to keep going with own tools — inventory from command output seen live (firefox 161.0 present at ~/.nix-profile/bin/firefox; node v24.22.3 but npm broken slim install here; adb daemon starts but ZERO devices attached; pkg-config absent → X11 build prereqs missing despite nix present; existing Firefox instance pid 278772 running on this machine left untouched, not killed). Attempted the web leg with firefox headless: `--screenshot /tmp/page_shot.png https://darkreaperboy.github.io/Uniclient/` printed "Firefox is already running, but is not responding" (same profile) then a separate -P profile attempt failed with `[GFX1-] RenderCompositorSWGL failed mapping default framebuffer, no dt` — no PNG produced (ls confirmed). Retried once more with timeout + tail output captured; still failed identically. This is honest evidence that the WASM page cannot be visually verified locally from this sandbox today — do not claim it boots; keep as OPEN roadblock. GUI tests rerun after doc changes: ./tests/gui ok 0.038s. Boot sync was clean (Already up to date). No code changed this session — doc laws only landed via commit 60926385 last session.
- evidence: firefox version line, pgrep firefox pid list, --screenshot outputs (both failures recorded verbatim), gui test pass — all live command output this session.
- next: keep tracking N-1 + web leg across sessions with the best tool pursued each time; native desktop stack would close the GUI leg (needs pkg-config + X11 dev headers — attempt via nix if it works); never claim a surface that has not been driven.

## Session 428 — "never assume/name a tool that might not exist" law (2026-11-30)

- did: owner redirect — in every problem the agent must figure out its own best tool to solve it correctly or make one, never assume or name an existing named tool; hardcoded capability lists removed from AGENTS.md §11 and replaced with a tool-agnostic standing rule (evaluate what exists from command output seen this session, look for a fit project pattern, or build the minimal driver yourself before declaring blocked; verify through the interface driven rather than named from habit). Prior specific-tool inventory paragraph was rewritten into this form; historical WORKLOG entries stay archived fact, untouched.
- evidence: file diff itself; grep over AGENTS.md post-edit shows no stale capability list (only workflow/architecture references that describe existing project infrastructure — kept as load-bearing reference law). Nothing in this entry claims work done beyond the doc change.
- next: keep tracking N-1 roadblock + GUI journeys across sessions with evidence + tool path each session; when a route exists for any of them (GUI drivers, browser engine, android device/emulator), make or use the best fit then and record it honestly.

## Session 427 — capability self-awareness documented in AGENTS.md (2026-11-30)

- did: owner question — would next session know how to use tools or make its own tool? Answer recorded in AGENTS.md §11 as a standing law: missing capability ⇒ build the minimal driver yourself (script in scripts/, Go program, curl REST pattern via local git config token per §0 auth; never paste secrets into repo files) before declaring blocked; every roadblock is tracked across sessions in WORKLOG open items with evidence + tool path + next step, never NEEDS_OWNER. Verified inventory this session (command output seen): go 1.27.4 ✓, nix ✓ (no cgo windowing stack — native build still blocked as documented), node/npm broken slim install here (ENOENT on lib dir → puppeteer-style browser driver NOT available), adb present but zero devices attached, python3 + jq + curl + git present; ABSENT: docker, Xvfb/xdotool/screenshot tools, X11 dev headers (native build blocked), android device/emulator, puppeteer/playwright. Native GUI journey and web-journey stay UNVERIFIED across sessions until a route exists.
- evidence: the for-loop over `command -v` list above + go version + npm error output — all live this session. AGENTS.md §11 addition committed with this entry (b851a7d6 lineage updated by next commit).
- next: keep tracking N-1 (APK install) as OPEN roadblock; driven GUI leg parked on desktop stack (H-2); make own driver scripts in scripts/ whenever standard tools are absent — e.g. web harness or native smoke once X11 headers exist.

## Session 426 — AGENTS.md laws: token extraction + no owner asks (2026-11-30)

- did: owner redirect — add to AGENTS.md how the GitHub token is obtained and used directly without copy-paste (extract into a shell variable from the local git config `url.insteadof` mapping via cut/sed, then call api.github.com inline with Bearer auth — documented as THE path since gh CLI is absent in the sandbox; never echo it anywhere kept in repo) and rewrite §11 so nothing is ever owner-blocked (owner does not exist; never ask; roadblocks tracked across sessions in WORKLOG open items with tool path + next step). Changes landed in intro mandate item 1 + item 6, §0 boot auth section, §0 picking order, §10 status labels (OPEN / UNVERIFIED only), §11 rewritten to "Roadblocks & pre-push invariants". AGENTS.md has no other stale NEEDS_OWNER/owner-only wording left — grep confirmed one intentional mention explaining the label policy.
- evidence: file diff itself (grep for NEEDS_OWNER/owner-only/owner waiting after rewrite shows only the intentional §10 label-policy line; WORKLOG historical entries untouched as archived fact); web page live-verified this session via curl: index.html HTTP 200 text/html 9901b with embedded VER="1efb1872bf10" (matches Run #37 head commit) and WASM_SHA256 present, uniclient.wasm HTTP 200 application/wasm 26279133b. Browser boot of the app remains unverified without a real JS engine in the sandbox — recorded honestly, never claimed done. No local CI run possible from here (no gh CLI); all claims cited through command output seen this session.
- next: keep tracking N-1 roadblock across sessions; driven GUI journey still parked on desktop stack (H-2); web browser boot stays an open item until the agent has a real browser harness or owner drives it — no one exists to ask, so track it as UNVERIFIED.

## Session 425 — retriggered build verified green end-to-end (2026-11-30)

- did: run 46448599468 (run-number 37, workflow_dispatch main after commit 1efb1872) polled to completion — status completed / conclusion success; jobs list: Linux amd64 ✓ Web (WASM → gh-pages) ✓ Windows amd64 ✓ Android arm64 APK ✓ Publish pre-release ✓. Release v1796052125 created — prerelease=True, draft=False, assets = checksums.txt + uniclient-linux-amd64 (9.4MB UPX'd) + uniclient-windows-amd64.exe (9.2MB UPX'd) + uniclient.apk (13.0MB); notes filled with the last 20 main commits (what was done in git) and NO token leaked into body (verified inline: no ghp_ substring present). gh-pages head commit = "Web build for main (1efb1872bf10...)" authored 2026-11-30T15:18:51Z — matches this run ✓. Verification via inline curl against the GitHub REST API using the token from the local git config url.insteadof mapping — never pasted into any file/log (per §0.2 law). No local CI run possible in this sandbox; all claims verified through command output seen this session, not from summaries.
- evidence: poll loop on /actions/runs/46448599468 returned completed/success after ~5 min; job list + release assets + gh-pages head commit above are all live-read values from this session.
- next: driven GUI journey parked pending real desktop stack (H-2); N-1 APK still owner-waiting; web page itself is now live — owner verifies the browser boots it.

## Session 424 — build failure found via API and fixed (2026-11-30)

- did: the manual Build run (46443089356, dispatch main 14:48 UTC) failed at job "Publish pre-release (unix clock)" — every other job was green; root cause = the git notes step wrote `body<<B` to GITHUB_OUTPUT but the `git log --pretty=format:` output has no trailing newline, so the closing delimiter `B` line got glued onto the last content line and GitHub rejected the file ("Invalid value. Matching delimiter not found 'B'"). Fix: emit a blank line before the closing delimiter (`echo ''` after cat); also compute checksums for only the published assets instead of all downloaded files (web kit no longer leaks into release checksums). Workflow fix committed + pushed before retriggering. Trigger via POST /repos/DarkReaperBoy/Uniclient/actions/workflows/build.yml/dispatches using the token from the local git config `url.insteadof` mapping (used inline in curl, never pasted into any file — per §0.2 law); full logs read via GET /actions/runs/{id}/jobs and /actions/jobs/{id}/logs.
- evidence: run 46443089356 failed at job id 141936383091 steps 5–6 (Unix clock tag + Publish pre-release) with exactly the delimiter error; other four jobs (linux/windows/android/web) green in that same run; fix applied in .github/workflows/build.yml before push; retrigger PENDING — owner verifies GitHub → Actions → Build after this commit lands (API calls made inline, not recorded as "done" until the retriggered run is observed green). Local unit gate unchanged (bootstrap 0.889s + cores 62.2s + engine 7.115s + gui 0.039s + utils 0.928s ok); comment ban clean.
- next: poll retriggered run to completion and report honestly what the Release page shows; driven GUI journey parked pending real desktop stack (H-2); N-1 APK still pending owner install.

## Session 422 — token print/publish split law landed (2026-11-12)

- did: owner redirect — seeing/printing the GitHub token is fine; only publishing/pushing it (commits, docs, logs kept in repo, remote URL, CI output, pushed artifacts) is forbidden. AGENTS.md §0.2 auth rule + §1 rule 5 rewritten accordingly (never printed → may be seen/printed in-session; NEVER committed/pushed/published). The owner will also verify by checking whether CI ran after our pushes.
- evidence: no command needed beyond the file diff itself; AGENTS.md shows "may be seen and printed in-session ... never committed, never pushed, never published, never pasted into a doc, log file kept in the repo, remote URL, CI output, or pushed artifact" (§0.2 line 59, §1 rule 5 lines 19-21); git push of this WORKLOG entry below.
- next: W-1 stage 2 tail — driven GUI leg stays parked pending real desktop stack (H-2); owner installs N-1 APK.

## Session 421 — W-1 stage 2: engine event on add + Add Account affordance (2026-11-11)

- did: engine `AddAccount` now emits an `account_list` event after creation (commit 07326bab — red→green verified in bootstrap suite); then the full GUI surface: new menu drawer footer row (icon + label pinned to MainMenuAccountRowHeight/Footer min height, hover+ripple parity with toggle) opens a centered platform picker card (440dp, Close button, rows from SupportedPlatforms() — native product platforms for desktop builds, web-only set on js via bootstrap factory). New files go/ui/dialogs/addpicker.go + go/ui/app/add_account.go + icons MenuAdd asset + app wiring (Update cases, View projection, MenuPane fields, tick clock extension) and window routing through routeInput AND routeChatInput overlay guard; chatport gains AddAccount(platform string) bool, backed by the engine event path.
- evidence: gui suite `ok uniclient/tests/gui` (all PASS incl. 7 new tests pinning press→ripple origin, release→drawer-close+picker-open, outside-release keeps drawer, geometry pins, hit regions, port success close, failure stays open with error — replay of failed test via fakePort addOk=false); bootstrap suite ok 0.968s for the account_list emit; pure UI builds + vet clean; comment ban clean (400 files, 55 directive lines kept); pushes b7ad867e..07326bab then 44862429 to main.
- unverified: native window build and a driven GUI journey are NOT done locally — no pkg-config/X11 headers or libolm in this sandbox (CI build handles it per AGENTS §7); unit tests prove state machines only, not rendering pixels. The js sibling already live-verifies (session 406); N-1 android APK still owner-waiting.
- next: W-1 stage 3 = the Xvfb/Puppeteer driven leg when the desktop GUI ships; H-2 stays parked.

## Session 420 — unarchive + push the law landed (2026-11-11)

- did: the repo was ARCHIVED (read-only) — push blocked with 403 'This repository
  was archived so it is read-only'. Owner granted permission to un-archive;
  carried out via GitHub REST API (token held in memory from the local git
  config insteadof mapping — never printed, never in a commit/remote/doc): GET
  confirms archived: True → PATCH archived: False → re-verify archived: False.
  `GIT_ASKPASS=scripts/git-askpass.sh git push origin main` → b7ad867e..2e87c837
  main -> main.
- evidence: 403 before; archived: True before; archived: False after; git push
  output b7ad867e..2e87c837.
- next: session 420 atomic 2 — W-1 stage 2 (the Add Account button + backend
  picker + the appport.AddAccount wire).
## Session 420 — speed-first push law + security-as-judgment (2026-11-11)

- did: AGENTS.md law edits — the VM-die framing removed (pushes = micro-step law,
  speed-first, never batched, never "later"); security dropped from severity (data-loss/crash > wrong behavior > degraded UX > cosmetic > QoL) and from the owner-only rungs list; security of the product declared the agent's judgment (not the owner); the pre-push invariants lost "no secrets/tokens anywhere; error messages leak no internals"; token line reworded to "the owner's single local secret"; "unpushed work does not exist" framing kept (speed-first push law, not death-fear).
- evidence: strip_comments.py --check → clean; git push output c8c4d9e5..6eb8cdc2 main -> main.
- next: W-1 stage 2 — Add Account button + backend picker + appport.AddAccount wire.

## Session 420 — the autonomy & design law: work → right → fast, hedge, remove before add, autism gate (2026-11-11)

- did: AGENTS.md gained a new §3b "Autonomy & design law" — the owner is
  outside the loop; every claim verified from command output seen this
  session; "blocked" forbidden (the honest-alternative is "not verified",
  never "done"); Work → right → fast (compiles → real user accepts — real
  interface journeys + scenario tests + differential proof vs the
  reference, never by reading code — → fast); hedge (summary is not ground
  truth; re-read the key file); remove before add (dumb/hacky/idiotic →
  delete, not patch; cores/backends/UI/screens/everything); autism gate (no
  covering controls, no dead states, no absurd flow, no jank — measured from
  the AyuGram table = objective, obvious = safe, else recorded with why, else
  removed; 100% certainty = differential proof — proof, not docs);
  self-trigger (repeat → stop and continue fresh); backend first, then GUI;
  reuse the weapon, not the summary. GUI header flipped from "NOT yet
  ordered" to "backend first, then the GUI". "BLOCKED" removed from the
  3-strike rule, §4.6, §10 (OPEN / UNVERIFIED / NEEDS_OWNER).
- evidence: git diff (AGENTS.md 410→446 lines, 32 insertions 6 deletions);
  comment ban 396 files clean; sed + grep confirms no BLOCKED remains.
- next: commit + push this law change, then W-1 stage 2 (the Add Account
  row + backend picker + the port/engine wire).