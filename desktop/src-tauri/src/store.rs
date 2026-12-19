use serde::{Deserialize, Serialize};
use std::fs;
use std::net::TcpListener;
use std::path::{Path, PathBuf};
use std::sync::Arc;

use crate::vault::Vault;

const DEFAULT_PORT: u16 = 18484;

fn token_key(server_id: &str) -> String {
    format!("server-{server_id}")
}

#[derive(Clone, Serialize, Deserialize)]
pub struct Server {
    pub id: String,
    pub name: String,
    pub url: String,
    /// Whether the credential store holds a session, so listing servers needs no Keychain access.
    #[serde(default)]
    pub signed_in: bool,
    /// Only where the credential store refused it, or in a file from before it was used.
    #[serde(default, skip_serializing)]
    refresh_token: Option<String>,
}

#[derive(Serialize, Deserialize)]
pub struct Store {
    #[serde(skip)]
    pub dir: PathBuf,
    // Ephemeral local credential. The manager is started with a fresh one on every launch.
    #[serde(skip)]
    pub password: String,
    #[serde(skip)]
    vault: Option<Arc<dyn Vault>>,
    #[serde(default = "free_port_or_default")]
    pub port: u16,
    #[serde(default)]
    pub servers: Vec<Server>,
    #[serde(default = "default_last")]
    pub last: String,
}

fn default_last() -> String {
    "connections".to_string()
}

fn random_hex(bytes: usize) -> Result<String, String> {
    let mut buf = vec![0u8; bytes];
    getrandom::fill(&mut buf).map_err(|e| e.to_string())?;
    Ok(buf.iter().map(|b| format!("{b:02x}")).collect())
}

fn port_free(port: u16) -> bool {
    TcpListener::bind(("127.0.0.1", port)).is_ok()
}

fn free_port_or_default() -> u16 {
    free_port().unwrap_or(DEFAULT_PORT)
}

fn free_port() -> Result<u16, String> {
    if port_free(DEFAULT_PORT) {
        return Ok(DEFAULT_PORT);
    }
    let listener = TcpListener::bind(("127.0.0.1", 0)).map_err(|e| e.to_string())?;
    Ok(listener.local_addr().map_err(|e| e.to_string())?.port())
}

fn data_dir() -> Result<PathBuf, String> {
    // A development build can run beside an installed app, whose data it must not touch.
    if cfg!(debug_assertions) {
        if let Some(dir) = std::env::var_os("RUNNER_DECK_DEV_DIR") {
            return Ok(PathBuf::from(dir));
        }
    }
    let home = std::env::var_os("HOME")
        .or_else(|| std::env::var_os("USERPROFILE"))
        .ok_or_else(|| "cannot find the home directory".to_string())?;
    // Not Application Support: its space breaks build tools running inside the runners' work directories.
    Ok(PathBuf::from(home).join(".runner-deck"))
}

/// Panels are opened in a window that holds a session, so a plain http address is only acceptable
/// on this machine, where nothing crosses a network.
pub fn normalize_url(raw: &str) -> Result<String, String> {
    let url = tauri::Url::parse(raw.trim()).map_err(|_| "invalid_url".to_string())?;
    let local = matches!(url.host_str(), Some("localhost") | Some("127.0.0.1"));
    if url.scheme() != "https" && !(url.scheme() == "http" && local) {
        return Err("https_required".to_string());
    }
    if url.host_str().is_none() || !url.username().is_empty() || url.password().is_some() || url.query().is_some() || url.fragment().is_some() {
        return Err("invalid_url".to_string());
    }
    Ok(url.to_string())
}

/// Fills in and submits the local Manager's login form.
pub fn login_script(password: &str) -> String {
    let password = serde_json::to_string(password).expect("a string serializes");
    format!(
        "(function(){{var u=document.getElementById('loginUser'),p=document.getElementById('loginPass');\
         if(!u||!p)return;u.value='admin';p.value={password};p.form.submit();}})()"
    )
}

impl Store {
    pub fn load(vault: Arc<dyn Vault>) -> Result<Self, String> {
        Self::load_from(data_dir()?, vault)
    }

    fn load_from(dir: PathBuf, vault: Arc<dyn Vault>) -> Result<Self, String> {
        fs::create_dir_all(dir.join("config")).map_err(|e| e.to_string())?;
        fs::create_dir_all(dir.join("runners")).map_err(|e| e.to_string())?;
        let mut store = Self::read_file(&dir)?;
        // 0.2.1 left "local" in place even after opening a server. Only migrate an unambiguous choice.
        if store.last == "local" {
            store.last = match store.servers.as_slice() {
                [server] => server.id.clone(),
                _ => default_last(),
            };
        }
        store.dir = dir;
        store.vault = Some(vault);
        store.settle_password()?;
        store.settle_tokens();
        store.write_config()?;
        store.save()?;
        Ok(store)
    }

