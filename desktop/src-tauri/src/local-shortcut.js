// Only request the local form. Registration data stays in the local Manager's window.
(() => {
  if (document.getElementById('rdLocalAdd')) return;
  const form = document.getElementById('addForm') || document.getElementById('githubCommandInput');
  const heading = form?.closest('.card')?.querySelector('h2');
  if (!heading) return;
  const labels = {
    tr: 'Bu Mac’e runner ekle', en: 'Add runner on this Mac', de: 'Runner auf diesem Mac hinzufügen',
    fr: 'Ajouter un runner sur ce Mac', zh: '在此 Mac 上添加运行器',
    ko: '이 Mac에 러너 추가', ja: 'この Mac にランナーを追加'
  };
  const button = document.createElement('button');
  button.id = 'rdLocalAdd';
  button.type = 'button';
  button.className = 'btn-neutral';
  button.style.marginInlineStart = '12px';
  button.textContent = labels[document.documentElement.lang.split('-')[0]] || labels.en;
  button.addEventListener('click', () => location.assign('/.runner-deck/open-local-form'));
  heading.append(button);
})();
