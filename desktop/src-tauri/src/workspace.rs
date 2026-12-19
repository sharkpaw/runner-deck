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
    mac_only: AtomicBool,
    generation: AtomicUsize,
}

fn local_url(port: u16) -> Url {
    Url::parse(&format!("http://127.0.0.1:{port}/")).unwrap()
}

pub fn local(app: &AppHandle, add: bool, guest: bool, mac_only: bool) -> Result<(), String> {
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
            "window.rdScope?.('mac')"
        };
        window.eval(script).map_err(|e| e.to_string())?;
    } else {
        state.workspace.mac_only.store(mac_only, SeqCst);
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

fn list(window: &WebviewWindow, server: &Url) -> Result<Vec<Summary>, &'static str> {
    let endpoint = server.join("/api/runners").map_err(|_| "offline")?;
    // Use the app's own session only on the exact selected host. No redirects or
    // cookie forwarding to the local Manager, and no credentials in the JS payload.
    let session = window
        .cookies_for_url(endpoint.clone())
        .map_err(|_| "offline")?
        .into_iter()
        .find(|c| {
            c.name() == "runner_deck_session"
                && c.domain() == endpoint.host_str()
                && c.path() == Some("/")
        });
    let agent = ureq::Agent::config_builder()
        .max_redirects(0)
        .http_status_as_error(false)
        .timeout_global(Some(Duration::from_secs(10)))
        .build()
        .new_agent();
    let mut request = agent
        .get(endpoint.as_str())
        .header("Accept", "application/json");
    if let Some(cookie) = session {
        request = request.header("Cookie", &format!("runner_deck_session={}", cookie.value()));
    }
    let mut response = request.call().map_err(|_| "offline")?;
    match response.status().as_u16() {
        200 => response
            .body_mut()
            .read_json::<Inventory>()
            .map(|data| data.runners)
            .map_err(|_| "offline"),
        301..=303 | 307 | 308 | 401 | 403 => Err("login"),
        _ => Err("offline"),
    }
}

fn refresh(app: &AppHandle, window: &WebviewWindow, server: &Url, local: &Url) {
    let state = app.state::<AppState>();
    let generation = state.workspace.generation.load(SeqCst);
    let data = match list(window, server) {
        Ok(rows) => serde_json::json!({"rows":rows}),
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
            "guest" if !ours && current.path() == "/login" => {
                if local(&app, false, true, true).is_err() {
                    show_connections(&app);
                }
            }
            "all" | "mac" | "add-mac" if !ours => {
                if local(&app, action == "add-mac", false, action == "mac").is_err() {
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
        "macOnly": ours && panel && state.workspace.mac_only.swap(false, SeqCst),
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
