# AgentDrop releases and configuration

## Install the desktop app

Download the installer for your system from the repository's **Releases** tab.

| System | Installation |
| --- | --- |
| Windows x64 | Run the NSIS `-setup.exe` or the WiX `.msi`. |
| macOS 12 or later | Choose the `aarch64` download for Apple Silicon or `x64`/`x86_64` for Intel. Open the `.dmg` and drag AgentDrop to Applications, or extract the `.app.zip` and move AgentDrop.app there. |
| Linux x64 | Install the `.deb` with your package manager on a compatible Debian-based system, or mark the `.AppImage` executable with `chmod +x <filename>.AppImage` and run it. |

The desktop app starts its bundled `agentdropd` automatically. Desktop installation and onboarding require no `.env` file. Standalone `agentdropd` and `agentdrop-relay` downloads are available for headless deployments. On macOS and Linux, use `chmod +x` on the downloaded standalone binary before running it.

## Configure AgentDrop

On first launch, **Set up AgentDrop** opens after the local daemon connects. Choose **Use local defaults** for local SQLite and storage, or configure a relay, authentication, a database, S3/R2 storage, or an AI provider as needed. The wizard can test those connections. Reopen it under **Settings → Account → Configure & Test**.

The daemon saves ordinary settings in its local database. It stores credentials such as authentication secrets, database URLs, storage credentials, and AI API keys in Windows Credential Manager, macOS Keychain, or the Linux desktop's Secret Service. If a keychain write fails, the daemon encrypts the credential with the device key and saves it in its local database. The wizard shows whether a credential is saved. Enter a new value to replace it or leave the field blank to keep the saved value.

## Publish a release

Push a `v*.*.*` tag on the release commit, or run **Actions → Release → Run workflow** and enter an existing release tag. Keep the Tauri bundle version in `apps/desktop/src-tauri/tauri.conf.json` aligned with the tag. The workflow publishes the installers and standalone binaries after all four builds succeed.

## Signing secrets

Set these repository secrets under **Settings → Secrets and variables → Actions**. With no signing secrets, Windows installers are unsigned and macOS bundles are ad-hoc signed. macOS may require manual approval to open an ad-hoc signed download.

| Windows secret | Value |
| --- | --- |
| `WINDOWS_CERTIFICATE` | Plain base64 of an Authenticode code-signing `.pfx` containing the private key. |
| `WINDOWS_CERTIFICATE_PASSWORD` | The `.pfx` export password. |

The workflow imports the Windows certificate into the runner's certificate store and uses its thumbprint for Tauri signing and SHA-256 timestamping. See [Tauri's Windows signing guide](https://v2.tauri.app/distribute/sign/windows/).

| macOS secret | Value |
| --- | --- |
| `APPLE_CERTIFICATE` | Base64 of a **Developer ID Application** `.p12` with its private key. |
| `APPLE_CERTIFICATE_PASSWORD` | The `.p12` export password. |
| `APPLE_SIGNING_IDENTITY` | Optional identity name as shown by `security find-identity -v -p codesigning`. Tauri can infer it from the imported certificate. |
| `APPLE_ID` | Apple account email for notarization. |
| `APPLE_PASSWORD` | App-specific password for that Apple account. |
| `APPLE_TEAM_ID` | Apple Developer Team ID. |

Provide all three Apple account secrets along with the signing certificate to notarize a public macOS release. See [Tauri's macOS signing and notarization guide](https://v2.tauri.app/distribute/sign/macos/).
