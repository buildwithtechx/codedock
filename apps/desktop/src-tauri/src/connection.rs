use tauri::AppHandle;
use tauri_plugin_store::StoreExt;

const STORE_PATH: &str = "connection.json";
const KEYRING_SERVICE: &str = "run.codedock.desktop";
const KEYRING_USER: &str = "daemon-token";

pub const DEFAULT_DAEMON_URL: &str = "http://localhost:8080";
pub const DEFAULT_DAEMON_PORT: u16 = 8080;

#[derive(serde::Serialize, serde::Deserialize, Clone, Debug, Default, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct DaemonConnection {
    pub daemon_url: String,
    pub daemon_port: u16,
    pub has_token: bool,
}

fn store(app: &AppHandle) -> Result<std::sync::Arc<tauri_plugin_store::Store<tauri::Wry>>, String> {
    app.store(STORE_PATH).map_err(|err| err.to_string())
}

pub fn normalize_daemon_url(url: &str) -> Result<String, String> {
    let trimmed = url.trim().trim_end_matches('/');
    if trimmed.is_empty() {
        return Err("daemon url is required".to_string());
    }
    if trimmed.chars().any(|c| c.is_whitespace() || c.is_control()) {
        return Err("daemon url must not contain whitespace or control characters".to_string());
    }
    let (scheme, rest) = trimmed
        .split_once("://")
        .ok_or_else(|| "daemon url must start with http(s)://".to_string())?;
    let scheme_lower = scheme.to_ascii_lowercase();
    if scheme_lower != "http" && scheme_lower != "https" {
        return Err("daemon url must start with http(s)://".to_string());
    }
    let authority = rest.split(['/', '?', '#']).next().unwrap_or("");
    if authority.is_empty() {
        return Err("daemon url must include a host".to_string());
    }
    let host_port = authority
        .rsplit_once('@')
        .map(|(_, hp)| hp)
        .unwrap_or(authority);
    if host_port.is_empty() {
        return Err("daemon url must include a host".to_string());
    }
    if let Some(after_bracket) = host_port.strip_prefix('[') {
        let (ipv6, tail) = after_bracket
            .split_once(']')
            .ok_or_else(|| "daemon url has an invalid IPv6 host".to_string())?;
        if ipv6.is_empty() {
            return Err("daemon url must include a host".to_string());
        }
        if let Some(port_str) = tail.strip_prefix(':') {
            parse_port_str(port_str)?;
        } else if !tail.is_empty() {
            return Err("daemon url has an invalid host".to_string());
        }
    } else if let Some((host, port_str)) = host_port.split_once(':') {
        if port_str.contains(':') {
            return Err("daemon url must wrap IPv6 hosts in brackets".to_string());
        }
        if host.is_empty() {
            return Err("daemon url must include a host".to_string());
        }
        parse_port_str(port_str)?;
    }
    Ok(format!("{scheme_lower}://{rest}"))
}

fn parse_port_str(port_str: &str) -> Result<u16, String> {
    let port = port_str
        .parse::<u16>()
        .map_err(|_| "daemon url has an invalid port".to_string())?;
    validate_daemon_port(port)
}

pub fn validate_daemon_port(port: u16) -> Result<u16, String> {
    if port == 0 {
        return Err("port is required".to_string());
    }
    Ok(port)
}

pub fn normalize_token(token: &str) -> Result<String, String> {
    let trimmed = token.trim();
    if trimmed.is_empty() {
        return Err("token is required".to_string());
    }
    Ok(trimmed.to_string())
}

fn resolve_stored_url(value: Option<&serde_json::Value>) -> String {
    value
        .and_then(|v| v.as_str())
        .and_then(|s| normalize_daemon_url(s).ok())
        .unwrap_or_else(|| DEFAULT_DAEMON_URL.to_string())
}

fn resolve_stored_port(value: Option<&serde_json::Value>) -> u16 {
    value
        .and_then(|v| v.as_u64())
        .and_then(|p| u16::try_from(p).ok())
        .filter(|&p| p > 0)
        .unwrap_or(DEFAULT_DAEMON_PORT)
}

#[tauri::command]
pub fn get_connection(app: AppHandle) -> Result<DaemonConnection, String> {
    let store = store(&app)?;
    let url = resolve_stored_url(store.get("daemonUrl").as_ref());
    let port = resolve_stored_port(store.get("daemonPort").as_ref());
    let entry =
        keyring::Entry::new(KEYRING_SERVICE, KEYRING_USER).map_err(|err| err.to_string())?;
    let has_token = matches!(entry.get_password(), Ok(ref value) if !value.trim().is_empty());
    Ok(DaemonConnection {
        daemon_url: url,
        daemon_port: port,
        has_token,
    })
}

