use std::time::Duration;

use tauri::{AppHandle, Emitter, Manager, State};
use tauri_plugin_shell::process::{CommandChild, CommandEvent};
use tauri_plugin_shell::ShellExt;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::sync::{Mutex, Notify};
use tokio::time::{sleep, timeout};

use crate::connection::{validate_daemon_port, DEFAULT_DAEMON_PORT};

const MAX_BACKOFF: Duration = Duration::from_secs(30);
const INITIAL_BACKOFF: Duration = Duration::from_secs(1);

#[derive(serde::Serialize, serde::Deserialize, Clone, Debug, Default, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct SidecarStatus {
    pub running: bool,
    pub healthy: bool,
    pub restarts: u32,
    pub pid: Option<u32>,
    pub last_error: Option<String>,
    pub port: u16,
}

struct SidecarInner {
    status: SidecarStatus,
    child: Option<CommandChild>,
    stop_requested: bool,
    generation: u64,
}

impl SidecarInner {
    fn new(port: u16) -> Self {
        Self {
            status: SidecarStatus {
                port,
                ..Default::default()
            },
            child: None,
            stop_requested: false,
            generation: 0,
        }
    }

    fn mark_stopped(&mut self) -> SidecarStatus {
        self.status.running = false;
        self.status.healthy = false;
        self.status.pid = None;
        self.status.clone()
    }

    fn request_stop(&mut self) -> (Option<CommandChild>, SidecarStatus) {
        self.stop_requested = true;
        self.generation = self.generation.wrapping_add(1);
        let child = self.child.take();
        let snapshot = self.mark_stopped();
        (child, snapshot)
    }

    fn request_restart(&mut self) -> (Option<CommandChild>, SidecarStatus) {
        self.stop_requested = false;
        self.generation = self.generation.wrapping_add(1);
        self.status.last_error = None;
        let child = self.child.take();
        let snapshot = if child.is_some() {
            self.mark_stopped()
        } else {
            self.status.clone()
        };
        (child, snapshot)
    }

    fn request_start(&mut self) -> SidecarStatus {
        self.stop_requested = false;
        self.status.clone()
    }

    fn apply_port(&mut self, port: u16) -> Result<(bool, Option<CommandChild>, SidecarStatus), String> {
        let port = validate_daemon_port(port)?;
        if self.status.port == port {
            return Ok((false, None, self.status.clone()));
        }
        self.status.port = port;
        self.generation = self.generation.wrapping_add(1);
        let child = self.child.take();
        let snapshot = if child.is_some() {
            self.mark_stopped()
        } else {
            self.status.clone()
        };
        Ok((true, child, snapshot))
    }
}

pub struct SidecarState {
    inner: Mutex<SidecarInner>,
    wake: Notify,
    control: Notify,
}

impl SidecarState {
    pub fn new() -> Self {
        Self {
            inner: Mutex::new(SidecarInner::new(DEFAULT_DAEMON_PORT)),
            wake: Notify::new(),
            control: Notify::new(),
        }
    }
}

impl Default for SidecarState {
    fn default() -> Self {
        Self::new()
    }
}

pub fn next_backoff(current: Duration) -> Duration {
    std::cmp::min(current.saturating_mul(2), MAX_BACKOFF)
}

pub fn is_http_ok_response(bytes: &[u8]) -> bool {
    let rest = if let Some(rest) = bytes.strip_prefix(b"HTTP/1.1 200") {
        rest
    } else if let Some(rest) = bytes.strip_prefix(b"HTTP/1.0 200") {
        rest
    } else {
        return false;
    };
    matches!(rest.first(), None | Some(b' ' | b'\r' | b'\n'))
}

pub fn supervise(app: AppHandle) {
    tauri::async_runtime::spawn(async move {
        let mut backoff = INITIAL_BACKOFF;
        loop {
            let stopped = {
                let state: State<'_, SidecarState> = app.state();
                let stopped = state.inner.lock().await.stop_requested;
                stopped
            };
            if stopped {
                let state: State<'_, SidecarState> = app.state();
                tokio::select! {
                    _ = state.wake.notified() => {}
                    _ = sleep(Duration::from_secs(2)) => {}
                }
                continue;
            }
            match run_sidecar(&app).await {
                Ok(()) => {
                    backoff = INITIAL_BACKOFF;
                }
                Err(message) => {
                    set_status(&app, |status| {
                        status.running = false;
                        status.healthy = false;
                        status.last_error = Some(message);
                    })
                    .await;
                }
            }
            let should_wait = {
                let state: State<'_, SidecarState> = app.state();
                let mut inner = state.inner.lock().await;
                inner.child = None;
                let was_stopped = inner.stop_requested;
                inner.status.running = false;
                inner.status.healthy = false;
                inner.status.pid = None;
                if !was_stopped {
                    inner.status.restarts = inner.status.restarts.saturating_add(1);
                }
                let snapshot = inner.status.clone();
                drop(inner);
                let _ = app.emit("sidecar-status", snapshot);
                !was_stopped
            };
            if should_wait {
                let state: State<'_, SidecarState> = app.state();
                tokio::select! {
                    _ = state.wake.notified() => {
                        backoff = INITIAL_BACKOFF;
                    }
                    _ = sleep(backoff) => {
                        backoff = next_backoff(backoff);
                    }
                }
            } else {
                backoff = INITIAL_BACKOFF;
            }
        }
    });
}

