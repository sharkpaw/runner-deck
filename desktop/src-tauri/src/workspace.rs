// The combined list belongs to the loopback Manager. Only a small read-only summary
// crosses from the selected server into this page. All edits use the owning Manager.
use crate::{main_window, show_connections, store, AppState};
use serde::{Deserialize, Serialize};
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering::SeqCst};
use std::time::Duration;
use tauri::{AppHandle, Manager as _, Url, Webview, WebviewWindow};

#[derive(Default)]
pub struct Workspace {
    pub after_login: AtomicBool,
    add: AtomicBool,
    generation: AtomicUsize,
}

fn local_url(port: u16) -> Url {
    Url::parse(&format!("http://127.0.0.1:{port}/")).unwrap()
}

pub fn local(app: &AppHandle, add: bool, guest: bool) -> Result<(), String> {
    let state = app.state::<AppState>();
    state.manager.ensure_started()?;
    state.manager.wait_ready()?;
    let target = {
        let mut store = state.store.lock().unwrap();
        if guest {
            store.remember("guest")?;
        }
        local_url(store.port)
    };
    let window = main_window(app)?;
    state.workspace.after_login.store(false, SeqCst);
    state.login_tried.store(false, SeqCst);
    if !guest
        && window
            .url()
            .is_ok_and(|u| u.origin() == target.origin() && u.path() == "/")
    {
        let script = if add {
            "window.rdAdd?.()"
        } else {
            "window.rdRunners?.()"
        };
        window.eval(script).map_err(|e| e.to_string())?;
    } else {
        state.workspace.add.store(add, SeqCst);
        window.navigate(target).map_err(|e| e.to_string())?;
    }
    // Automatic login and guest restoration must respect --hidden.
    Ok(())
}

#[derive(Serialize, Deserialize)]
struct Summary {
    name: String,
    target: String,
    status: String,
    running: bool,
    github_busy: Option<bool>,
    registered_on_github: Option<bool>,
}

#[derive(Deserialize)]
struct Inventory {
    runners: Vec<Summary>,
}

#[derive(Serialize, Deserialize)]
struct Computer {
    id: String,
    name: String,
    online: bool,
    paired: bool,
    runners: Option<Vec<Summary>>,
}

pub fn session(window: &WebviewWindow, endpoint: &Url) -> Option<String> {
    window
        .cookies_for_url(endpoint.clone())
        .ok()?
        .into_iter()
        .find(|c| {
            c.name() == "runner_deck_session"
                && c.domain() == endpoint.host_str()
                && c.path() == Some("/")
        })
        .map(|c| format!("runner_deck_session={}", c.value()))
}

pub fn client() -> ureq::Agent {
    ureq::Agent::config_builder()
        .max_redirects(0)
        .http_status_as_error(false)
        .timeout_global(Some(Duration::from_secs(10)))
        .build()
        .new_agent()
}

fn get<T: serde::de::DeserializeOwned>(
    window: &WebviewWindow,
    server: &Url,
    path: &str,
) -> Result<T, &'static str> {
    let endpoint = server.join(path).map_err(|_| "offline")?;
    let agent = client();
    let session = session(window, &endpoint);
    let mut request = agent
        .get(endpoint.as_str())
        .header("Accept", "application/json");
    if let Some(cookie) = session {
        request = request.header("Cookie", &cookie);
    }
    let mut response = request.call().map_err(|_| "offline")?;
    match response.status().as_u16() {
        200 => response.body_mut().read_json::<T>().map_err(|_| "offline"),
        301..=303 | 307 | 308 | 401 | 403 => Err("login"),
        _ => Err("offline"),
    }
}

// The native rows already cover the current Mac. Runner names may repeat across machines.
fn separate(
    mut devices: Vec<Computer>,
    current: Option<String>,
) -> (Vec<Computer>, Option<String>) {
    let mut name = None;
    devices.retain(|d| {
        if !d.paired {
            return false;
        }
        if Some(&d.id) == current.as_ref() {
            name = Some(d.name.clone());
            return false;
        }
        true
    });
    (devices, name)
}

fn refresh(app: &AppHandle, window: &WebviewWindow, server: &Url, local: &Url) {
    let state = app.state::<AppState>();
    let generation = state.workspace.generation.load(SeqCst);
    let data = match get::<Inventory>(window, server, "/api/runners") {
        Ok(inventory) => {
            let current = state.link.id_for(server);
            let devices = get::<Vec<Computer>>(window, server, "/api/devices");
            let available = devices.is_ok();
            let (others, name) = separate(devices.unwrap_or_default(), current);
            serde_json::json!({"rows":inventory.runners, "devices":others,"name":name,"available":available})
        }
        Err(error) => serde_json::json!({"error":error}),
    };
    if generation == state.workspace.generation.load(SeqCst)
        && state.store.lock().unwrap().startup_server().as_ref() == Some(server)
        && window.url().is_ok_and(|u| u.origin() == local.origin())
    {
        let origin = serde_json::json!(local.origin().ascii_serialization());
        let _ = window.eval(format!(
            "if(location.origin === {origin}) window.rdInventory?.({data})"
        ));
    }
}

