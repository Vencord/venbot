# VenbotGo rules

## Project layout

- Keep application packages at the project root. Put embedded images, emoji and templates in `assets/`.
- Group commands by help category in `commands/<category>/`, such as `commands/ai/` and `commands/owner/`. Keep each command, its registration and its helpers in one file. Only directly related commands may share a file.
- Put reusable helpers in `utils/`, grouped by purpose in files such as `text.go` and `markdown.go`. Judge a helper by what it does, even if it has only one caller. For example, title casing belongs in `utils/text.go`, while language lookup and flag handling belong with Translate.

## Formatting

- In Go files, put package-level constants and variables first, then types (including structs and interfaces), then functions and methods.
- Use blank lines generously between logical steps. Keep a variable declaration, its immediate use and error check together. Leave a blank line before the next step.
- Group short related guards. Separate longer checks that declare variables or do substantial work.
- Never put control flow bodies on one line. Use multiline calls and literals for nontrivial arguments.
- Run `gofmt`, then review the diff for dense sections.

## Development

- Use Go 1.27. Share command logic across prefix, slash and menu handlers. User installs must work without guild state or message history.
- Keep `~/Coding/venbot` read-only. Keep Arikawa changes in the local fork and update `arikawa.patch`.
- Ask before adding unapproved dependencies or tools. Only write unit tests when requested.
- Verify offline. Never start the bot, register commands, use live credentials or deploy during checks.

## Verification

- Run `gopls check -severity=hint` with every changed or new Go file. Review hints even on success.
- Run `go build ./...`, `go vet ./...` and `go test ./...` in each changed module. Add `-race` for concurrency changes with relevant tests.

## Git

- Leave small changes uncommitted. For large changes, make focused commits. Never push.
- Use concise subjects without Conventional Commit prefixes and add an `Assisted-by: <exact model name>` trailer.
- Commit with `--no-gpg-sign`, then rebase to sign all new commits together after verification.
