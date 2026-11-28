<p align="center">
  <img src="docs/brand/logo-d-sliced-drop.png" alt="AgentDrop logo" width="120">
</p>

<h1 align="center">AgentDrop</h1>

<p align="center">
  A local-first shared drive for people and AI agents.<br>
  Your files, tasks and notes stay on your computer, and agents only read the folders you grant.
</p>

<p align="center">
  <a href="LICENSE.md">MIT License</a> ·
  <a href="docs/User-Guide.md">User guide</a> ·
  <a href="docs/Self-Hosting.md">Self-hosting</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

> [!WARNING]
> **Early preview (0.3.0).** AgentDrop currently works on **one computer**. Team sync, sign-in and cloud storage are not finished. Don't use it as the only copy of anything important.

## What works today

| Feature | Notes |
| :--- | :--- |
| Desktop app | Tauri app that starts its own background service, `agentdropd` |
| Folders, files and versions | Stored locally in SQLite and a chunk store |
| Keyword search | Full-text search over names and text files |
| MCP server for AI agents | 12 tools at `http://127.0.0.1:3939/mcp`, with expiring tokens limited to the folders you grant |
| Guardrails | Secret scanner on writes, audit log of actions |
| Assignments, branches, merging | Implemented in the core service; the app screens are still being connected |
| Docs | Markdown pages saved by the local service (no live co-editing yet) |

## Not working yet

| Area | Current state |
| :--- | :--- |
| Dropping files in the app window | The **Drop files** dialog does not save file contents yet. Import files through the local API ([guide](docs/User-Guide.md#4-add-files)) |
| Agent token in the app | **Connect agent** does not show the token yet. Create it through the local API ([guide](docs/User-Guide.md#5-connect-an-ai-agent)) |
| Agents writing files | Agents can read and search. File writes through MCP are refused |
| Sync between computers | No peer-to-peer or relay sync |
| Sign-in and invites | Screens and server endpoints are placeholders |
| S3 / R2 storage | Settings are saved, nothing is uploaded |
| Search by meaning (vectors) | Not connected; search is keyword-based |
| Running agents from AgentDrop (ACP) | Not connected |
| Synced folder on disk | Not connected |

The full design for the unfinished parts is in the [backend plan](docs/Tech/Backend-Plan.md).

## Install

1. Open this repository's **Releases** page and download the installer for your system.
2. **Windows:** run the `-setup.exe`. Builds are unsigned, so Windows SmartScreen may warn you: choose **More info → Run anyway** only if you downloaded it from this repository.
3. Start AgentDrop and choose **Use local defaults** in the setup window.

If there is no release yet, [build it from source](#build-from-source). macOS and Linux installers are produced by the release workflow but have not been tested.

Next: the [user guide](docs/User-Guide.md).

## Build from source

**You need:** Go 1.26+, Node.js 22+, pnpm 11, Rust (stable). On Windows, also the Microsoft C++ Build Tools and WebView2 (included in current Windows versions). Linux needs the [Tauri system packages](https://v2.tauri.app/start/prerequisites/).

Run these from the repository root.

```powershell
pnpm --dir apps/desktop install
```

Build the background service (macOS and Linux: `bash scripts/build-sidecar.sh`):

```powershell
.\scripts\build-sidecar.ps1
```

Run the app in development:

```powershell
pnpm --dir apps/desktop tauri dev
```

Or build the installer, which is written to `apps/desktop/src-tauri/target/release/bundle/`:

```powershell
pnpm --dir apps/desktop tauri build
```

## How it fits together

```text
Desktop app (React in Tauri)
        │  local HTTP, protected by a per-launch token
        ▼
agentdropd (Go) ── SQLite + chunk store on your computer
        │  MCP on 127.0.0.1:3939, protected by agent tokens
        ▼
Claude Code · Cursor · Codex

agentdrop-relay (Go + Postgres): experimental, not used by the app yet
```

## Repository layout

| Path | Contents |
| :--- | :--- |
| `apps/desktop/` | Desktop app: React UI and the Tauri shell |
| `cmd/agentdropd/` | Local background service |
| `cmd/agentdrop-relay/` | Experimental relay server |
| `internal/` | Go packages (storage, search, agents, docs, merge, guardrails) |
| `proto/` | API definitions shared by Go and TypeScript |
| `deploy/relay/` | Docker setup for the relay |
| `scripts/` | Build and code-generation scripts |
| `docs/` | Guides, product notes, design system |

## Documentation

- [User guide](docs/User-Guide.md): install, first run, connect an agent
- [Self-hosting](docs/Self-Hosting.md): what you can run yourself today
- [Releases and configuration](docs/Tech/Release-And-Config.md): publishing builds and signing
- [Design system](docs/brand/Design.md): how to build new screens
- [Security](SECURITY.md) · [Changelog](CHANGELOG.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

## License

[MIT](LICENSE.md). You may use, change, share and sell it, as long as you keep the license notice.
The vendored Yjs engine in `internal/ydoc/ygo` is MIT-licensed by its authors; see the [third-party notices](THIRD_PARTY_NOTICES.md).
