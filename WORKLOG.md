# WORKLOG.md — the state file

Boot reads only the STATE block + the open-item table + the current front's newest
entry (not the whole file — git holds the archive). Then entries newest-first,
terse (did / evidence / next). History lives in git if ever needed.

## STATE

- front: W-1 stage 2 — Add Account affordance landed (unit gate fully green incl. cores+engine); next is the driven GUI journey (Xvfb leg needs a real desktop stack, not available locally)
- next: Xvfb/Puppeteer return with the desktop GUI shipped (§6.7); owner installs the APK (N-1); full `make test` reruns under CI for native build confidence
- owner-waiting: N-1 — install the uniclient-android APK artifact (build 42622715804) on a device and report
- last-gate: full suite green this session — bootstrap 0.889s + cores 62.2s + engine 7.115s + gui 0.039s + utils 0.928s, all ok (CGO_ENABLED=1 -tags goolm -p 1); comment ban clean; pure UI builds/vets clean; native window build NOT done locally (no pkg-config/X11 stack in sandbox) — do not claim GUI works
## Open items

| ID | where | what | evidence | next step |
|---|---|---|---|---|
| W-1 | ui/app appport.AddAccount | the add-account affordance: Add Account button + backend picker + engine wiring (W-1 stage 2) | session 408 landed W-1 stage 1 (zero-account scene paints); stage 2 is the front | build the Add Account button + picker + appport.AddAccount wire, backend-first (gates: unit + driven journey) |
| N-1 | android APK | GUI-default on android unverifiable in-sandbox (no emulator/device); expected: the empty Material surface, not a black zombie | js sibling live-verified (session 406); APK on build 42622715804 | owner installs the APK and reports |
| H-2 | verify/release yml | CLOSED 2026-11-09 (owner order): android + web legs returned as build.yml; the Xvfb GUI + Puppeteer web-drive legs stay parked | AGENTS.md §8; build 42597570851 | Xvfb/Puppeteer return when the GUI ships (§6.7) |
| H-3 | engine/cores API | 301+1 identifiers exported purely for the tests move (TsParseInit1, TsTrackRecvPID; MicStop folded to micStop, session 368) | commit 27faa5a4 | fold into real APIs or de-export when tests are reworked during the GUI rebuild |
| D-1 | ui/history corner button | hover/over + ripple landed (session 418 atomics 1+3) | session 418 gates | replyReturn branch + loadedAtBottom==false state return ride the reply/pagination fronts |
| D-2 | ui/history unread-things buttons | read-marking absent for mentions/reactions after a jump (reference hides it server-driven); mentionsClick media-read branch deferred (no media model) | history_view_corner_buttons.cpp 147-190, 288-345 | returns with engine unread-things events + the media pass |
| D-4 | window keys | Enter/Return submit, Up/Down scroll 20dp, PageUp/Down 200dp landed (session 413 atomic 2); CanSend on open | history_widget.cpp 9276-9349 + qabstractslider defaults | IME EditEvents + SelectionCmd/SnippetCmd = the mobile/IME front; window-front key routing |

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