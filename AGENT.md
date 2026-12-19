# AGENT.md — working rules for agents on go-jv-1080

## Rules of engagement
- **Ask, don't assume.** If a requirement, target file, flag, output name, or expected result is unclear, ask before acting.
- **Brief.** Short explanations only; no essays.
- **No code changes without confirmation.** Propose the change first, wait for a yes.
- **Ask before every commit.** Never commit unprompted.
- **Low commit count.** One commit per logical change; batch related edits instead of committing per file.

## Building the executables
Go module `go-jv-1080` (go.mod: Go 1.24.2+; toolchain here: go1.27.3 windows/amd64).

- CLI: `go build -o jv1080-cli.exe ./cmd/jv1080-cli`
- GUI: `go build -o jv1080-gui.exe ./cmd/jv1080-gui`
- `cmd/gui-proto` is a throwaway prototype — skip it unless the user says otherwise.
- Sanity checks: `go vet ./...`, `go test ./...`.
  - `scripts/run-integration-tests.ps1` needs a **real connected JV-1080** and writes to a user patch slot — ask before running it.
- Output name/location is not fixed — ask where the .exe should go if not the repo root.
- Note: on Linux, `go build ./...` can fail without ALSA/pkg-config (MIDI driver, Gio windowing). On Windows the native build works. If a build fails on missing system deps, report it — do not install system packages without asking.
- If a build or test fails, show the error and ask how to proceed; don't guess-fix code.
