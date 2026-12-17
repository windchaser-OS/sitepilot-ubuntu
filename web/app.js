'use strict';
const $ = id => document.getElementById(id);
const el = (tag, text, cls = '') => {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = cls;
  return node;
};
const themeNames = () => ({auto:t('autoTheme'),light:t('lightTheme'),dark:t('darkTheme')});
let appearance = settings.get('sitepilot-theme') || 'auto';
function applyTheme() {
  const themes = themeNames();
  if (!Object.hasOwn(themes, appearance)) appearance = 'auto';
  document.documentElement.dataset.theme = appearance === 'auto'
    ? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : appearance;
  $('theme').querySelector('span').textContent = themes[appearance];
  $('theme').title = themes[appearance] + ' · ' + t('toggleTheme');
  $('theme').setAttribute('aria-label',$('theme').title);
}
applyTheme();
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', applyTheme);
$('theme').onclick = () => {
  const system = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  if (appearance === 'auto') appearance = system === 'light' ? 'dark' : 'light';
  else if (appearance !== system) appearance = system;
  else appearance = 'auto';
  settings.set('sitepilot-theme', appearance);
  applyTheme();
};
$('terminal').onclick = () => $('commands').showModal();
let token = session.get('sitepilot') || '';
let state, editing, pending, timer, busy = false, tab = 'all';

