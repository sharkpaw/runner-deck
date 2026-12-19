({local, host, add, overview, paired}) => {
  if (document.getElementById('rdBar')) return;
  const words = {
    tr: ['Runner’lar', 'Bu Mac', 'Bu Mac’i bağla', 'Kurulum yeri', 'Bağlantılar', 'Giriş yapmadan devam et', 'Sunucuya giriş yap', 'Yönet', 'Sunucuya ulaşılamıyor', 'Hedefi değiştirirseniz girdiğiniz bilgiler silinecek. Devam edilsin mi?', 'Mac yöneticisi açılamadı'],
    en: ['Runners', 'This Mac', 'Link this Mac', 'Install on', 'Connections', 'Continue without signing in', 'Sign in to server', 'Manage', 'Server unavailable', 'Switching clears the form. Continue?', 'Local Manager unavailable'],
    fr: ['Runners', 'Ce Mac', 'Associer ce Mac', 'Installer sur', 'Connexions', 'Continuer sans se connecter', 'Se connecter au serveur', 'Gérer', 'Serveur indisponible', 'Le formulaire sera effacé. Continuer ?', 'Gestionnaire local indisponible'],
    de: ['Runner', 'Dieser Mac', 'Diesen Mac verbinden', 'Installieren auf', 'Verbindungen', 'Ohne Anmeldung fortfahren', 'Am Server anmelden', 'Verwalten', 'Server nicht erreichbar', 'Formular leeren und wechseln?', 'Lokaler Manager nicht verfügbar'],
    zh: ['运行器', '此 Mac', '连接此 Mac', '安装位置', '连接', '不登录继续', '登录服务器', '管理', '服务器不可用', '切换将清空表单，继续吗？', '本地管理器不可用'],
    ko: ['러너', '이 Mac', '이 Mac 연결', '설치 위치', '연결', '로그인 없이 계속', '서버 로그인', '관리', '서버에 연결할 수 없습니다', '입력 내용이 지워집니다. 계속할까요?', '로컬 관리자에 연결할 수 없습니다'],
    ja: ['ランナー', 'この Mac', 'この Mac を接続', 'インストール先', '接続', 'ログインせずに続ける', 'サーバーにログイン', '管理', 'サーバーに接続できません', '入力内容が消えます。続けますか？', 'ローカル管理画面を開けません']
  };
  const [runners, mac, link, install, connections, guest, login, manage, offline, discard, unavailable] =
    words[document.documentElement.lang.split('-')[0]] || words.en;
  const el = (tag, text, cls) => {
    const node = document.createElement(tag);
    if (text) node.textContent = text;
    if (cls) node.className = cls;
    return node;
  };
  const go = action => location.assign('/.runner-deck/' + action);
  const button = (text, run, cls = 'btn-neutral') => {
    const node = el('button', text, cls);
    node.type = 'button';
    node.onclick = run;
    return node;
  };
  const loginForm = document.querySelector('form[action="/login"]');
  if (loginForm && !local) {
    const skip = button(guest, () => go('guest'));
    skip.id = 'rdBar';
    skip.style.cssText = 'display:block;width:100%;height:38px;margin-top:14px';
    loginForm.append(skip);
    return;
  }
  const body = document.getElementById('runnerRowsBody');
  if (!body) return;
  const style = el('style');
  style.textContent = [
    '#rdBar,.rdTarget{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin:0 0 14px}',
    '#rdHost{font-size:12px;color:var(--muted);overflow-wrap:anywhere;flex:1}',
    '.rdTarget{font-size:13px;font-weight:500}',
    '.rdTarget select{max-width:100%;width:auto;padding:4px 8px;font-size:13px}'
  ].join('\n');
  document.head.append(style);
  const bar = el('div');
  bar.id = 'rdBar';
  document.querySelector('.content main').prepend(bar);
  const note = el('span', '');
  note.id = 'rdHost';
  note.setAttribute('role','status');
  bar.append(note);
  if (local && host && !paired) bar.append(button(link, () => ready() && go('pair')));
  if (!local) bar.append(button('← ' + runners, () => ready() && go('all')));
  bar.append(button(host ? connections : login, () => ready() && go('connections')));
  const form = document.getElementById('addForm');
  const command = document.getElementById('githubCommandInput');
  const ready = () => {
    if (!form) return true;
    const filled = command?.value || [...form.querySelectorAll('input:not([type=hidden])')].some(i => i.value !== i.defaultValue);
    return !filled || window.confirm(discard);
  };
  const focusAdd = () => {
    document.querySelector('[data-view="runners"]')?.click();
    requestAnimationFrame(() => {
      command?.closest('.card').scrollIntoView({block:'start'});
      command?.focus({preventScroll:true});
    });
  };
  window.rdAdd = focusAdd;
  window.rdUnavailable = () => { note.textContent = unavailable; };
  // A single list. Only the registration form needs a destination.
  const choices = el('select', '', 'lang-select');
  const here = el('option', mac);
  here.value = 'local';
  choices.append(here);
  if (host) {
    const target = el('label', install, 'rdTarget');
    const there = el('option', host);
    there.value = 'remote';
    choices.append(there);
    choices.value = local ? 'local' : 'remote';
    choices.onchange = () => {
      choices.value = local ? 'local' : 'remote';
      if (ready()) go(local ? 'add-server' : 'add-mac');
    };
    target.append(choices);
    form?.closest('.card')?.querySelector('h2')?.after(target);
  }
  if (add) focusAdd();
  window.rdRunners = () => document.querySelector('[data-view="runners"]')?.click();
  if (!local) {
    if (overview) go('all');
    return;
  }

  document.querySelector('.sidebar-logout')?.remove();
  for (const key of ['devices','sessions']) {
    const nav = document.querySelector('[data-view="' + key + '"]');
    if (!nav) continue;
    if (!host) { nav.remove(); continue; }
    nav.removeAttribute('data-view');
    nav.href = '/.runner-deck/' + key;
  }
  let deviceName = '';
  const annotate = () => {
    for (const tr of body.querySelectorAll('tr[data-name]')) {
      tr.dataset.machine = [deviceName, mac].join(' ');
      const cell = tr.cells[0];
      cell.querySelectorAll('.machine-tag').forEach(tag => tag.remove());
      if (deviceName) cell.append(el('span', deviceName, 'machine-tag'));
      cell.append(el('span', mac, 'machine-tag here'));
    }
  };
  annotate();
  new MutationObserver(() => {
    annotate();
    if (host) go('inventory');
    window.applyFilter?.();
  }).observe(body, {childList:true});
  if (!host) return;
  window.rdInventory = data => {
    note.textContent = data.error ? (data.error === 'login' ? login : offline) : '';
    if (data.name) {
      deviceName = data.name;
      here.textContent = deviceName + ' · ' + mac;
      annotate();
    }
    const hosts = [{name:host, online:true, paired:true, runners:data.rows || []}, ...(data.devices || [])];
    window.rdRenderInventory(hosts, d => button(manage, () => ready() && go(d.id ? 'devices' : 'server')));
    if (data.error === 'login') note.replaceChildren(button(login, () => ready() && go('server')));
    if (!data.error && !data.available && paired) note.textContent = window.__I18N?.['fleet.failed'] || offline;
  };
  go('inventory');
}
