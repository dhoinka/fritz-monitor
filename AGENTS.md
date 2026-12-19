# Agent instructions

## Go guidelines

- Follow [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). Run `gofmt` on changed Go files.
- Use clear, idiomatic names without repeating the package name. Prefer straightforward code, early returns for errors, and concrete types unless an interface is useful. Define small interfaces where they are consumed.
- Handle errors explicitly. Add context when it helps diagnose the failure, and use `%w` when callers need to inspect the underlying error. Never include credentials in errors or logs.
- Pass `context.Context` as the first parameter for cancellable operations. Close response bodies and make sure background work can stop. Protect shared state and preserve the collector's non-overlapping polling behavior.
- Prefer the standard library and existing dependencies. Keep application wiring in `cmd/` and implementation packages in `internal/`.

## Verification

- Run `go test ./...` from the repository root after changing Go code. Use `go test -race ./...` for changes to polling or shared state.
- Keep tests independent of real routers and credentials. Use the existing simulated-router tests for TR-064 behavior. Use table-driven tests when several cases exercise the same behavior.
- Keep local credentials in environment variables or the local `.env`; never commit them.

## Git commit attribution

- Always use the existing Git user configuration for commit authorship.
- Never add Codex, ChatGPT, OpenAI, or any other AI assistant or coding agent as a commit author or co-author. Never add AI `Co-authored-by` trailers, generation notices, signatures, or promotional text to commit messages.
- Preserve legitimate human co-authorship and existing human attribution. These rules apply to all commits, including amended, squashed, and merge commits.
