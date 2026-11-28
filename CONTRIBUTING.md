# Contributing to AgentDrop

Thanks for helping. The most useful work right now is listed under [Not working yet](README.md#not-working-yet).

## Set up

Follow [Build from source](README.md#build-from-source).

## Before you open a pull request

Run all of these from the repository root.

```powershell
go test ./...
```

```powershell
go vet ./...
```

```powershell
pnpm --dir apps/desktop build
```

```powershell
pnpm --dir apps/desktop lint
```

```powershell
cargo check --manifest-path apps/desktop/src-tauri/Cargo.toml
```

`cargo check` needs the background service built first (`scripts/build-sidecar.ps1` or `.sh`).

## Rules

- **Keep changes small** and explain why in the pull request.
- **Add a test** for behaviour you change, especially anything about permissions, merging, sync or encryption.
- **Agent tools must check the token's scopes.** Every new MCP tool goes through `internal/mcp/scope.go`.
- **UI** follows the [design system](docs/brand/Design.md).
- **API changes** go in `proto/`, then regenerate the code with `buf generate`. Don't edit generated files by hand.
- **Never commit** secrets, `.env` files, data folders or built binaries.
- **Dependencies:** after adding one, run `python scripts/third_party_notices.py`. Don't add GPL or AGPL code.
- **Be honest in docs:** only list a feature as working once it works end to end.

## Licensing

By contributing, you agree that your work is released under the [MIT License](LICENSE.md).