// Navigation intents can select a view, never supply a destination URL or an API operation.
pub fn navigation(app: &AppHandle, url: &Url) -> bool {
    let Some(action) = url.path().strip_prefix("/.runner-deck/") else {
        return true;
    };
    let action = action.to_owned();
    let origin = url.origin();
    let app = app.clone();
    std::thread::spawn(move || {
        let Ok(window) = main_window(&app) else {
            return;
        };
        let Ok(current) = window.url() else { return };
        if current.origin() != origin {
            return;
        }
        let state = app.state::<AppState>();
        let (local_target, active) = {
            let store = state.store.lock().unwrap();
            (local_url(store.port), store.startup_server())
        };
        let ours = origin == local_target.origin();
        if !ours && !active.as_ref().is_some_and(|s| s.origin() == origin) {
            return;
        }
        match action.as_str() {
            "connections" => show_connections(&app),
            "pair" if ours => {
                let mut url = crate::connections_url();
                url.set_fragment(Some("pair"));
                let _ = window.navigate(url);
            }
            "guest" if !ours && current.path() == "/login" => {
                if local(&app, false, true).is_err() {
                    show_connections(&app);
                }
            }
            "all" | "add-mac" if !ours => {
                if local(&app, action == "add-mac", false).is_err() {
                    let _ = window.eval("window.rdUnavailable?.()");
                }
            }
            "inventory" if ours && current.path() == "/" => {
                if let Some(server) = active {
                    refresh(&app, &window, &server, &local_target);
                }
            }
            "server" | "add-server" | "devices" | "sessions" if ours => {
                if let Some(mut server) = active {
                    if matches!(action.as_str(), "devices" | "sessions") {
                        server.set_fragment(Some(&action));
                    }
                    state.workspace.after_login.store(false, SeqCst);
                    state.workspace.add.store(action == "add-server", SeqCst);
                    state.resume_tried.store(false, SeqCst);
                    let _ = window.navigate(server);
                }
            }
            _ => {}
        }
    });
    false
}

pub fn loaded(view: &Webview, url: &Url) {
    if view.label() != "main" {
        return;
    }
    let state = view.state::<AppState>();
    state.workspace.generation.fetch_add(1, SeqCst);
    let (local, active) = {
        let store = state.store.lock().unwrap();
        (local_url(store.port), store.startup_server())
    };
    let ours = local.origin() == url.origin();
    let remote = active.as_ref().is_some_and(|s| s.origin() == url.origin());
    if !ours && !remote {
        return;
    }
    if url.path() == "/login" {
        if ours {
            if !state.login_tried.swap(true, SeqCst) {
                let script = store::login_script(&state.store.lock().unwrap().password);
                let _ = view.eval(format!(
                    "if (location.origin === '{}' && location.pathname === '/login') {script}",
                    local.origin().ascii_serialization()
                ));
            }
            return;
        }
        crate::resume_session(view.app_handle(), url);
    } else {
        if ours {
            state.login_tried.store(false, SeqCst);
        }
        if remote {
            state.resume_tried.store(false, SeqCst);
        }
    }
    let panel = url.path() == "/";
    let options = serde_json::json!({
        "local": ours,
        "paired": ours && active.as_ref().is_some_and(|s| state.link.id_for(s).is_some()),
        "host": active.and_then(|s| s.host_str().map(str::to_owned)),
        "add": panel && state.workspace.add.swap(false, SeqCst),
        "overview": remote && panel && state.workspace.after_login.swap(false, SeqCst),
    });
    let _ = view.eval(format!("({})({options})", include_str!("workspace.js")));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn device_identity_survives_renames_and_duplicate_runner_names() {
        let devices:Vec<Computer>=serde_json::from_value(serde_json::json!([
            {"id":"a","name":"Studio","online":true,"paired":true,"runners":[{"name":"ios","target":"org","status":"installed","running":true}]},
            {"id":"b","name":"Laptop","online":false,"paired":true,"runners":[{"name":"ios","target":"org","status":"installed","running":false}]},
            {"id":"c","name":"Waiting","online":false,"paired":false,"runners":null}
        ])).unwrap();
        let (others, name) = separate(devices, Some("a".into()));
        assert_eq!(name.as_deref(), Some("Studio"));
        assert_eq!(others.len(), 1);
        assert_eq!(others[0].id, "b");
    }

    #[test]
    fn only_summary_fields_cross_into_the_table() {
        let data: Inventory = serde_json::from_value(serde_json::json!({"runners":[
            {"name":"r", "target":"org", "status":"installed", "running":true, "install_dir":"/private", "labels":["hidden"]}
        ]})).unwrap();
        let visible = serde_json::to_value(data.runners).unwrap();
        assert_eq!(visible[0]["name"], "r");
        assert!(visible[0].get("install_dir").is_none());
        assert!(visible[0].get("labels").is_none());
        assert!(visible[0]["github_busy"].is_null());
    }
}
