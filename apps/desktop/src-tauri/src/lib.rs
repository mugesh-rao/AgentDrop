use rand::RngCore;
use serde::{Deserialize, Serialize};
use std::{
    io::{BufRead, BufReader, Write},
    path::PathBuf,
    process::{Child, Command, Stdio},
    sync::Mutex,
};
use tauri::{
    menu::{Menu, MenuItem},
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    Manager,
};

#[derive(Clone, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct DaemonConnection {
    pub api_url: String,
    pub ws_url: String,
    pub mcp_url: String,
    pub token: String,
    pub version: String,
}

#[derive(Deserialize)]
struct ReadyEvent {
    event: String,
    api: String,
    mcp: String,
    version: String,
}

struct DaemonManager {
    child: Option<Child>,
    conn: Option<DaemonConnection>,
}

struct DaemonState(Mutex<DaemonManager>);

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub struct RuntimeInfo {
    pub app_version: String,
    pub platform: &'static str,
    pub arch: &'static str,
    pub sidecar_status: &'static str,
}

#[tauri::command]
fn get_runtime_info(app: tauri::AppHandle, state: tauri::State<'_, DaemonState>) -> RuntimeInfo {
    let running = state
        .0
        .lock()
        .map(|g| g.conn.is_some())
        .unwrap_or(false);
    RuntimeInfo {
        app_version: app.package_info().version.to_string(),
        platform: std::env::consts::OS,
        arch: std::env::consts::ARCH,
        sidecar_status: if running { "ready" } else { "stopped" },
    }
}

#[tauri::command]
fn get_daemon_connection(state: tauri::State<'_, DaemonState>) -> Result<DaemonConnection, String> {
    let guard = state.0.lock().map_err(|_| "daemon state lock poisoned")?;
    guard
        .conn
        .clone()
        .ok_or_else(|| "daemon is not running".to_string())
}

#[tauri::command]
fn restart_daemon(
    app: tauri::AppHandle,
    state: tauri::State<'_, DaemonState>,
) -> Result<DaemonConnection, String> {
    let mut guard = state.0.lock().map_err(|_| "daemon state lock poisoned")?;
    if let Some(mut old) = guard.child.take() {
        let _ = old.kill();
        let _ = old.wait();
    }
    guard.conn = None;
    let (child, conn) = spawn_daemon(&app)?;
    guard.child = Some(child);
    guard.conn = Some(conn.clone());
    Ok(conn)
}

