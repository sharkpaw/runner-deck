(function () {
  const TEXT = {
    "tr": {
      "computer": "Bilgisayar adı",
      "authorize": "Runner’ları paylaş ve yönetime izin ver",
      "consent": "Sunucudaki yöneticiler bu Mac’in runner adlarını, depolarını ve durumlarını görebilir, runner’ları başlatıp durdurabilir.",
      "connections": "Bağlantılar",
      "address": "Panel adresi",
      "remove": "Kaldır",
      "local": "Bu Mac",
      "local_hint": "Runner Deck hesabı olmadan bu Mac’teki runner’ları yönetin. Yeni bir runner için GitHub kaydı gerekir.",
      "starting": "Açılıyor…",
      "https_required": "Adres https:// ile başlamalı.",
      "invalid_url": "Bu adres geçerli değil.",
      "intro": "Giriş yaptığınız sunucu sonraki açılışta doğrudan açılır.",
      "remote": "Runner Deck sunucusu",
      "remote_hint": "Sunucunuzdaki runner’ları, iş geçmişini ve kaynak kullanımını görüntüleyin.",
      "login": "Sunucuya giriş yap",
      "guest": "Giriş yapmadan devam et",
      "register": "Bu Mac’i runner olarak ekle",
      "saved": "Kayıtlı sunucular",
      "failed": "Bağlantı kurulamadı. Panel adresini ve ağ bağlantınızı kontrol edin.",
      "share": "Bu Mac’i sunucuyla eşleştir",
      "linkHelp": "Sunucu panelinde Cihazlar bölümünden tek kullanımlık kod alın. Bu sunucunun yöneticileri Mac’teki runner’ların adlarını, depolarını ve durumlarını görebilir, onları başlatıp durdurabilir.",
      "pairCode": "Eşleştirme kodu",
      "pair": "Eşleştir ve yönetime izin ver",
      "unlink": "Bu Mac’in bağlantısını kes",
      "pair_failed": "Eşleştirme başarısız. Sunucunun Cihazlar özelliğini desteklediğini ve kodun geçerli olduğunu kontrol edin.",
      "keychain_failed": "Anahtar Zinciri erişimine izin verin ve yeni kod oluşturun."
    },
    "en": {
      "computer": "Computer name",
      "authorize": "Share runners and allow management",
      "consent": "Server administrators can see runner names, repositories and status on this Mac and start or stop runners.",
      "connections": "Connections",
      "address": "Panel address",
      "remove": "Remove",
      "local": "This Mac",
      "local_hint": "Manage local runners without a Runner Deck account. Adding a runner requires GitHub registration.",
      "starting": "Opening…",
      "https_required": "The address must start with https://.",
      "invalid_url": "This address is not valid.",
      "intro": "Your server panel reopens automatically after sign-in.",
      "remote": "Runner Deck server",
      "remote_hint": "View runners, job history and resource usage on your server.",
      "login": "Sign in to server",
      "guest": "Continue without signing in",
      "register": "Add this Mac as a runner",
      "saved": "Saved servers",
      "failed": "Check the panel address and your connection.",
      "share": "Pair this Mac with a server",
      "linkHelp": "Create a one-time code under Devices on the server. Its administrators can see runner names, repositories and status on this Mac and can start or stop them.",
      "pairCode": "Pairing code",
      "pair": "Pair and allow management",
      "unlink": "Disconnect this Mac",
      "pair_failed": "Check that the server supports Devices and your code is valid.",
      "keychain_failed": "Allow Keychain access and create a new code."
    },
    "de": {
      "computer": "Computername",
      "authorize": "Runner teilen und Verwaltung erlauben",
      "consent": "Serveradministratoren sehen Namen, Repositorys und Status und können Runner starten und stoppen.",
      "connections": "Verbindungen",
      "address": "Panel-Adresse",
      "remove": "Entfernen",
      "local": "Dieser Mac",
      "local_hint": "Runner ohne Konto verwalten. Neue Runner erfordern eine GitHub-Registrierung.",
      "starting": "Wird geöffnet…",
      "https_required": "Die Adresse muss mit https:// beginnen.",
      "invalid_url": "Diese Adresse ist ungültig.",
      "intro": "Nach der Anmeldung öffnet sich Ihr Server beim nächsten Start automatisch.",
      "remote": "Runner Deck Server",
      "remote_hint": "Runner, Jobs und Ressourcen auf dem Server ansehen.",
      "login": "Am Server anmelden",
      "guest": "Ohne Konto fortfahren",
      "register": "Diesen Mac als Runner hinzufügen",
      "saved": "Gespeicherte Server",
      "failed": "Adresse und Netzwerk prüfen.",
      "share": "Diesen Mac koppeln",
      "linkHelp": "Code unter Geräte erstellen. Serveradministratoren können Runner, Repositorys und Status sehen und Runner starten und stoppen.",
      "pairCode": "Code",
      "pair": "Koppeln und Verwaltung erlauben",
      "unlink": "Trennen",
      "pair_failed": "Server und Code prüfen.",
      "keychain_failed": "Schlüsselbundzugriff erlauben."
    },
    "fr": {
      "computer": "Nom de l’ordinateur",
      "authorize": "Partager et autoriser la gestion",
      "consent": "Les administrateurs peuvent voir les noms, dépôts et états des runners et les démarrer et les arrêter.",
      "connections": "Connexions",
      "address": "Adresse du panneau",
      "remove": "Retirer",
      "local": "Ce Mac",
      "local_hint": "Gérez les runners sans compte. Un nouveau runner nécessite une inscription GitHub.",
      "starting": "Ouverture…",
      "https_required": "L'adresse doit commencer par https://.",
      "invalid_url": "Cette adresse n'est pas valide.",
      "intro": "Après connexion, votre serveur se rouvre automatiquement au démarrage.",
      "remote": "Serveur Runner Deck",
      "remote_hint": "Consultez les runners, les tâches et les ressources du serveur.",
      "login": "Se connecter au serveur",
      "guest": "Continuer sans compte",
      "register": "Ajouter ce Mac comme runner",
      "saved": "Serveurs enregistrés",
      "failed": "Vérifiez l’adresse et le réseau.",
      "share": "Associer ce Mac",
      "linkHelp": "Créez un code dans Appareils. Les administrateurs verront vos runners, dépôts et états et pourront démarrer ou arrêter les runners.",
      "pairCode": "Code",
      "pair": "Associer et autoriser la gestion",
      "unlink": "Déconnecter",
      "pair_failed": "Vérifiez le serveur et le code.",
      "keychain_failed": "Autorisez le trousseau."
    },
    "zh": {
      "computer": "电脑名称",
      "authorize": "共享运行器并允许管理",
      "consent": "服务器管理员可查看运行器名称、仓库和状态，并启动和停止运行器。",
      "connections": "连接",
      "address": "面板地址",
      "remove": "移除",
      "local": "这台 Mac",
      "local_hint": "无需帐户即可管理本地运行器。新运行器需要在 GitHub 注册。",
      "starting": "正在打开…",
      "https_required": "地址必须以 https:// 开头。",
      "invalid_url": "此地址无效。",
      "intro": "登录后，下次启动时将自动打开服务器面板。",
      "remote": "Runner Deck 服务器",
      "remote_hint": "查看服务器上的运行器、作业历史和资源使用情况。",
      "login": "登录服务器",
      "guest": "不登录，直接继续",
      "register": "添加这台 Mac 作为运行器",
      "saved": "已保存的服务器",
      "failed": "请检查面板地址和网络。",
      "share": "配对此 Mac",
      "linkHelp": "在服务器设备页面生成配对码。管理员可查看运行器名称、仓库和状态并启动或停止运行器。",
      "pairCode": "配对码",
      "pair": "配对并允许管理",
      "unlink": "断开连接",
      "pair_failed": "检查服务器和配对码。",
      "keychain_failed": "允许访问钥匙串。"
    },
    "ko": {
      "computer": "컴퓨터 이름",
      "authorize": "러너 공유 및 관리 허용",
      "consent": "서버 관리자가 러너 이름, 저장소, 상태를 보고 러너를 시작하고 중지할 수 있습니다.",
      "connections": "연결",
      "address": "패널 주소",
      "remove": "제거",
      "local": "이 Mac",
      "local_hint": "계정 없이 로컬 러너를 관리하세요. 새 러너는 GitHub에 등록해야 합니다.",
      "starting": "여는 중…",
      "https_required": "주소는 https://로 시작해야 합니다.",
      "invalid_url": "올바른 주소가 아닙니다.",
      "intro": "로그인하면 다음 실행 시 서버 패널이 자동으로 열립니다.",
      "remote": "Runner Deck 서버",
      "remote_hint": "러너, 작업 기록 및 리소스 사용량을 확인하세요.",
      "login": "서버에 로그인",
      "guest": "계정 없이 계속",
      "register": "이 Mac을 러너로 추가",
      "saved": "저장된 서버",
      "failed": "주소와 네트워크를 확인하세요.",
      "share": "이 Mac 연결",
      "linkHelp": "기기에서 코드를 생성하세요. 관리자는 러너 이름, 저장소와 상태를 보고 러너를 시작하거나 중지할 수 있습니다.",
      "pairCode": "페어링 코드",
      "pair": "관리 허용 및 연결",
      "unlink": "연결 해제",
      "pair_failed": "서버와 코드를 확인하세요.",
      "keychain_failed": "키체인 접근을 허용하세요."
    },
    "ja": {
      "computer": "コンピュータ名",
      "authorize": "ランナーを共有して管理を許可",
      "consent": "サーバー管理者はランナー名、リポジトリ、状態を確認し、起動と停止ができます。",
      "connections": "接続",
      "address": "パネルのアドレス",
      "remove": "削除",
      "local": "この Mac",
      "local_hint": "アカウントなしでローカルランナーを管理できます。新規ランナーには GitHub 登録が必要です。",
      "starting": "開いています…",
      "https_required": "アドレスは https:// で始めてください。",
      "invalid_url": "このアドレスは無効です。",
      "intro": "ログイン後、次回の起動時にサーバーパネルが自動的に開きます。",
      "remote": "Runner Deck サーバー",
      "remote_hint": "サーバーのランナー、ジョブ履歴、リソース使用量を確認します。",
      "login": "サーバーにログイン",
      "guest": "アカウントなしで続ける",
      "register": "この Mac をランナーとして追加",
      "saved": "保存済みサーバー",
      "failed": "アドレスとネットワークを確認してください。",
      "share": "この Mac をペアリング",
      "linkHelp": "デバイス画面でコードを作成します。管理者はランナー名、リポジトリ、状態を確認し、開始と停止ができます。",
      "pairCode": "コード",
      "pair": "管理を許可",
      "unlink": "切断",
      "pair_failed": "サーバーとコードを確認してください。",
      "keychain_failed": "キーチェーンへのアクセスを許可してください。"
    }
  };
  const lang = (navigator.language || 'en').slice(0, 2);
  const T = TEXT[lang] || TEXT.en;
  document.documentElement.lang = TEXT[lang] ? lang : 'en';
  const invoke = window.__TAURI__.core.invoke;
  const $ = id => document.getElementById(id);
  document.querySelectorAll('[data-t]').forEach(node => { node.textContent = T[node.dataset.t]; });

  function showError(err) {
    $('error').textContent = ['https_required', 'invalid_url', 'pair_failed', 'keychain_failed'].includes(String(err)) ? T[String(err)] : T.failed;
    $('error').hidden = false;
  }

  async function run(button, action) {
    if (button.disabled) return;
    $('error').hidden = true;
    button.disabled = true;
    const label = button.textContent;
    button.textContent = T.starting;
    try { await action(); }
    catch (err) { showError(err); }
    finally { button.disabled = false; button.textContent = label; }
  }

  const connect = id => invoke('open_server', { id });
  let current;
  async function load() {
    const { servers, suggested_url, paired, active } = await invoke('connections');
    current = active;
    $('enroll').hidden = Boolean(paired || !active || !active.startsWith('https://'));
    $('currentHost').textContent = active ? new URL(active).host : '';
    if (!$('url').value) $('url').value = active || suggested_url || servers[0]?.url || '';
    $('hub').value = $('url').value;
    $('pair').hidden = Boolean(paired);
    $('linked').hidden = !paired;
    $('linkHelp').hidden = Boolean(paired);
    $('pairedHost').textContent = paired || '';
    if (paired || location.hash === '#pair') $('link').open = true;
    if (location.hash === '#pair') {
      $('link').scrollIntoView({block:'start'});
      if (!$('enroll').hidden) $('computer').focus();
    }
    $('saved').hidden = !servers.length;
    $('list').replaceChildren();
    for (const server of servers) {
      const li = document.createElement('li');
      const open = document.createElement('button');
      open.className = 'open';
      open.textContent = server.name === server.url ? new URL(server.url).host : server.name;
      open.title = server.url;
      open.onclick = () => run(open, () => connect(server.id));
      const remove = document.createElement('button');
      remove.className = 'remove';
      remove.textContent = T.remove;
      remove.onclick = () => run(remove, async () => {
        await invoke('remove_server', { id: server.id });
        if ($('url').value === server.url) $('url').value = '';
        await load();
      });
      li.append(open, remove);
      $('list').append(li);
    }
  }

  $('enroll').onsubmit = event => {
    event.preventDefault();
    run($('enroll').querySelector('button'), async () => {
      const url = current;
      await invoke('pair_current', {url, name: $('computer').value.trim()});
      const id = await invoke('add_server', {name:'', url});
      await load();
      await connect(id);
    });
  };
  $('link').ontoggle = () => { if ($('link').open) $('hub').value = $('url').value; };
  $('pair').onsubmit = event => {
    event.preventDefault();
    run($('pair').querySelector('button'), async () => {
      const url = $('hub').value.trim();
      const code = $('code').value.trim();
      $('code').value = '';
      await invoke('pair_device', { url, code });
      await invoke('add_server', { name: '', url });
      $('url').value = url;
      await load();
    });
  };
  $('unlink').onclick = () => run($('unlink'), async () => {
    await invoke('unpair_device');
    await load();
    $('link').open = false;
  });
  $('add').onsubmit = event => {
    event.preventDefault();
    run($('add').querySelector('button'), async () => {
      const id = await invoke('add_server', { name: '', url: $('url').value.trim() });
      await load();
      await connect(id);
    });
  };
  $('local').onclick = () => run($('local'), () => invoke('open_local', { add: false }));
  $('register').onclick = () => run($('register'), () => invoke('open_local', { add: true }));
  if (location.hash === '#guest') {
    document.querySelector('main').hidden = true;
    invoke('open_local', {add:false}).catch(err => {
      document.querySelector('main').hidden = false;
      load().catch(showError);
      showError(err);
    });
  } else load().catch(showError);
})();
