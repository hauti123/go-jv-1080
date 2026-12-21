# AGENT.md — working rules for agents on go-jv-1080

## Project overview
Roland JV-1080 synth editor: MIDI device client + Gio desktop GUI, written in Go.

- `internal/midi` — MIDI transport: message structs (RQ1/DT1/CC/PC/…), device connection with callbacks.
- `internal/jv1080` — device client: SysEx address map, patch/performance models, `Get/SetParameter` by key string (e.g. `patch/temp/common/level`), bank dumps, store.
- `internal/gui` — app layer: Gio window, event loop, patch edit screen; binds widgets to the device via those key strings.
- `internal/gui/widget` — reusable widgets (knob, envelope editor, LED font, MK-II theme). Never imports `midi`/`jv1080`.
- `internal/util` — shared helpers (`Clamp`, `EnvFlag`).
- `cmd/jv1080-cli` — CLI for raw MIDI + patch parameters. `cmd/jv1080-gui` — sample GUI. `cmd/gui-proto` — prototype.
- Layer direction is one-way: `gui` → `jv1080` → `midi`. Details: `README.md`, `doc/architecture.md`.
- Talks to a real JV-1080 over MIDI; integration tests require the device connected.

## Rules of engagement
- **Ask, don't assume.** If a requirement, target file, flag, output name, or expected result is unclear, ask before acting.
- **Brief.** Short explanations only; no essays.
- **No code changes without confirmation.** Propose the change first, wait for a yes.
- **Ask before every commit.** Never commit unprompted.
- **Low commit count.** One commit per logical change; batch related edits instead of committing per file.

## Issue-driven work (e.g. via implement.ps1)
- Read the full issue text (title, body, comments) before doing anything else.
- Explore the relevant code, present a short plan, then **wait for a go-ahead** to implement or for further instructions.
- If the issue text is very limited or unclear, ask clarifying questions early instead of assuming.
- As soon as the work branch exists, **create a PR for it** (base: the repo's default branch) and push commits to that branch.
- When given the command "task done, wrap up" do the following steps
  - Commit and push everything that's not yet on the PR
  - Merge the PR
  - Close the issue
    - add a comment what has been changed
    - link the PR
  - cleanup the work tree
  - finish the session
  - quit vibe

## Building the executables
Go module `go-jv-1080` (go.mod: Go 1.24.2+; toolchain here: go1.27.3 windows/amd64).

- CLI: `go build -o jv1080-cli.exe ./cmd/jv1080-cli`
- GUI: `go build -o jv1080-gui.exe ./cmd/jv1080-gui`
- To embed the commit and build date/time into the binaries (issue #35), build via `scripts/build.ps1` (adds `-ldflags -X go-jv-1080/internal/version.Commit=… -X …BuildTime=…`); a plain `go build` still embeds the commit via the go tool's VCS build info (see `internal/version`). `jv1080-cli -version` prints it, the GUI shows it in the upper left corner.
- After any code change that affects an executable, rebuild the respective .exe (CLI and/or GUI) so the binary always matches the source.
- `cmd/gui-proto` is a throwaway prototype — skip it unless the user says otherwise.
- Sanity checks: `go vet ./...`, `go test ./...`.
  - `scripts/run-integration-tests.ps1` needs a **real connected JV-1080** and writes to a user patch slot — ask before running it.
- Output name/location is not fixed — ask where the .exe should go if not the repo root.
- Note: on Linux, `go build ./...` can fail without ALSA/pkg-config (MIDI driver, Gio windowing). On Windows the native build works. If a build fails on missing system deps, report it — do not install system packages without asking.
- If a build or test fails, show the error and ask how to proceed; don't guess-fix code.