fn generate_token_hex() -> String {
    let mut bytes = [0u8; 32];
    rand::thread_rng().fill_bytes(&mut bytes);
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

fn find_sidecar_binary() -> Option<PathBuf> {
    let ext = if cfg!(windows) { ".exe" } else { "" };
    let triple = format!("{}-{}", std::env::consts::ARCH, std::env::consts::OS);
    if let Ok(exe) = std::env::current_exe() {
        if let Some(dir) = exe.parent() {
            let direct = dir.join(format!("agentdropd{}", ext));
            if direct.exists() {
                return Some(direct);
            }
            let win_triple = dir.join(format!("agentdropd-x86_64-pc-windows-msvc{}", ext));
            if win_triple.exists() {
                return Some(win_triple);
            }
            // Dev mode: target/debug -> src-tauri/binaries/
            let dev_bin = dir
                .parent()
                .and_then(|p| p.parent())
                .map(|p| p.join("binaries"));
            if let Some(bdir) = dev_bin {
                if let Ok(entries) = std::fs::read_dir(bdir) {
                    for e in entries.flatten() {
                        let p = e.path();
                        if p.file_name()
                            .and_then(|n| n.to_str())
                            .map(|n| n.starts_with("agentdropd"))
                            .unwrap_or(false)
                        {
                            return Some(p);
                        }
                    }
                }
            }
        }
    }
    let _ = triple;
    None
}

fn spawn_daemon(app: &tauri::AppHandle) -> Result<(Child, DaemonConnection), String> {
    let bin = find_sidecar_binary().ok_or_else(|| "agentdropd sidecar binary not found".to_string())?;
    let data_dir = app
        .path()
        .app_data_dir()
        .map_err(|e| format!("app_data_dir: {}", e))?;
    let _ = std::fs::create_dir_all(&data_dir);

    let token = generate_token_hex();
    let mut command = Command::new(bin);
    // The daemon is a console program; without this Windows opens a console window for it.
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        const CREATE_NO_WINDOW: u32 = 0x0800_0000;
        command.creation_flags(CREATE_NO_WINDOW);
    }
    let mut child = command
        .arg("--desktop")
        .arg("--data-dir")
        .arg(&data_dir)
        .arg("--listen")
        .arg("127.0.0.1:0")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::inherit())
        .spawn()
        .map_err(|e| format!("spawn agentdropd: {}", e))?;

    // Keep the pipe open: the daemon exits when it closes, so it never outlives the app.
    if let Some(stdin) = child.stdin.as_mut() {
        let _ = writeln!(stdin, "{}", token);
        let _ = stdin.flush();
    }

    let stdout = child
        .stdout
        .take()
        .ok_or_else(|| "missing agentdropd stdout".to_string())?;
    let mut reader = BufReader::new(stdout);
    let mut line = String::new();
    reader
        .read_line(&mut line)
        .map_err(|e| format!("read ready line: {}", e))?;

    let ready: ReadyEvent =
        serde_json::from_str(line.trim()).map_err(|e| format!("parse ready json ({}): {}", line.trim(), e))?;
    if ready.event != "ready" {
        return Err(format!("unexpected daemon event: {}", ready.event));
    }

    let ws_url = ready
        .api
        .replacen("http://", "ws://", 1)
        .replacen("https://", "wss://", 1);

    Ok((
        child,
        DaemonConnection {
            api_url: ready.api,
            ws_url,
            mcp_url: ready.mcp,
            token,
            version: ready.version,
        },
    ))
}

fn show_main_window(app: &tauri::AppHandle) {
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.unminimize();
        let _ = window.show();
        let _ = window.set_focus();
    }
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .manage(DaemonState(Mutex::new(DaemonManager {
            child: None,
            conn: None,
        })))
        .setup(|app| {
            if let Ok((child, conn)) = spawn_daemon(app.handle()) {
                if let Ok(mut guard) = app.state::<DaemonState>().0.lock() {
                    guard.child = Some(child);
                    guard.conn = Some(conn);
                }
            }

            let show_item = MenuItem::with_id(app, "show", "Open AgentDrop", true, None::<&str>)?;
            let quit_item = MenuItem::with_id(app, "quit", "Quit", true, None::<&str>)?;
            let menu = Menu::with_items(app, &[&show_item, &quit_item])?;

            let mut tray_builder = TrayIconBuilder::new()
                .menu(&menu)
                .tooltip("AgentDrop")
                .show_menu_on_left_click(false)
                .on_menu_event(|app, event| match event.id.as_ref() {
                    "show" => show_main_window(app),
                    "quit" => {
                        if let Ok(mut guard) = app.state::<DaemonState>().0.lock() {
                            if let Some(mut child) = guard.child.take() {
                                let _ = child.kill();
                                let _ = child.wait();
                            }
                        }
                        app.exit(0);
                    }
                    _ => {}
                })
                .on_tray_icon_event(|tray, event| {
                    if let TrayIconEvent::Click {
                        button: MouseButton::Left,
                        button_state: MouseButtonState::Up,
                        ..
                    } = event
                    {
                        show_main_window(tray.app_handle());
                    }
                });

            if let Some(icon) = app.default_window_icon() {
                tray_builder = tray_builder.icon(icon.clone());
            }

            tray_builder.build(app)?;
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            get_runtime_info,
            get_daemon_connection,
            restart_daemon
        ])
        .run(tauri::generate_context!())
        .expect("error while running AgentDrop");
}
