# Changelog

## 0.3.0 (unreleased preview)

First public version. Works on a single computer.

### Added
- Desktop app (Tauri) with a bundled Go background service.
- Local folders, files and versions, keyword search, assignments, branches and merging, audit log, secret scanner.
- MCP server with 12 tools and expiring, folder-scoped agent tokens.
- Setup window for local defaults and service settings.
- Experimental relay server.
- Build and release workflows.

### Fixed before publishing
- Agent tools now enforce token scopes. Before, an agent could list, search and read folders it was not granted.
- The background service now stops when the desktop app quits or crashes, and no longer opens a console window on Windows.
- The relay's sign-in page now escapes the device code, and the Compose file only listens on the local machine.

### Known gaps
See [Not working yet](README.md#not-working-yet).