async fn set_status(app: &AppHandle, mutate: impl FnOnce(&mut SidecarStatus)) {
    let state: State<'_, SidecarState> = app.state();
    let mut inner = state.inner.lock().await;
    mutate(&mut inner.status);
    let snapshot = inner.status.clone();
    drop(inner);
    let _ = app.emit("sidecar-status", snapshot);
}

async fn run_sidecar(app: &AppHandle) -> Result<(), String> {
    let (port, run_generation) = {
        let state: State<'_, SidecarState> = app.state();
        let inner = state.inner.lock().await;
        (inner.status.port, inner.generation)
    };
    let (mut rx, child) = app
        .shell()
        .sidecar("codedockd")
        .map_err(|err| format!("sidecar unavailable: {err}"))?
        .args(["serve"])
        .env("PORT", port.to_string())
        .spawn()
        .map_err(|err| format!("spawn daemon: {err}"))?;
    let pid = child.pid();
    {
        let state: State<'_, SidecarState> = app.state();
        let mut inner = state.inner.lock().await;
        if inner.generation != run_generation {
            drop(inner);
            let _ = child.kill();
            return Ok(());
        }
        inner.child = Some(child);
        inner.status.running = true;
        inner.status.last_error = None;
        inner.status.pid = Some(pid);
        let snapshot = inner.status.clone();
        drop(inner);
        let _ = app.emit("sidecar-status", snapshot);
    }
    loop {
        let healthy = probe_health(port).await;
        set_status(app, |status| {
            status.healthy = healthy;
            if healthy {
                status.last_error = None;
            }
        })
        .await;
        let state: State<'_, SidecarState> = app.state();
        tokio::select! {
            _ = state.control.notified() => {
                let current_gen = state.inner.lock().await.generation;
                if current_gen != run_generation {
                    return Ok(());
                }
            }
            event = rx.recv() => {
                match event {
                    Some(CommandEvent::Terminated(_)) => return Ok(()),
                    Some(CommandEvent::Error(message)) => return Err(message),
                    Some(_) => {}
                    None => return Ok(()),
                }
            }
            _ = sleep(Duration::from_secs(2)) => {}
        }
    }
}

async fn probe_health(port: u16) -> bool {
    let dial = timeout(
        Duration::from_secs(2),
        tokio::net::TcpStream::connect(format!("127.0.0.1:{port}")),
    )
    .await;
    let mut stream = match dial {
        Ok(Ok(stream)) => stream,
        _ => return false,
    };
    if stream
        .write_all(b"GET /healthz HTTP/1.0\r\nHost: localhost\r\n\r\n")
        .await
        .is_err()
    {
        return false;
    }
    let mut buf = [0u8; 128];
    match timeout(Duration::from_secs(2), stream.read(&mut buf)).await {
        Ok(Ok(n)) if n > 0 => is_http_ok_response(&buf[..n]),
        _ => false,
    }
}

#[tauri::command]
pub async fn sidecar_status(state: State<'_, SidecarState>) -> Result<SidecarStatus, String> {
    Ok(state.inner.lock().await.status.clone())
}

async fn finish_child_transition(
    app: &AppHandle,
    state: &State<'_, SidecarState>,
    child: Option<CommandChild>,
    snapshot: SidecarStatus,
) -> Result<(), String> {
    let kill_err = child.and_then(|c| c.kill().err());
    if let Some(ref err) = kill_err {
        let mut inner = state.inner.lock().await;
        inner.status.last_error = Some(err.to_string());
        let updated = inner.status.clone();
        drop(inner);
        let _ = app.emit("sidecar-status", updated);
    } else {
        let _ = app.emit("sidecar-status", snapshot);
    }
    state.control.notify_waiters();
    state.wake.notify_one();
    match kill_err {
        Some(err) => Err(err.to_string()),
        None => Ok(()),
    }
}

#[tauri::command]
pub async fn sidecar_restart(
    app: AppHandle,
    state: State<'_, SidecarState>,
) -> Result<(), String> {
    let (child, snapshot) = {
        let mut inner = state.inner.lock().await;
        inner.request_restart()
    };
    finish_child_transition(&app, &state, child, snapshot).await
}