#[tauri::command]
pub fn set_daemon_url(app: AppHandle, url: String) -> Result<(), String> {
    let normalized = normalize_daemon_url(&url)?;
    let store = store(&app)?;
    store.set("daemonUrl", serde_json::json!(normalized));
    store.save().map_err(|err| err.to_string())?;
    Ok(())
}

#[tauri::command]
pub fn set_daemon_port(app: AppHandle, port: u16) -> Result<(), String> {
    let validated = validate_daemon_port(port)?;
    let store = store(&app)?;
    store.set("daemonPort", serde_json::json!(validated));
    store.save().map_err(|err| err.to_string())?;
    Ok(())
}

#[tauri::command]
pub fn save_token(token: String) -> Result<(), String> {
    let normalized = normalize_token(&token)?;
    let entry =
        keyring::Entry::new(KEYRING_SERVICE, KEYRING_USER).map_err(|err| err.to_string())?;
    entry
        .set_password(&normalized)
        .map_err(|err| err.to_string())?;
    Ok(())
}

#[tauri::command]
pub fn load_token() -> Result<String, String> {
    let entry =
        keyring::Entry::new(KEYRING_SERVICE, KEYRING_USER).map_err(|err| err.to_string())?;
    entry.get_password().map_err(|err| err.to_string())
}

#[tauri::command]
pub fn clear_token() -> Result<(), String> {
    let entry =
        keyring::Entry::new(KEYRING_SERVICE, KEYRING_USER).map_err(|err| err.to_string())?;
    match entry.delete_credential() {
        Ok(()) => Ok(()),
        Err(keyring::Error::NoEntry) => Ok(()),
        Err(err) => Err(err.to_string()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn normalizes_valid_daemon_urls() {
        assert_eq!(
            normalize_daemon_url("  https://ops.example/  ").unwrap(),
            "https://ops.example"
        );
        assert_eq!(
            normalize_daemon_url("HTTP://localhost:8080///").unwrap(),
            "http://localhost:8080"
        );
        assert_eq!(
            normalize_daemon_url("http://[::1]:8080/").unwrap(),
            "http://[::1]:8080"
        );
        assert_eq!(
            normalize_daemon_url("https://ops.example/subpath/").unwrap(),
            "https://ops.example/subpath"
        );
    }

    #[test]
    fn rejects_invalid_daemon_urls() {
        assert!(normalize_daemon_url("").is_err());
        assert!(normalize_daemon_url("   ").is_err());
        assert!(normalize_daemon_url("localhost:8080").is_err());
        assert!(normalize_daemon_url("ftp://ops.example").is_err());
        assert!(normalize_daemon_url("http://").is_err());
        assert!(normalize_daemon_url("https:///path").is_err());
        assert!(normalize_daemon_url("http://ops.example:0").is_err());
        assert!(normalize_daemon_url("http://ops.example:99999").is_err());
        assert!(normalize_daemon_url("http://ops.example:abc").is_err());
        assert!(normalize_daemon_url("http://ops example").is_err());
        assert!(normalize_daemon_url("http://[::1").is_err());
        assert!(normalize_daemon_url("http://::1").is_err());
        assert!(normalize_daemon_url("http://:8080").is_err());
        assert!(normalize_daemon_url("http://127.0.0.1:8080:9090").is_err());
    }

    #[test]
    fn validates_ports_and_stored_values() {
        assert!(validate_daemon_port(0).is_err());
        assert_eq!(validate_daemon_port(8080), Ok(8080));

        assert_eq!(resolve_stored_port(None), DEFAULT_DAEMON_PORT);
        assert_eq!(
            resolve_stored_port(Some(&serde_json::json!(0))),
            DEFAULT_DAEMON_PORT
        );
        assert_eq!(
            resolve_stored_port(Some(&serde_json::json!(70_000))),
            DEFAULT_DAEMON_PORT
        );
        assert_eq!(
            resolve_stored_port(Some(&serde_json::json!(9090))),
            9090
        );

        assert_eq!(resolve_stored_url(None), DEFAULT_DAEMON_URL);
        assert_eq!(
            resolve_stored_url(Some(&serde_json::json!("invalid"))),
            DEFAULT_DAEMON_URL
        );
        assert_eq!(
            resolve_stored_url(Some(&serde_json::json!("https://ops.example/"))),
            "https://ops.example"
        );
    }

    #[test]
    fn normalizes_tokens_and_serializes_connection() {
        assert!(normalize_token("").is_err());
        assert!(normalize_token("   \n\t ").is_err());
        assert_eq!(normalize_token("  secret  ").unwrap(), "secret");

        let json = serde_json::to_value(DaemonConnection {
            daemon_url: DEFAULT_DAEMON_URL.to_string(),
            daemon_port: DEFAULT_DAEMON_PORT,
            has_token: true,
        })
        .unwrap();
        assert_eq!(
            json,
            serde_json::json!({
                "daemonUrl": "http://localhost:8080",
                "daemonPort": 8080,
                "hasToken": true
            })
        );
    }
}