    fn read_file(dir: &Path) -> Result<Self, String> {
        let path = dir.join("desktop.json");
        match fs::read(&path) {
            Ok(raw) => serde_json::from_slice(&raw).map_err(|e| format!("{}: {e}", path.display())),
            Err(_) => Ok(Store {
                dir: dir.to_path_buf(),
                password: String::new(),
                vault: None,
                port: free_port()?,
                servers: vec![],
                last: default_last(),
            }),
        }
    }

    fn vault(&self) -> &dyn Vault {
        self.vault.as_deref().expect("set by load")
    }

    fn settle_password(&mut self) -> Result<(), String> {
        if self.password.is_empty() {
            self.password = random_hex(24)?;
        }
        Ok(())
    }

    fn settle_tokens(&mut self) {
        let vault = self.vault.clone().expect("set by load");
        for server in &mut self.servers {
            if let Some(token) = server.refresh_token.clone() {
                server.signed_in = true;
                if vault.set(&token_key(&server.id), &token).is_ok() {
                    server.refresh_token = None;
                }
            }
        }
    }

    fn write_config(&self) -> Result<(), String> {
        let path = self.dir.join("config").join("config.yaml");
        if path.exists() {
            return Ok(());
        }
        let base = self.dir.join("runners");
        let body = format!("runners:\n  base_path: {}\n  items: []\n", serde_json::to_string(&base).map_err(|e| e.to_string())?);
        fs::write(path, body).map_err(|e| e.to_string())
    }

