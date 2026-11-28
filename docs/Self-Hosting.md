# Self-hosting AgentDrop

## What you can run yourself today

| Piece | Status |
| :--- | :--- |
| Desktop app and local service | Works. All data stays on your machine |
| Service on a server or in a container (`agentdropd`) | Runs, with the API and MCP server reachable only from the same machine |
| Relay server (`agentdrop-relay`) | **Experimental.** The app does not connect to it yet |

There is no multi-computer sync yet, so running a relay does not give your team a shared drive.

## Run the local service without the desktop app

```powershell
go build -o agentdropd.exe ./cmd/agentdropd
```

```powershell
.\agentdropd.exe --data-dir .\data
```

It prints the API address and a session token. Both the API and the MCP server listen on `127.0.0.1`. Use it as described in the [user guide](User-Guide.md#4-add-files). Don't put it behind a public proxy: it is built for one local user.

## Run the experimental relay

> [!CAUTION]
> **The relay has no authentication.** Anyone who can reach it can create sign-ins for any email address and read or write stored records. Run it only on your own machine, for development. The provided Compose file binds it to `127.0.0.1` for this reason. Do not change that, and do not deploy it.

You need Docker with Compose. From the repository root:

```powershell
docker compose -f deploy/relay/docker-compose.yml up --build
```

Check that it is up:

```powershell
Invoke-RestMethod http://127.0.0.1:8443/healthz
```

| Variable | Default in Compose | Meaning |
| :--- | :--- | :--- |
| `RELAY_LISTEN` | `:8443` | Listen address inside the container |
| `RELAY_URL` | `http://localhost:8443` | Address used in sign-in links |
| `DATABASE_URL` | local Postgres | Postgres connection string |
| `AUTH` | `clerk` | Provider name only; no tokens are verified yet |

The Compose file uses a development database password. The relay serves plain HTTP.

## What must be built before a team can self-host

1. Real sign-in and permission checks on every relay endpoint.
2. A sync client in `agentdropd` that talks to the relay.
3. Key exchange for end-to-end encryption between members.
4. TLS, backups and an upgrade path.

The design for these is in the [backend plan](Tech/Backend-Plan.md) (phases 3 and 4).
