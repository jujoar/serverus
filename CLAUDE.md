@AGENTS.md

## Local Environment & Constraints
- OS / Shell: Windows PowerShell 5.1 (use `;` instead of `&&` to chain commands).
- Stack: Go 1.23+, standard library + `modernc.org/sqlite` via `database/sql` (pure Go). Keep files concise (~200 lines max).
- Remote sync layer: NordVPN Meshnet (Red Mesh), not Tailscale.
- Verification: Always run `go test -v -count=1 ./...` and confirm tests actually execute (no `[no test files]`).