#[tauri::command]
pub async fn sidecar_stop(app: AppHandle, state: State<'_, SidecarState>) -> Result<(), String> {
    let (child, snapshot) = {
        let mut inner = state.inner.lock().await;
        inner.request_stop()
    };
    finish_child_transition(&app, &state, child, snapshot).await
}

#[tauri::command]
pub async fn sidecar_start(state: State<'_, SidecarState>) -> Result<(), String> {
    {
        let mut inner = state.inner.lock().await;
        let _ = inner.request_start();
    }
    state.wake.notify_one();
    Ok(())
}

#[tauri::command]
pub async fn sidecar_set_port(
    app: AppHandle,
    state: State<'_, SidecarState>,
    port: u16,
) -> Result<(), String> {
    let (changed, child, snapshot) = {
        let mut inner = state.inner.lock().await;
        inner.apply_port(port)?
    };
    if !changed {
        return Ok(());
    }
    finish_child_transition(&app, &state, child, snapshot).await
}

#[cfg(test)]
mod tests {
    use super::*;
    use tokio::net::TcpListener;

    #[test]
    fn validates_http_ok_status_line() {
        assert!(is_http_ok_response(b"HTTP/1.1 200 OK\r\n"));
        assert!(is_http_ok_response(b"HTTP/1.0 200 OK\r\n"));
        assert!(is_http_ok_response(b"HTTP/1.1 200\r\n"));
        assert!(is_http_ok_response(b"HTTP/1.0 200"));
        assert!(!is_http_ok_response(b"HTTP/1.1 2000 OK\r\n"));
        assert!(!is_http_ok_response(b"HTTP/1.1 503 Service Unavailable\r\n"));
        assert!(!is_http_ok_response(b"HTTP/1.1 404 Not Found\r\n"));
        assert!(!is_http_ok_response(b""));
        assert!(!is_http_ok_response(b"OK"));
    }

    #[test]
    fn caps_exponential_backoff() {
        assert_eq!(next_backoff(Duration::from_secs(1)), Duration::from_secs(2));
        assert_eq!(next_backoff(Duration::from_secs(16)), Duration::from_secs(30));
        assert_eq!(next_backoff(Duration::from_secs(30)), Duration::from_secs(30));
    }

    #[test]
    fn manages_inner_lifecycle_state() {
        let mut inner = SidecarInner::new(DEFAULT_DAEMON_PORT);
        assert_eq!(inner.status.port, 8080);
        assert!(!inner.stop_requested);

        inner.status.running = true;
        inner.status.healthy = true;
        inner.status.pid = Some(1234);

        let (_, stopped) = inner.request_stop();
        assert!(inner.stop_requested);
        assert_eq!(inner.generation, 1);
        assert!(!stopped.running);
        assert!(!stopped.healthy);
        assert_eq!(stopped.pid, None);

        let (_, restarted) = inner.request_restart();
        assert!(!inner.stop_requested);
        assert_eq!(inner.generation, 2);
        assert_eq!(restarted.last_error, None);

        assert!(inner.apply_port(0).is_err());
        let (changed, _, _) = inner.apply_port(8080).unwrap();
        assert!(!changed);
        assert_eq!(inner.generation, 2);
        let (changed, _, updated) = inner.apply_port(9090).unwrap();
        assert!(changed);
        assert_eq!(inner.generation, 3);
        assert_eq!(updated.port, 9090);

        let json = serde_json::to_value(SidecarStatus {
            running: true,
            healthy: false,
            restarts: 2,
            pid: Some(42),
            last_error: Some("boom".to_string()),
            port: 9090,
        })
        .unwrap();
        assert_eq!(
            json,
            serde_json::json!({
                "running": true,
                "healthy": false,
                "restarts": 2,
                "pid": 42,
                "lastError": "boom",
                "port": 9090
            })
        );
    }

    async fn serve_once(response: &'static [u8]) -> u16 {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let port = listener.local_addr().unwrap().port();
        tokio::spawn(async move {
            if let Ok((mut socket, _)) = listener.accept().await {
                let mut req = [0u8; 256];
                let _ = socket.read(&mut req).await;
                let _ = socket.write_all(response).await;
                let _ = socket.shutdown().await;
            }
        });
        port
    }

    #[tokio::test]
    async fn probes_ephemeral_health_endpoint() {
        let ok_port = serve_once(
            b"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n{\"status\":\"ok\"}",
        )
        .await;
        assert!(probe_health(ok_port).await);

        let short_ok_port = serve_once(b"HTTP/1.0 200\r\n").await;
        assert!(probe_health(short_ok_port).await);

        let err_port = serve_once(b"HTTP/1.1 503 Service Unavailable\r\n\r\n").await;
        assert!(!probe_health(err_port).await);

        let closed_port = serve_once(b"").await;
        assert!(!probe_health(closed_port).await);

        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let unused_port = listener.local_addr().unwrap().port();
        drop(listener);
        assert!(!probe_health(unused_port).await);
    }
}