function notify(text) {
  clearTimeout(timer);
  $('notice').textContent = text;
  $('notice').hidden = false;
  timer = setTimeout(() => $('notice').hidden = true, 3600);
}
function logout() {
  probe?.abort();
  opsCenter.clear();
  room.clear();
  pending = editing = state = null;
  tab = 'all';
  $('query').value = '';
  $('notice').hidden = true;
  $('editForm').reset();
  $('quick').reset();
  setMode(false);
  $('quickError').textContent = $('quickStatus').textContent = '';
  token = '';
  session.remove('sitepilot');
  $('key').value = '';
  $('dashboard').hidden = $('tools').hidden = true;
  $('auth').hidden = false;
  $('rows').replaceChildren();
  document.querySelectorAll('dialog').forEach(d => d.close());
  $('key').focus();
}
async function request(change, file, quickName) {
  if (busy) return;
  busy = true;
  const dialog = document.querySelector('dialog[open]');
  const error = dialog === $('editor') ? $('editError') :
    dialog === $('confirm') ? $('confirmError') : quickName ? $('quickError') : $('auth').hidden ? null : $('loginError');
  if (quickName) {
    $('address').disabled = $('pageFile').disabled = true;
    $('quickStatus').textContent = change.Port ? t('busyProxy') : t('busyUpload');
  }
  if (error) error.textContent = '';
  if (change) notify(t('busyApply'));
  document.querySelectorAll('button,.language select').forEach(b => b.disabled = true);
  try {
    let body;
    if (change) {
      body = new FormData();
      body.set('change', JSON.stringify({...change, Revision: state.Revision}));
      if (file) body.set('file', file);
    }
    const res = await fetch('/api', {method: body ? 'POST' : 'GET', body,
      headers:apiHeaders(token)});
    if (!res.ok) {
      const text = await res.text();
      if (res.status === 401) {
        logout();
        $('loginError').textContent = text;
        return;
      }
      throw Error(text);
    }
    state = await res.json();
    session.set('sitepilot', token);
    $('key').value = '';
    $('auth').hidden = true;
    $('dashboard').hidden = $('tools').hidden = false;
    if (change) {
      dialog?.close();
      $('query').value = '';
      tab = 'all';
      $('notice').hidden = true;
      if (quickName) {
        $('quick').reset();
        setMode(false);
        checkSite(state.Sites.find(s => s.Domains.includes(quickName)), quickName,change.Page);
      } else if (change.Action === 'create') checkSite(state.Sites.at(-1));
      else if (change.Action === 'reload') opsCenter.open();
      else notify(change.Action === 'delete' ? t('removed') : t('saved'));
    }
    room.load(true);
    render();
  } catch (e) {
    $('notice').hidden = true;
    const text = e instanceof TypeError ? t('disconnected') : e.message;
    if (error) error.textContent = text;
    else notify(text);
  } finally {
    $('address').disabled = false;
    $('pageFile').disabled = connecting;
    $('quickStatus').textContent = '';
    busy = false;
    document.querySelectorAll('button,.language select').forEach(b => b.disabled = false);
  }
}
let probe;
async function verify(name,page='') {
  probe?.abort();
  const controller = new AbortController();
  probe = controller;
  $('autoCheck').className = '';
  $('autoCheck').textContent = t('checking');
  $('dns').textContent = '';
  try {
    const response = await fetch('/api?verify=' + encodeURIComponent(name)+(page?'&page='+encodeURIComponent(page):''), {
      headers:apiHeaders(token), signal:controller.signal
    });
    if (response.status === 401 && !controller.signal.aborted) {
      logout();
      $('loginError').textContent = t('expired');
      return;
    }
    if (!response.ok) throw Error(await response.text());
    const result = await response.json();
    if (probe !== controller) return;
    $('autoCheck').textContent = result.Message;
    $('autoCheck').className = result.Match ? 'passed' : 'waiting';
    $('dns').textContent = result.DNS;
  } catch (error) {
    if (!controller.signal.aborted) $('autoCheck').textContent = t('checkFailed');
  }
}
$('check').onclose = () => probe?.abort();
function checkSite(site, name = site.Domains[0],page='') {
  room.receipt(site);
  const path=page.split('/').map(v=>encodeURIComponent(v).replace(/[!'()*]/g,x=>'%'+x.charCodeAt(0).toString(16))).join('/').replace(/(^|\/)index\.html$/,'$1');
  $('siteAddress').textContent = (site.HTTP ? 'http://' : 'https://') + name +
    (site.Port ? ' → 127.0.0.1:' + site.Port : path?'/'+path:'');
  $('retry').onclick = () => verify(name,page);
  verify(name,page);
  $('nextStep').textContent = site.HTTP ? t('tryHTTP') :
    t('tryHTTPS');
  $('checkCmd').textContent = (site.HTTP ? 'curl -H "Host: ' + name + '" http://127.0.0.1/' :
    'curl -i https://' + name + '/')+path;
  $('expected').textContent = site.Port ? t('checkApp') :
    name.endsWith('.test') && site.HTTP ? t('checkDemo') :
    t('checkUpload');
  $('check').showModal();
}
function render() {
  const sites = state.Sites;
  $('edge').textContent = state.Edge ? t('edgeOK') : t('edgeDown');
  $('edge').className = state.Edge ? 'online' : 'offline';
  $('total').textContent = sites.length;
  $('active').textContent = sites.filter(s => s.Enabled).length;
  $('domains').textContent = sites.reduce((n,s) => n + s.Domains.length,0);
  $('proxies').textContent = sites.filter(s => s.Port).length;
  const q = $('query').value.toLowerCase().trim();
  const filtered = sites.filter(s =>
    (tab === 'all' || tab === (s.Port ? 'proxy' : 'static')) &&
    (s.Domains.some(d => d.includes(q)) || (s.Port && String(s.Port).includes(q))));
  $('allCount').textContent = sites.length;
  $('staticCount').textContent = sites.filter(s => !s.Port).length;
  $('proxyCount').textContent = $('proxies').textContent;
  $('heading').textContent = {all:t('allSites'),static:t('staticSite'),proxy:t('proxy')}[tab];
  $('tabs').querySelectorAll('button').forEach(b => {
    b.classList.toggle('selected', tab === b.dataset.tab);
    b.setAttribute('aria-pressed', String(tab === b.dataset.tab));
  });
  $('rows').replaceChildren();
  for (const s of filtered.reverse()) {
    const row = el('div','','row');
    const names = el('div','','names');
    for (const d of s.Domains) {
      const link = el(s.Enabled ? 'a' : 'span', d);
      if (s.Enabled) {
        link.href = (s.HTTP ? 'http://' : 'https://') + d;
        link.target = '_blank';
        link.rel = 'noopener noreferrer';
      }
      names.append(link);
    }
    const mark = document.createElementNS('http://www.w3.org/2000/svg','svg');
    mark.setAttribute('class','icon');
    mark.setAttribute('aria-hidden','true');
    const use = document.createElementNS(mark.namespaceURI,'use');
    use.setAttribute('href',s.Port ? '#i-proxy' : '#i-doc');
    mark.append(use);
    const icon = el('i','',s.Port ? 'siteIcon proxyIcon' : 'siteIcon');
    icon.append(mark);
    const siteName = el('div','','siteName');
    siteName.append(icon, names);
    const service = el('div',s.Port ? t('proxy') : t('staticSite'),'service');
    service.append(el('small',s.Port ? '127.0.0.1:' + s.Port : s.SPA ? t('spaShort') : 'HTML'));
    if (!s.Port) {
      const size=el('button','','sizeLink');
      size.hidden=true;
      size.dataset.site=s.ID;
      size.onclick=()=>room.pages(s);
      service.append(size);
    }
    const protocol = el('span',s.HTTP ? 'HTTP' : 'HTTPS','protocol');
    const status = el('span',s.Enabled ? t('enabled') : t('disabled'),s.Enabled ? 'running' : 'paused');
    const actions = el('div','','buttons');
    const action = (title,fn,cls) => {
      const b = el('button',title,cls);
      b.onclick = fn;
      actions.append(b);
    };
    action(t('edit'),() => edit(s));
    if (s.Enabled && !s.Port) action(t('updateSite'),()=>opsCenter.update(s));
    if (s.Enabled) action(t('verify'),() => checkSite(s));
    action(s.Enabled ? t('disable') : t('enable'),() => confirmSite(s,'toggle'));
    if (s.Previous) action(t('rollback'),() => confirmSite(s,'rollback'));
    action(t('remove'),() => confirmSite(s,'delete'),'danger');
    row.append(siteName,service,protocol,status,actions);
    $('rows').append(row);
  }
  $('empty').hidden = sites.length > 0;
  $('noMatch').hidden = !sites.length || filtered.length > 0;
  $('summary').textContent = t('rowSummary', filtered.length,sites.length,state.Revision);
  room.draw();
}
function edit(s) {
  editing = s;
  $('editForm').reset();
  $('title').textContent = s ? t('editSite') : t('newSite');
  $('names').value = s?.Domains.join(', ') || '';
  $('kind').value = s?.Port ? 'proxy' : 'static';
  $('kind').disabled = !!s;
  $('port').replaceChildren(...(state.Ports || []).map(p => new Option('127.0.0.1:' + p,p)));
  if (s?.Port) $('port').value = s.Port;
  $('proto').value = s?.HTTP ? 'http' : 'https';
  $('spa').checked = !!s?.SPA;
  $('uploadLabel').textContent = s ? t('replaceFile') : t('thirdFile');
  $('editError').textContent = '';
  $('version').textContent = s ? t('updated') + ' · ' + new Date(s.Updated).toLocaleString(lang) : '';
  fields();
  $('editor').showModal();
}
function fields() {
  $('protocolHint').textContent = $('proto').value === 'http' ? t('httpRisk') : t('tlsHint');
  const proxy = $('kind').value === 'proxy';
  $('staticFields').hidden = proxy;
  $('proxyFields').hidden = !proxy;
  $('upload').required = !proxy && !editing;
  $('port').required = proxy;
  room.preview('edit');
}
function confirmSite(s, action) {
  pending = {Action:action, ID:s.ID};
  const remove = action === 'delete';
  const title = remove ? t('removeSite') : action === 'rollback' ? t('revertSite') : s.Enabled ? t('pauseSite') : t('resumeSite');
  $('confirmTitle').textContent = title;
  $('details').textContent = s.Domains.join(', ') + ' · ' + (remove ?
    t('removeInfo') + s.ID :
    action === 'rollback' ? t('rollbackInfo') :
    s.Enabled ? t('pauseInfo') : t('resumeInfo'));
  $('verifyLabel').hidden = !remove;
  $('verify').required = remove;
  $('verify').value = '';
  $('verify').placeholder = s.Domains[0];
  $('confirmError').textContent = '';
  $('proceed').className = remove ? 'warning' : 'primary';
  $('proceed').textContent = title;
  $('confirm').showModal();
}
$('editForm').onsubmit = e => {
  e.preventDefault();
  const proxy = $('kind').value === 'proxy';
  const file = proxy ? undefined : $('upload').files[0];
  if (file?.size > 32*1024*1024) {
    $('editError').textContent = t('badSize');
    return;
  }
  request({Action:editing ? 'edit' : 'create',ID:editing?.ID,Domains:$('names').value,
    Page:room.target('edit',editing?.ID,file),
    HTTP:$('proto').value === 'http',SPA:!proxy && $('spa').checked,Port:proxy ? Number($('port').value) : 0},file);
};
$('confirmForm').onsubmit = e => {
  e.preventDefault();
  if (pending.quick) {
    request(pending.change,pending.file,pending.quick);
    return;
  }
  request({...pending,Domains:$('verify').value.trim()});
};

let connecting = false, discovery;
function setMode(proxy) {
  connecting = proxy;
  discovery?.abort();
  $('staticMode').setAttribute('aria-pressed',String(!proxy));
  $('proxyMode').setAttribute('aria-pressed',String(proxy));
  $('fileLabel').hidden = $('pageFile').disabled = proxy;
  $('appField').hidden = !proxy;
  $('appPort').disabled = !proxy;
  $('appPort').required = proxy;
  $('fileHint').textContent = t('fileHint');
  quickHint();
  room.preview('quick');
  if (proxy) detectApps();
}
async function detectApps() {
  discovery?.abort();
  const controller = new AbortController();
  discovery = controller;
  const sel = $('appPort');
  $('quickError').textContent = '';
  sel.replaceChildren(new Option(t('detecting'),''));
  $('fileHint').textContent = t('scanning');
  try {
    const response = await fetch('/api?applications=1', {
      headers:apiHeaders(token),signal:controller.signal
    });
    if (response.status === 401 && !controller.signal.aborted) {
      logout();
      $('loginError').textContent = t('expired');
      return;
    }
    if (!response.ok) throw Error(await response.text());
    const ports = await response.json();
    if (controller.signal.aborted) return;
    sel.replaceChildren(...ports.map(p => new Option('127.0.0.1:' + p, p)));
    if (ports.length !== 1) {
      sel.prepend(new Option(ports.length ? t('pickApp') : t('noApps'),''));
      sel.value = '';
    }
    $('fileHint').textContent = ports.length ?
      (ports.length === 1 ? t('autoApp') : t('manyApps')) + ' ' + t('publicOnly') :
      t('noAppHint')+' ('+(state.Ports || []).join(', ')+')';
  } catch (e) {
    if (controller.signal.aborted) return;
    sel.replaceChildren(new Option(t('scanError'),''));
    $('fileHint').textContent = t('scanHint');
  }
}
$('staticMode').onclick = () => setMode(false);
$('proxyMode').onclick = () => setMode(true);
$('detect').onclick = detectApps;
function addressInfo() {
  const raw = $('address').value.trim();
  const match = /^(?:(https?):\/\/)?([^\s:/?#@\\,，%]+)\/?$/i.exec(raw);
  if (!match) throw Error(t('rootOnly'));
  let name;
  try { name = new URL('https://' + match[2]).hostname.replace(/\.$/,''); } catch {}
  if (!name || !name.includes('.') || name.length > 253 || !/[a-z]/.test(name.split('.').at(-1)) ||
      !name.split('.').every(p => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(p))) {
    throw Error(t('fullDomain'));
  }
  const protocol = match[1]?.toLowerCase();
  const site = state.Sites.find(s => s.Domains.includes(name));
  if (site && !!site.Port !== connecting) throw Error(t('boundElsewhere'));
  if (site && !site.Enabled) throw Error(t('pausedSite'));
  const http = protocol ? protocol === 'http' : site?.HTTP ?? name.endsWith('.test');
  if (site && http !== site.HTTP) throw Error(t('mismatchScheme'));
  if (name.endsWith('.test') && !http) throw Error(t('testHTTP'));
  return {name,http,site};
}
function quickHint() {
  $('filename').textContent = $('pageFile').files[0]?.name || t('dropFile');
  $('quickError').textContent = '';
  const hint = $('addressHint');
  hint.textContent = t('addressHint');
  $('deploy').textContent = connecting ? t('createProxy') : t('deploy');
  if (!$('address').value.trim()) return;
  try {
    const {name,http,site} = addressInfo();
    hint.textContent = (http ? 'http://' : 'https://') + name + ' · ' +
      (http ? t('httpPlain') : t('tlsAuto'));
    if (site) $('deploy').textContent = connecting ? t('updateProxy') : t('updateSite');
  } catch (err) { hint.textContent = err.message; }
}
$('address').oninput = () => {quickHint();room.redraw('quick');};
$('pageFile').onchange = () => {quickHint();room.preview('quick');};
$('upload').onchange = () => room.preview('edit');
$('quick').onsubmit = e => {
  e.preventDefault();
  try {
    const {name,http,site} = addressInfo();
    const file = connecting ? undefined : $('pageFile').files[0];
    const port = connecting ? Number($('appPort').value) : 0;
    if (connecting && !port) throw Error(t('pickApp'));
    if (!connecting && (!file || !file.size || file.size > 32*1024*1024 || !/\.(html?|zip)$/i.test(file.name)))
      throw Error(t('fileRequired'));
    if (!site && !connecting) {
      request({Action:'create',Domains:name,HTTP:http},file,name);
      return;
    }
    const domains = site?.Domains || [name];
    const page=room.target('quick',site?.ID,file);
    pending = {quick:name,file,change:{Action:site ? 'edit' : 'create',ID:site?.ID,Domains:domains.join(' '),Page:page,
      SPA:!!site?.SPA,HTTP:http,Port:port,AutoProxy:connecting}};
    $('confirmTitle').textContent = connecting ? t('exposeApp') : t('replaceSite');
    $('details').textContent = connecting ?
      t('confirmExpose',domains.join(', '),'http://127.0.0.1:' + port) :
      page?t('confirmPage',file.name,page,domains.join(', ')):t('confirmReplace',file.name,domains.join(', '));
    $('verifyLabel').hidden = true;
    $('verify').required = false;
    $('confirmError').textContent = '';
    $('proceed').className = 'primary';
    $('proceed').textContent = connecting ? t('confirmProxy') : t('confirmUpdate');
    $('confirm').showModal();
  } catch (err) { $('quickError').textContent = err.message; }
};
$('login').onsubmit = e => {
  e.preventDefault();
  token = $('key').value.trim();
  request();
};
$('logout').onclick = logout;
$('refresh').onclick = () => request();
$('help').onclick = () => $('guide').showModal();
$('query').oninput = render;
$('kind').onchange = fields;
$('proto').onchange = fields;
$('demo').onclick = () => {
  edit();
  $('names').value = 'hello.test';
  $('proto').value = 'http';
  const transfer = new DataTransfer();
  transfer.items.add(new File(['<!doctype html><meta charset="utf-8"><h1>SitePilot OK</h1><p>' + t('demoSuccess') + '</p>'], 'index.html', {type:'text/html'}));
  $('upload').files = transfer.files;
  fields();
};
$('first').onclick = $('add').onclick = () => edit();
$('tabs').querySelectorAll('button').forEach(b => b.onclick = () => {tab = b.dataset.tab;render();});
document.querySelectorAll('.close').forEach(b => b.onclick = () => b.closest('dialog').close());
document.querySelectorAll('dialog').forEach(d => d.oncancel = e => {if (busy) e.preventDefault();});
document.addEventListener('sitepilotlanguage',() => {
  applyTheme();
  $('loginError').textContent = '';
  $('notice').hidden = true;
  if (state) {
    render();
    quickHint();
    if (connecting) detectApps();
  }
});
room.init();
opsCenter.init();
if (token) request();
