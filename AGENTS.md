# Working on VenbotGo

Read `PLAN.md` before implementing the bot. VenbotGo is an independent Discord utility app with user-installed commands and prefix commands. The TypeScript project in `~/Coding/venbot` is a read-only reference. Keep its configuration, services, Discord application and repository untouched.

## Go 1.27

- Target Go 1.27 in `go.mod` and use the installed Go 1.27 toolchain. Write modern, idiomatic Go. Use the standard library first and check for reusable project code before adding helpers.
- Optimize for clarity and efficiency. Keep control flow explicit, handle errors at the right boundary and return early when it simplifies the main path. Use conventional names, multiline blocks and readable composite literals. Never compress control flow into a single line.
- Use current standard library APIs where they simplify the code. Examples include `slices`, `maps`, `strings.Cut`, `errors.AsType`, range over integers and `sync.WaitGroup.Go`. Avoid older compatibility patterns. Apply modernization hints with judgment.
- Prefer plain functions, small structs, useful zero values and explicit dependencies. Define a narrow interface at its point of use when it buys something concrete. Avoid speculative abstractions, blanket generics, reflection-heavy routing and mutable global registries.
- Pass `context.Context` first through cancellable operations. Propagate deadlines to HTTP requests and external work. Reuse clients, close response bodies promptly, bound concurrency and give each goroutine a clear owner and exit condition.
- Keep shared state small, synchronized and bounded. Avoid redundant network calls, unbounded reads, per-frame allocations and needless copies of image buffers. Measure hot paths before introducing pools or complex caches.
- Wrap errors with useful operation context and `%w` when the caller needs the cause. Avoid logging the same failure at every layer. Keep user-facing errors actionable and free of private data.
- Prefer simple ASCII prose. Keep comments sparse and explain non-obvious constraints. Document shared exported APIs when useful. Preserve required license notices and attribution.

## Package design

- Use one Go module for VenbotGo. Keep executable wiring small. Put implementation packages under `internal/`, grouped by responsibility. Split packages when there is a real boundary. Avoid a catch-all utilities package or one package per trivial command.
- Keep Discord event handling, registration and response mechanics separate from command logic, provider clients and media processing. Share command definitions and business logic across slash, context menu and prefix entry points.
- Use typed Arikawa IDs and payloads directly where useful. Keep differences between invocation methods explicit. User-installed interactions must work without guild state or access to ordinary channel messages.
- Keep Arikawa changes local to this project or a local fork. Use a local module replacement for a fork, preserve the upstream import path and document how to resolve it. Never modify the Go module cache, publish changes or open upstream PRs.
- Check with the user before adding unapproved dependencies, external programs or downloaded scripts. Keep the bot build independent of the TypeScript checkout. Never put tokens, provider keys or production data in source, logs or examples.

## Verification

Format every changed Go file with `gofmt`. Use `gopls` to organize imports when needed. Review the diff for clarity, unnecessary changes and accidental generated files.

Run **gopls diagnostics including hints** on every changed Go file, including new files. Pass file paths to `gopls check`. Its default severity omits hints. For a full check from the module root, use the following commands with the installed Linux tools.

```sh
find . -type d \( -name .git -o -name vendor -o -name testdata \) -prune -o \
    -type f -name '*.go' -print0 | xargs -0 -r gopls check -severity=hint
go build ./...
go vet ./...
go test ./...
```

- Read the diagnostic output even when the command exits successfully. Fix relevant hints and warnings, rerun the checks and explain any remaining findings. Do not apply code actions blindly.
- Run checks in each modified module separately, including a local Arikawa fork. Keep unrelated third-party code out of the app's checks.
- Run the existing tests. Do not write new unit tests unless explicitly requested. Use `go test -race ./...` when changing concurrent behavior and relevant tests exist. For command behavior, use offline payloads or fixtures where available.
- Never start the live bot, use production credentials, register live commands, send Discord messages or deploy as part of routine verification. Report unverified live behavior and any checks that could not run.

## Git

Treat the entire VenbotGo port as one large feature. **Make multiple focused local commits as you work**, including small changes that belong to the port. Do not wait until the end or ask for approval for each commit.

- When starting the port, if VenbotGo has no repository, initialize Git in this directory and commit `PLAN.md` and `AGENTS.md` as the baseline on `main`. Work on `feat/port` unless already on a feature branch.
- Commit each coherent, verified change before moving on. Natural boundaries include project setup, command dispatch, each related group of utilities and integration fixes. Keep each commit reviewable and the project buildable once the module exists.
- Review the staged diff and include only relevant files. Commit changes to a local Arikawa fork in its own repository. Preserve unrelated work, clean up temporary files and never push.
- Use concise subjects without Conventional Commit prefixes. Include an `Assisted-by: <exact model name>` trailer on every commit. Do not guess the model name.
- Use `git commit --no-gpg-sign` during implementation. Once verification passes, rebase to sign the new commits together. Preserve commit boundaries and existing history. For a new repository, include the baseline in the signing pass and keep `main` pointing to the signed baseline.
- Check Git status and history in each affected repository before finishing. Commit any remaining port changes and report the resulting commits and signing status.

## Scope

Complete the requested scope. Do not move requested work to a future phase, create a schedule or leave placeholders for working features.
