//! Only the local application may enroll this computer. The manager receives the
//! device credential over stdin. The remote panel has no Tauri command access.
use crate::{
    store::normalize_url,
    vault::{Keychain, Vault},
    AppState,
};
use serde::{Deserialize, Serialize};
use std::sync::Mutex;
use std::time::Duration;
use tauri::Url;

const ITEM: &str = "fleet-device";
#[derive(Serialize, Deserialize)]
struct Device {
    origin: String,
    token: String,
}

#[derive(Default)]
pub struct Link(Mutex<Option<Device>>);

fn origin(raw: &str) -> Result<String, String> {
    let url = Url::parse(&normalize_url(raw)?).map_err(|_| "invalid_url")?;
    if url.scheme() != "https" || url.path() != "/" {
        return Err("https_required".into());
    }
    Ok(url.origin().ascii_serialization())
}

impl Link {
    pub fn origin(&self) -> Option<String> {
        self.0.lock().unwrap().as_ref().map(|d| d.origin.clone())
    }

    pub fn id_for(&self, server: &Url) -> Option<String> {
        let active = self.0.lock().unwrap();
        let device = active.as_ref()?;
        if device.origin != server.origin().ascii_serialization() {
            return None;
        }
        device.token.split_once('.').map(|(id, _)| id.to_owned())
    }

    pub fn restore(&self, state: &AppState) {
        let file = state.store.lock().unwrap().dir.join("paired");
        if !file.is_file() {
            return;
        }
        let Ok(Some(value)) = Keychain.get(ITEM) else {
            return;
        };
        let Ok(device) = serde_json::from_str::<Device>(&value) else {
            return;
        };
        if origin(&device.origin).is_err() {
            return;
        }
        if state.manager.set_link(&value).is_ok() {
            *self.0.lock().unwrap() = Some(device);
        }
    }
}

// Only a submission from the bundled Connections page can authorize enrollment.
// The selected origin is checked again here, and the one-use code never enters JS.
#[tauri::command(async)]
pub fn pair_current(
    app: tauri::AppHandle,
    state: tauri::State<AppState>,
    url: String,
    name: String,
) -> Result<(), String> {
    let base = origin(&url)?;
    let server = state
        .store
        .lock()
        .unwrap()
        .startup_server()
        .ok_or("pair_failed")?;
    let name = name.trim();
    if server.origin().ascii_serialization() != base
        || name.is_empty()
        || name.len() > 100
        || state.link.origin().is_some()
    {
        return Err("pair_failed".into());
    }
    let window = crate::main_window(&app)?;
    let endpoint = server.join("/api/devices").map_err(|_| "pair_failed")?;
    let cookie = crate::workspace::session(&window, &endpoint).ok_or("pair_failed")?;
    let mut response = crate::workspace::client()
        .post(endpoint.as_str())
        .header("Cookie", &cookie)
        .header("Origin", &base)
        .send_json(serde_json::json!({"name":name}))
        .map_err(|_| "pair_failed")?;
    if response.status().as_u16() != 201 {
        return Err("pair_failed".into());
    }
    #[derive(Deserialize)]
    struct Enrollment {
        pair: String,
    }
    let result: Enrollment = response.body_mut().read_json().map_err(|_| "pair_failed")?;
    pair_device(state, url, result.pair)
}

#[tauri::command(async)]
pub fn pair_device(state: tauri::State<AppState>, url: String, code: String) -> Result<(), String> {
    let base = origin(&url)?;
    let mut active = state.link.0.lock().unwrap();
    if active.is_some() || code.trim().is_empty() {
        return Err("pair_failed".into());
    }
    state.manager.ensure_started()?;
    let client = ureq::Agent::config_builder()
        .http_status_as_error(false)
        .max_redirects(0)
        .timeout_global(Some(Duration::from_secs(15)))
        .build()
        .new_agent();
    let mut response = client
        .post(format!("{base}/api/device-sync"))
        .header("Authorization", &format!("Bearer {}", code.trim()))
        .header("Content-Type", "application/json")
        .send("{}")
        .map_err(|_| "pair_failed")?;
    if !response.status().is_success() {
        return Err("pair_failed".into());
    }
    #[derive(Deserialize)]
    struct Reply {
        device: String,
    }
    let reply: Reply = response.body_mut().read_json().map_err(|_| "pair_failed")?;
    if reply.device.is_empty() || reply.device.len() > 256 {
        return Err("pair_failed".into());
    }
    let device = Device {
        origin: base,
        token: reply.device,
    };
    let value = serde_json::to_string(&device).map_err(|_| "pair_failed")?;
    let dir = state.store.lock().unwrap().dir.clone();
    Keychain.set(ITEM, &value).map_err(|_| "keychain_failed")?;
    std::fs::write(dir.join("paired"), []).map_err(|_| "pair_failed")?;
    state.manager.set_link(&value)?;
    *active = Some(device);
    Ok(())
}

#[tauri::command(async)]
pub fn unpair_device(state: tauri::State<AppState>) -> Result<(), String> {
    let mut active = state.link.0.lock().unwrap();
    let path = state.store.lock().unwrap().dir.join("paired");
    if path.exists() {
        std::fs::remove_file(path).map_err(|_| "pair_failed")?;
    }
    state.manager.set_link("{}")?;
    *active = None;
    Keychain.delete(ITEM).map_err(|_| "keychain_failed".into())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn device_secrets_only_go_to_an_https_origin() {
        assert_eq!(
            origin("https://deck.example.com/").unwrap(),
            "https://deck.example.com"
        );
        for bad in [
            "http://localhost:8000",
            "https://a@example.com",
            "https://example.com/path",
            "https://example.com/?foo=1",
        ] {
            assert!(origin(bad).is_err());
        }
    }
}
