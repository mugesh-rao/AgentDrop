# AgentDrop user guide

This guide covers version 0.3.0, which works on one computer. Commands are for Windows PowerShell.

## 1. Install

Download the `-setup.exe` from the repository's **Releases** page and run it. It installs for your user account only, so it does not need administrator rights.

Builds are unsigned. If SmartScreen appears, choose **More info → Run anyway**, and only for a file you downloaded from this repository.

To build the installer yourself, see [Build from source](../README.md#build-from-source).

## 2. First run

AgentDrop starts a background service (`agentdropd`) by itself. When the **Set up AgentDrop** window opens, choose **Use local defaults**. Everything then stays on your computer. You can reopen the window under **Settings → Account → Configure & Test**.

The other options in that window (relay, sign-in, database, S3/R2, AI provider) can be saved and tested, but the app does not use them yet.

## 3. Where your data is

| What | Location |
| :--- | :--- |
| Desktop app data | `%APPDATA%\co.agentdrop.desktop` |
| Service run by hand | `%USERPROFILE%\.agentdrop` (change with `--data-dir`) |
| Saved credentials | Windows Credential Manager |

To back up, quit AgentDrop and copy the data folder. Turn on disk encryption (BitLocker or Device encryption) if the files are sensitive.

## 4. Add files

The **Drop files** dialog does not save file contents yet. Until it does, use the local API.

**a. Start the service by hand.** Quit the desktop app first. Then run the service against the same data folder (the program is in the AgentDrop install folder, or in `apps\desktop\src-tauri\binaries` if you built it):

```powershell
.\agentdropd.exe --data-dir "$env:APPDATA\co.agentdrop.desktop"
```

It prints one line with an `api` address and a `token`. Leave this window open. The token is a password for your drive: don't share it.

**b. In a second PowerShell window,** paste the values from that line:

```powershell
$api = "http://127.0.0.1:PORT"
```

```powershell
$headers = @{ Authorization = "Bearer TOKEN" }
```

```powershell
function Invoke-Drop($method, $body) { Invoke-RestMethod -Method Post -Uri "$api/agentdrop.v1.$method" -Headers $headers -ContentType "application/json" -Body ($body | ConvertTo-Json -Depth 6) }
```

**c. Create a folder and import files:**

```powershell
$folder = (Invoke-Drop "FolderService/CreateFolder" @{ name = "Marketing" }).folder
```

```powershell
Invoke-Drop "FileService/ImportPaths" @{ folderId = $folder.id; paths = @("C:\path\to\plan.md") }
```

**d. Check that search finds it:**

```powershell
Invoke-Drop "SearchService/Search" @{ query = "launch" }
```

## 5. Connect an AI agent

With the service from step 4 still running, create a token that can read one folder:

```powershell
$agent = Invoke-Drop "AgentService/ConnectAgent" @{ name = "Claude"; tool = "Claude Code"; connection = "Local"; scopes = @(@{ path = "Marketing"; permission = "Read" }); tokenTtl = "24h" }
```

```powershell
$agent.configSnippet
```

Run or paste what it prints into your agent. For Claude Code it is a `claude mcp add` command. The snippet contains the token, so treat it as a password.

The agent connects to `http://127.0.0.1:3939/mcp` while the service (or the desktop app) is running. When you are done, you can close the manual service with `Ctrl+C` and use the desktop app again with the same data.

### What an agent can do

| Tool | Purpose |
| :--- | :--- |
| `drive_list`, `drive_search`, `drive_read`, `drive_status` | Browse, search and read granted folders |
| `context_get` | A short summary of matching passages and the agent's assignments |
| `assignments_list`, `assignment_update` | Tasks assigned to this agent |
| `doc_read`, `doc_append` | Read a page; adding text needs `Append` or `Write` |
| `branch_create`, `branch_submit` | Create and submit a branch (`Branch only` or `Write`) |
| `drive_write` | Currently refused: agent file writes are not finished |

An agent sees nothing outside the folders in its token. Tokens expire after the time you chose.

## 6. Troubleshooting

| Problem | Try |
| :--- | :--- |
| The app opens but stays empty | Quit from the tray icon and start it again. Make sure no second copy of `agentdropd` is using the same data folder |
| An agent cannot connect | Check the app or service is running. If port 3939 is busy, the service picks another port and prints it |
| `this agent token does not have access` | Grant the folder in the token's `scopes`, using the exact folder name |
| `agent token has expired` | Create a new token |
| Check the local database | `.\agentdropd.exe doctor` (checks the `.agentdrop` folder) |
