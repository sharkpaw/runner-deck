({local, host, add, overview, macOnly}) => {
  if (document.getElementById('rdBar')) return;
  const words = {
    tr: ['Tümü', 'Bu Mac', 'Sunucu', 'Kurulum yeri', 'Bağlantılar', 'Giriş yapmadan devam et', 'Sunucuya giriş yap', 'Yönet', 'Sunucuya ulaşılamıyor', 'Hedefi değiştirirseniz girdiğiniz bilgiler silinecek. Devam edilsin mi?', 'Mac yöneticisi açılamadı'],
    en: ['All', 'This Mac', 'Server', 'Install on', 'Connections', 'Continue without signing in', 'Sign in to server', 'Manage', 'Server unavailable', 'Switching clears the form. Continue?', 'Local Manager unavailable'],
    fr: ['Tous', 'Ce Mac', 'Serveur', 'Installer sur', 'Connexions', 'Continuer sans se connecter', 'Se connecter au serveur', 'Gérer', 'Serveur indisponible', 'Le formulaire sera effacé. Continuer ?', 'Gestionnaire local indisponible'],
    de: ['Alle', 'Dieser Mac', 'Server', 'Installieren auf', 'Verbindungen', 'Ohne Anmeldung fortfahren', 'Am Server anmelden', 'Verwalten', 'Server nicht erreichbar', 'Formular leeren und wechseln?', 'Lokaler Manager nicht verfügbar'],
    zh: ['全部', '此 Mac', '服务器', '安装位置', '连接', '不登录继续', '登录服务器', '管理', '服务器不可用', '切换将清空表单，继续吗？', '本地管理器不可用'],
    ko: ['전체', '이 Mac', '서버', '설치 위치', '연결', '로그인 없이 계속', '서버 로그인', '관리', '서버에 연결할 수 없습니다', '입력 내용이 지워집니다. 계속할까요?', '로컬 관리자에 연결할 수 없습니다'],
    ja: ['すべて', 'この Mac', 'サーバー', 'インストール先', '接続', 'ログインせずに続ける', 'サーバーにログイン', '管理', 'サーバーに接続できません', '入力内容が消えます。続けますか？', 'ローカル管理画面を開けません']
  };
  const [all, mac, server, install, connections, guest, login, manage, offline, discard, unavailable] =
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
    '#rdBar,.rdOptions,.rdTarget{display:flex;align-items:center;gap:8px;flex-wrap:wrap}',
    '#rdBar{margin:0 0 16px;gap:12px}',
    '.rdOptions{border:1px solid var(--border);border-radius:9px;padding:3px;background:var(--card);gap:2px}',
    '.rdOptions button{border:none;font-size:13px;color:var(--text-2);padding:0 12px;font-weight:500}',
    '.rdOptions button[aria-pressed=true]{color:white;background:var(--accent)}',
    '#rdHost{font-size:12px;color:var(--muted);overflow-wrap:anywhere;flex:1}',
    '.rdSource{display:block;font-size:11px;margin-top:3px;font-weight:500;color:var(--accent)}',
    '.rdTarget{margin:0 0 16px;font-weight:500;font-size:13px}',
    '#rdBar button:focus-visible,.rdTarget button:focus-visible{outline:2px solid var(--accent)}'
  ].join('\n');
  document.head.append(style);
  const bar = el('div');
  bar.id = 'rdBar';
  document.querySelector('.content main').prepend(bar);
  const scopes = el('div', '', 'rdOptions');
  const note = el('span', host || mac);
  note.id = 'rdHost';
  note.setAttribute('role','status');
  bar.append(scopes, note, button(host ? connections : login, () => go('connections')));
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
  const groupButton = (label, active, run) => {
    const b = button(label, run);
    b.setAttribute('aria-pressed', String(active));
    return b;
  };
  const target = el('div', install, 'rdTarget');
  const choices = el('div', '', 'rdOptions');
  target.append(choices);
  form?.closest('.card')?.querySelector('h2')?.after(target);
  choices.append(groupButton(mac, local, () => local ? focusAdd() : ready() && go('add-mac')));
  if (host) choices.append(groupButton(server, !local, () => !local ? focusAdd() : ready() && go('add-server')));
  if (add) focusAdd();
  const annotate = () => {
    for (const cell of body.querySelectorAll('tr[data-name] > td:first-child')) {
      if (!cell.querySelector('.rdSource')) cell.append(el('span', local ? mac : server, 'rdSource'));
    }
  };
  annotate();
  if (local) {
    // The embedded Manager has no user-facing account. Login and pairing belong to Connections.
    document.querySelector('.sidebar-logout')?.remove();
    if (!host) document.querySelectorAll('[data-view="sessions"],[data-view="devices"]').forEach(n => n.remove());
    if (host) {
      for (const name of ['devices','sessions']) {
        const nav = document.querySelector('[data-view="' + name + '"]');
        if (!nav) continue;
        nav.hidden = false;
        nav.removeAttribute('data-view');
        nav.href = '/.runner-deck/' + name;
      }
    }
  }
  if (!host) {
    window.rdScope = () => document.querySelector('[data-view="runners"]')?.click();
    scopes.append(groupButton(mac, true, window.rdScope));
    note.textContent = '';
    new MutationObserver(annotate).observe(body, {childList:true});
    return;
  }

  const allBtn = groupButton(all, local, () => local ? window.rdScope('all') : ready() && go('all'));
  const macBtn = groupButton(mac, false, () => local ? window.rdScope('mac') : ready() && go('mac'));
  const serverBtn = groupButton(server, !local, () => local ? ready() && go('server') : document.querySelector('[data-view="runners"]')?.click());
  scopes.append(allBtn, macBtn, serverBtn);
  if (!local) {
    new MutationObserver(annotate).observe(body, {childList:true});
    if (overview) go('all');
    return;
  }

  // Keep remote rows outside the local Manager's event delegation and name checks.
  const remote = el('tbody');
  remote.id = 'rdServerRows';
  body.after(remote);
  let result = null;
  let combined = true;
  const translated = key => window.__I18N?.[key] || key;
  function render() {
    const fragment = document.createDocumentFragment();
    note.textContent = host;
    if (combined && result?.error) note.textContent += ' · ' + (result.error === 'login' ? login : offline);
    if (combined && result?.rows) {
      const count = body.querySelectorAll('tr[data-name]').length;
      note.textContent += '   ·   ' + mac + ' (' + count + ')   ·   ' + server + ' (' + result.rows.length + ')';
    }
    const rows = combined ? result?.rows || [] : [];
    for (const r of rows) {
      const tr = el('tr');
      Object.assign(tr.dataset, {name:r.name, target:r.target, status:r.status, running:r.running ? '1' : '0'});
      const name = el('td', r.name);
      name.append(el('span', server, 'rdSource'));
      const status = el('td', '', 'col-status');
      const state = ['installed','new','missing','unknown'].includes(r.status) ? r.status : 'unknown';
      status.append(el('span', translated('status.' + state), 'badge ' + state));
      if (r.running) status.append(el('span', translated('badge.running'), 'badge running'));
      if (r.github_busy) status.append(el('span', translated('badge.busy'), 'badge busy'));
      const reg = r.registered_on_github == null ? '—' : translated(r.registered_on_github ? 'github.yes' : 'github.no');
      const actions = el('td', '', 'col-actions');
      actions.append(button(manage, () => ready() && go('server')));
      tr.append(name, el('td', r.target), status, el('td', reg), el('td', '—', 'path'), actions);
      fragment.append(tr);
    }
    remote.replaceChildren(fragment);
    const empty = body.querySelector('tr:not([data-name]):not(#noMatchRow)');
    if (empty) empty.hidden = rows.length > 0;
    window.applyFilter?.();
  }
  window.rdInventory = data => { result = data; render(); };
  window.rdScope = scope => {
    document.querySelector('[data-view="runners"]')?.click();
    combined = scope === 'all';
    allBtn.setAttribute('aria-pressed', String(combined));
    macBtn.setAttribute('aria-pressed', String(!combined));
    render();
    if (combined) go('inventory');
  };
  new MutationObserver(() => {
    annotate();
    render();
    if (combined) go('inventory');
  }).observe(body, {childList:true});
  if (macOnly) window.rdScope('mac');
  else go('inventory');
}
