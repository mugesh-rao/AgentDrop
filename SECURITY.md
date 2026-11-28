# Security

## Report a vulnerability

Please don't post details in a public issue. Use the repository's **Security** tab → **Report a vulnerability** (GitHub private vulnerability reporting). Include the version, steps to reproduce and the impact.

If that button isn't there, open an issue that only asks the maintainers for a private way to reach them.

## Supported versions

AgentDrop is an early preview. Only the latest code on `main` receives fixes.

## Known limitations

| Area | Limitation |
| :--- | :--- |
| Relay server | No authentication. Local development only; never expose it to a network |
| Files on disk | Don't rely on AgentDrop to encrypt local files. Use your operating system's disk encryption |
| Team encryption | End-to-end encrypted sharing is designed but not finished |
| Installers | Unsigned unless the release was built with signing certificates |
| Secret scanner | Catches common key formats only. It is a safety net, not a guarantee |
| Fonts | The app loads fonts from Google Fonts, which contacts Google's servers |

## What the local service protects against

- The local API requires a random token for each launch, accepts only the app's own web origins and loopback host names, and listens on `127.0.0.1`.
- Agent (MCP) tokens are stored only as hashes, expire, can be revoked, and only reach the folders in their scopes.
- Anyone who already controls your user account can read your data. AgentDrop does not defend against that.