    pub fn save(&self) -> Result<(), String> {
        let path = self.dir.join("desktop.json");
        let body = serde_json::to_vec_pretty(self).map_err(|e| e.to_string())?;
        fs::write(&path, body).map_err(|e| e.to_string())?;
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(&path, fs::Permissions::from_mode(0o600)).map_err(|e| e.to_string())?;
        }
        Ok(())
    }

    pub fn startup_server(&self) -> Option<tauri::Url> {
        let server = self.servers.iter().find(|s| s.id == self.last)?;
        tauri::Url::parse(&normalize_url(&server.url).ok()?).ok()
    }

    pub fn remember(&mut self, id: &str) -> Result<(), String> {
        if !matches!(id, "connections" | "guest") && !self.servers.iter().any(|s| s.id == id) {
            return Err("unknown server".into());
        }
        self.last = id.to_owned();
        self.save()
    }

    pub fn add_server(&mut self, name: &str, url: &str) -> Result<Server, String> {
        let url = normalize_url(url)?;
        let name = name.trim();
        if let Some(existing) = self.servers.iter().find(|s| s.url == url) {
            return Ok(existing.clone());
        }
        let server = Server {
            id: random_hex(8)?,
            name: if name.is_empty() { url.clone() } else { name.to_string() },
            url,
            signed_in: false,
            refresh_token: None,
        };
        self.servers.push(server.clone());
        self.save()?;
        Ok(server)
    }

    /// The saved session of a server. Declining the Keychain prompt reads as having none.
    pub fn refresh_token(&self, id: &str) -> Option<String> {
        let server = self.servers.iter().find(|s| s.id == id)?;
        if server.refresh_token.is_some() {
            return server.refresh_token.clone();
        }
        if !server.signed_in {
            return None;
        }
        self.vault().get(&token_key(id)).ok().flatten()
    }

    pub fn set_refresh_token(&mut self, id: &str, token: Option<String>) -> Result<(), String> {
        let vault = self.vault.clone().expect("set by load");
        let Some(server) = self.servers.iter_mut().find(|s| s.id == id) else { return Ok(()) };
        server.signed_in = token.is_some();
        server.refresh_token = match &token {
            Some(value) => vault.set(&token_key(id), value).err().map(|_| value.clone()),
            None => {
                let _ = vault.delete(&token_key(id));
                None
            }
        };
        self.save()
    }

    pub fn remove_server(&mut self, id: &str) -> Result<(), String> {
        let _ = self.vault().delete(&token_key(id));
        self.servers.retain(|s| s.id != id);
        if self.last == id {
            self.last = default_last();
        }
        self.save()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_https_leaves_this_machine() {
        assert!(normalize_url("https://user@deck.example.com").is_err());
        assert!(normalize_url("https://deck.example.com/?code=1").is_err());
        assert!(normalize_url("https://deck.example.com").is_ok());
        assert!(normalize_url("http://127.0.0.1:8080").is_ok());
        assert_eq!(normalize_url("http://deck.example.com").unwrap_err(), "https_required");
        assert_eq!(normalize_url("file:///etc/passwd").unwrap_err(), "https_required");
        assert_eq!(normalize_url("deck").unwrap_err(), "invalid_url");
    }

    use crate::vault::testing::{Broken, Memory};

    fn temp_dir(name: &str) -> PathBuf {
        let dir = std::env::temp_dir().join(format!("rd-store-{name}-{}", std::process::id()));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir).unwrap();
        dir
    }

    fn file_text(dir: &Path) -> String {
        fs::read_to_string(dir.join("desktop.json")).unwrap()
    }

    #[test]
    fn restores_the_selected_panel_even_with_cookie_only_login() {
        let dir = temp_dir("restore");
        let load = || Store::load_from(dir.clone(), Arc::new(Memory::default())).unwrap();
        let mut store = load();
        let first = store.add_server("", "https://one.example").unwrap();
        assert!(load().startup_server().is_none());
        store.last = "local".into();
        store.save().unwrap();
        let mut store = load();
        assert_eq!(store.startup_server().unwrap().as_str(), first.url);
        let second = store.add_server("", "https://two.example").unwrap();
        store.remember(&second.id).unwrap();
        assert_eq!(load().startup_server().unwrap().as_str(), second.url);
        store.remove_server(&second.id).unwrap();
        assert!(load().startup_server().is_none());
        store.remember(&first.id).unwrap();
        store.remember("guest").unwrap();
        let restored = load();
        assert_eq!(restored.last, "guest");
        assert!(restored.startup_server().is_none());
        assert_eq!(restored.servers.len(), 1);
        store.remember("connections").unwrap();
        assert!(load().startup_server().is_none());
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn server_sessions_stay_out_of_the_file() {
        let dir = temp_dir("new");
        let vault = Arc::new(Memory::default());
        let mut store = Store::load_from(dir.clone(), vault.clone()).unwrap();
        assert!(!store.password.is_empty());
        let id = store.add_server("s", "https://deck.example.com").unwrap().id;
        assert_eq!(store.add_server("alias", "https://deck.example.com/").unwrap().id, id);
        assert_eq!(store.servers.len(), 1);
        store.set_refresh_token(&id, Some("refresh-secret".to_string())).unwrap();

        let text = file_text(&dir);
        assert!(!text.contains("refresh-secret"), "{text}");
        assert!(text.contains("\"signed_in\": true"), "{text}");
        assert_eq!(store.refresh_token(&id).as_deref(), Some("refresh-secret"));

        let again = Store::load_from(dir.clone(), vault.clone()).unwrap();
        assert_ne!(again.password, store.password);
        assert!(!file_text(&dir).contains("password"));
        assert_eq!(again.refresh_token(&id).as_deref(), Some("refresh-secret"));

        store.set_refresh_token(&id, None).unwrap();
        assert_eq!(store.refresh_token(&id), None);
        store.set_refresh_token(&id, Some("again".to_string())).unwrap();
        store.remove_server(&id).unwrap();
        assert_eq!(vault.get(&token_key(&id)).unwrap(), None);
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn starting_the_app_never_touches_the_vault() {
        // Broken stands in for a Keychain that would prompt: load must not need it.
        let dir = temp_dir("start");
        fs::write(dir.join("desktop.json"), r#"{"port":18555,"servers":[{"id":"a","name":"n","url":"https://x/","signed_in":true}]}"#).unwrap();
        let store = Store::load_from(dir.clone(), Arc::new(Broken)).unwrap();
        assert!(!store.password.is_empty());
        assert_eq!(store.refresh_token("a"), None);
        assert!(store.servers[0].signed_in);
        let again = Store::load_from(dir.clone(), Arc::new(Broken)).unwrap();
        assert_ne!(again.password, store.password);
        assert!(!file_text(&dir).contains("password"));
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn an_old_token_moves_into_the_vault() {
        let dir = temp_dir("old");
        fs::write(
            dir.join("desktop.json"),
            r#"{"password":"old-password","port":18555,"last":"a","servers":[{"id":"a","name":"n","url":"https://x/","refresh_token":"old-token"}]}"#,
        )
        .unwrap();
        let vault = Arc::new(Memory::default());
        let store = Store::load_from(dir.clone(), vault.clone()).unwrap();
        assert!(!file_text(&dir).contains("password"));
        assert_eq!(store.refresh_token("a").as_deref(), Some("old-token"));
        assert!(!file_text(&dir).contains("old-token"));
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn a_refusing_vault_keeps_new_tokens_in_memory_only() {
        let dir = temp_dir("refuse");
        fs::write(
            dir.join("desktop.json"),
            r#"{"port":18555,"servers":[{"id":"a","name":"n","url":"https://x/","refresh_token":"old-token"}]}"#,
        )
        .unwrap();
        let mut store = Store::load_from(dir.clone(), Arc::new(Broken)).unwrap();
        assert_eq!(store.refresh_token("a").as_deref(), Some("old-token"));
        store.set_refresh_token("a", Some("newer".to_string())).unwrap();
        assert_eq!(store.refresh_token("a").as_deref(), Some("newer"));
        assert!(!file_text(&dir).contains("newer"));
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn login_script_escapes_the_password() {
        assert!(login_script("a\"b").contains(r#"p.value="a\"b""#));
    }
}
