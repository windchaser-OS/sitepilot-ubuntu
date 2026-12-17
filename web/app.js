'use strict';
const $ = id => document.getElementById(id);
const el = (tag, text, cls = '') => {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = cls;
  return node;
};
const themes = {auto:'跟随系统',light:'浅色外观',dark:'深色外观'};
let appearance = localStorage.getItem('sitepilot-theme') || 'auto';
function applyTheme() {
  if (!Object.hasOwn(themes, appearance)) appearance = 'auto';
  document.documentElement.dataset.theme = appearance === 'auto'
    ? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : appearance;
  $('theme').querySelector('span').textContent = themes[appearance];
  $('theme').title = '当前' + themes[appearance] + '，点击切换外观';
  $('theme').setAttribute('aria-label',$('theme').title);
}
applyTheme();
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', applyTheme);
$('theme').onclick = () => {
  const system = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  if (appearance === 'auto') appearance = system === 'light' ? 'dark' : 'light';
  else if (appearance !== system) appearance = system;
  else appearance = 'auto';
  localStorage.setItem('sitepilot-theme', appearance);
  applyTheme();
};
$('terminal').onclick = () => $('commands').showModal();
let token = sessionStorage.getItem('sitepilot') || '';
let state, editing, pending, timer, busy = false, tab = 'all';

function notify(text) {
  clearTimeout(timer);
  $('notice').textContent = text;
  $('notice').hidden = false;
  timer = setTimeout(() => $('notice').hidden = true, 3600);
}
function logout() {
  probe?.abort();
  pending = editing = state = null;
  tab = 'all';
  $('query').value = '';
  $('notice').hidden = true;
  $('editForm').reset();
  $('quick').reset();
  setMode(false);
  $('quickError').textContent = $('quickStatus').textContent = '';
  token = '';
  sessionStorage.removeItem('sitepilot');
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
    $('quickStatus').textContent = change.Port ? '正在复查应用并配置反向代理…' : '正在上传网页、校验并加载服务器配置…';
  }
  if (error) error.textContent = '';
  if (change) notify('正在检查并应用配置，请稍候…');
  document.querySelectorAll('button').forEach(b => b.disabled = true);
  try {
    let body;
    if (change) {
      body = new FormData();
      body.set('change', JSON.stringify({...change, Revision: state.Revision}));
      if (file) body.set('file', file);
    }
    const res = await fetch('/api', {method: body ? 'POST' : 'GET', body,
      headers: {Authorization: 'Bearer ' + token}});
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
    sessionStorage.setItem('sitepilot', token);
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
        checkSite(state.Sites.find(s => s.Domains.includes(quickName)), quickName);
      } else if (change.Action === 'create') checkSite(state.Sites.at(-1));
      else notify(change.Action === 'delete' ? '已移除路由，原文件保留在服务器上' : '网站配置已保存');
    }
    render();
  } catch (e) {
    $('notice').hidden = true;
    const text = e instanceof TypeError ? '连接失败，请检查 SSH 隧道和服务状态' : e.message;
    if (error) error.textContent = text;
    else notify(text);
  } finally {
    $('address').disabled = false;
    $('pageFile').disabled = connecting;
    $('quickStatus').textContent = '';
    busy = false;
    document.querySelectorAll('button').forEach(b => b.disabled = false);
  }
}
let probe;
async function verify(name) {
  probe?.abort();
  const controller = new AbortController();
  probe = controller;
  $('autoCheck').className = '';
  $('autoCheck').textContent = '正在验证本机网站入口并检查域名解析…';
  $('dns').textContent = '';
  try {
    const response = await fetch('/api?verify=' + encodeURIComponent(name), {
      headers:{Authorization:'Bearer ' + token}, signal:controller.signal
    });
    if (response.status === 401 && !controller.signal.aborted) {
      logout();
      $('loginError').textContent = '令牌已失效，请使用服务器上的新令牌登录。';
      return;
    }
    if (!response.ok) throw Error(await response.text());
    const result = await response.json();
    if (probe !== controller) return;
    $('autoCheck').textContent = result.Message;
    $('autoCheck').className = result.Match ? 'passed' : 'waiting';
    $('dns').textContent = result.DNS;
  } catch (error) {
    if (!controller.signal.aborted) $('autoCheck').textContent = '检测未完成，请重试或刷新面板。';
  }
}
$('check').onclose = () => probe?.abort();
function checkSite(site, name = site.Domains[0]) {
  $('siteAddress').textContent = (site.HTTP ? 'http://' : 'https://') + name +
    (site.Port ? ' → 127.0.0.1:' + site.Port : '');
  $('retry').onclick = () => verify(name);
  verify(name);
  $('nextStep').textContent = site.HTTP ? '配置已保存。在 Ubuntu 终端执行下面的命令，直接检查本机分流。' :
    '配置已保存。解析生效、证书签发后，在外网终端执行下面的命令。';
  $('checkCmd').textContent = site.HTTP ? 'curl -H "Host: ' + name + '" http://127.0.0.1/' :
    'curl -i https://' + name + '/';
  $('expected').textContent = site.Port ? '检查后端返回内容。出现 502 时请先确认本机服务可用。' :
    name.endsWith('.test') && site.HTTP ? '应显示上传的网页源码。内置示例含 SitePilot OK。浏览器直接打开 .test 域名需要另行设置 hosts。' :
    '应显示刚上传的网页源码。若访问失败，请在使用指南中查看排查方法。';
  $('check').showModal();
}
function render() {
  const sites = state.Sites;
  $('edge').textContent = state.Edge ? '网站入口已连接' : '入口不可用，请检查 sitepilot-edge 服务';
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
  $('heading').textContent = {all:'全部网站',static:'静态网站',proxy:'反向代理'}[tab];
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
    const service = el('div',s.Port ? '反向代理' : '静态网站','service');
    service.append(el('small',s.Port ? '127.0.0.1:' + s.Port : s.SPA ? '单页应用' : 'HTML'));
    const protocol = el('span',s.HTTP ? 'HTTP' : 'HTTPS','protocol');
    const status = el('span',s.Enabled ? '已启用' : '已停用',s.Enabled ? 'running' : 'paused');
    const actions = el('div','','buttons');
    const action = (title,fn,cls) => {
      const b = el('button',title,cls);
      b.onclick = fn;
      actions.append(b);
    };
    action('编辑',() => edit(s));
    if (s.Enabled) action('验证',() => checkSite(s));
    action(s.Enabled ? '停用' : '启用',() => confirmSite(s,'toggle'));
    if (s.Previous) action('回退',() => confirmSite(s,'rollback'));
    action('移除',() => confirmSite(s,'delete'),'danger');
    row.append(siteName,service,protocol,status,actions);
    $('rows').append(row);
  }
  $('empty').hidden = sites.length > 0;
  $('noMatch').hidden = !sites.length || filtered.length > 0;
  $('summary').textContent = '显示 ' + filtered.length + ' / ' + sites.length + ' 个网站　·　配置版本 ' + state.Revision;
}
function edit(s) {
  editing = s;
  $('editForm').reset();
  $('title').textContent = s ? '编辑网站' : '新建网站';
  $('names').value = s?.Domains.join(', ') || '';
  $('kind').value = s?.Port ? 'proxy' : 'static';
  $('kind').disabled = !!s;
  $('port').replaceChildren(...(state.Ports || []).map(p => new Option('127.0.0.1:' + p,p)));
  if (s?.Port) $('port').value = s.Port;
  $('proto').value = s?.HTTP ? 'http' : 'https';
  $('spa').checked = !!s?.SPA;
  $('uploadLabel').textContent = s ? '3 · 重新发布（留空保留原文件）' : '3 · 网页文件';
  $('editError').textContent = '';
  $('version').textContent = s ? '上次更新　' + new Date(s.Updated).toLocaleString() : '';
  fields();
  $('editor').showModal();
}
function fields() {
  $('protocolHint').textContent = $('proto').value === 'http' ? 'HTTP 不加密。若服务器对外开放 80 端口，其他人也可能访问此站。' : '请先完成公网域名解析，并确保 TCP 80 和 443 可达。';
  const proxy = $('kind').value === 'proxy';
  $('staticFields').hidden = proxy;
  $('proxyFields').hidden = !proxy;
  $('upload').required = !proxy && !editing;
  $('port').required = proxy;
}
function confirmSite(s, action) {
  pending = {Action:action, ID:s.ID};
  const remove = action === 'delete';
  const title = remove ? '移除网站' : action === 'rollback' ? '回退文件版本' : s.Enabled ? '停用网站' : '启用网站';
  $('confirmTitle').textContent = title;
  $('details').textContent = s.Domains.join('、') + '。' + (remove ?
    '移除全部域名绑定，文件仍保留在 /var/lib/sitepilot/www/' + s.ID + '。' :
    action === 'rollback' ? '交换当前与上一版网页文件。域名和服务设置保持不变。' :
    s.Enabled ? '所有绑定域名将停止提供此网站。' : '恢复所有域名的访问。');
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
    $('editError').textContent = '文件超过 32 MiB';
    return;
  }
  request({Action:editing ? 'edit' : 'create',ID:editing?.ID,Domains:$('names').value,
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
  $('fileHint').textContent = '单个 HTML 或含 index.html 的 ZIP，最大 32 MiB。';
  quickHint();
  if (proxy) detectApps();
}
async function detectApps() {
  discovery?.abort();
  const controller = new AbortController();
  discovery = controller;
  const sel = $('appPort');
  $('quickError').textContent = '';
  sel.replaceChildren(new Option('正在识别…',''));
  $('fileHint').textContent = '正在检查已允许的本机 HTTP 端口…';
  try {
    const response = await fetch('/api?applications=1', {
      headers:{Authorization:'Bearer ' + token},signal:controller.signal
    });
    if (response.status === 401 && !controller.signal.aborted) {
      logout();
      $('loginError').textContent = '令牌已失效，请使用服务器上的新令牌登录。';
      return;
    }
    if (!response.ok) throw Error(await response.text());
    const ports = await response.json();
    if (controller.signal.aborted) return;
    sel.replaceChildren(...ports.map(p => new Option('127.0.0.1:' + p, p)));
    if (ports.length !== 1) {
      sel.prepend(new Option(ports.length ? '请选择要公开的应用' : '未发现运行中的应用',''));
      sel.value = '';
    }
    $('fileHint').textContent = ports.length ?
      (ports.length === 1 ? '已自动选中。' : '发现多个应用。') + '请核对端口，仅发布允许外部访问的应用。' :
      '请在本机启动 HTTP 应用后重新识别。允许端口 ' + (state.Ports || []).join('、') + '。';
  } catch (e) {
    if (controller.signal.aborted) return;
    sel.replaceChildren(new Option('未能读取应用列表',''));
    $('fileHint').textContent = '请确认已登录且面板连接正常，再点击重新识别。';
  }
}
$('staticMode').onclick = () => setMode(false);
$('proxyMode').onclick = () => setMode(true);
$('detect').onclick = detectApps;
function addressInfo() {
  const raw = $('address').value.trim();
  const match = /^(?:(https?):\/\/)?([^\s:/?#@\\,，%]+)\/?$/i.exec(raw);
  if (!match) throw Error('请输入一个域名或网站根地址，例如 https://example.com/，不要带端口、子路径或参数。');
  let name;
  try { name = new URL('https://' + match[2]).hostname.replace(/\.$/,''); } catch {}
  if (!name || !name.includes('.') || name.length > 253 || !/[a-z]/.test(name.split('.').at(-1)) ||
      !name.split('.').every(p => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(p))) {
    throw Error('请填写完整域名，例如 www.example.com。');
  }
  const protocol = match[1]?.toLowerCase();
  const site = state.Sites.find(s => s.Domains.includes(name));
  if (site && !!site.Port !== connecting) throw Error('此域名已绑定其他类型的网站。请先核对站点列表。');
  if (site && !site.Enabled) throw Error('网站已停用。请先启用，或通过编辑更新文件并保持停用。');
  const http = protocol ? protocol === 'http' : site?.HTTP ?? name.endsWith('.test');
  if (site && http !== site.HTTP) throw Error('网址协议与现有网站不同，请仅填写域名。要更改协议，请使用编辑。');
  if (name.endsWith('.test') && !http) throw Error('本机测试请填写不带 https:// 的 .test 域名。');
  return {name,http,site};
}
function quickHint() {
  $('filename').textContent = $('pageFile').files[0]?.name || '或将文件拖放至此';
  $('quickError').textContent = '';
  const hint = $('addressHint');
  hint.textContent = '默认使用 HTTPS。请先把域名的 A 记录指向服务器公网 IPv4。';
  $('deploy').textContent = connecting ? '配置代理' : '一键发布';
  if (!$('address').value.trim()) return;
  try {
    const {name,http,site} = addressInfo();
    hint.textContent = (http ? 'http://' : 'https://') + name + ' · ' +
      (http ? 'HTTP 不加密。' : '自动申请证书，请先完成 DNS 解析。');
    if (site) $('deploy').textContent = connecting ? '更新代理' : '更新网页';
  } catch (err) { hint.textContent = err.message; }
}
$('address').oninput = quickHint;
$('pageFile').onchange = quickHint;
$('quick').onsubmit = e => {
  e.preventDefault();
  try {
    const {name,http,site} = addressInfo();
    const file = connecting ? undefined : $('pageFile').files[0];
    const port = connecting ? Number($('appPort').value) : 0;
    if (connecting && !port) throw Error('请先识别并选择本机应用。');
    if (!connecting && (!file || !file.size || file.size > 32*1024*1024 || !/\.(html?|zip)$/i.test(file.name)))
      throw Error('请选择非空的 HTML 或 ZIP 文件，最大 32 MiB。');
    if (!site && !connecting) {
      request({Action:'create',Domains:name,HTTP:http},file,name);
      return;
    }
    const domains = site?.Domains || [name];
    pending = {quick:name,file,change:{Action:site ? 'edit' : 'create',ID:site?.ID,Domains:domains.join(' '),
      SPA:!!site?.SPA,HTTP:http,Port:port,AutoProxy:connecting}};
    $('confirmTitle').textContent = connecting ? '公开此应用？' : '更新已有网站？';
    $('details').textContent = connecting ?
      '将 ' + domains.join('、') + ' 的全部请求转发到 http://127.0.0.1:' + port +
      '。请确认应用允许公开访问，且没有未受保护的管理页面。' :
      '将用 ' + file.name + ' 替换整个网站。以下域名都会同步更新：' +
      domains.join('、') + '。保留当前版供回退。';
    $('verifyLabel').hidden = true;
    $('verify').required = false;
    $('confirmError').textContent = '';
    $('proceed').className = 'primary';
    $('proceed').textContent = connecting ? '确认配置代理' : '确认更新';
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
  transfer.items.add(new File(['<!doctype html><meta charset="utf-8"><h1>SitePilot OK</h1><p>你的第一个网站已发布。</p>'], 'index.html', {type:'text/html'}));
  $('upload').files = transfer.files;
  fields();
};
$('first').onclick = $('add').onclick = () => edit();
$('tabs').querySelectorAll('button').forEach(b => b.onclick = () => {tab = b.dataset.tab;render();});
document.querySelectorAll('.close').forEach(b => b.onclick = () => b.closest('dialog').close());
document.querySelectorAll('dialog').forEach(d => d.oncancel = e => {if (busy) e.preventDefault();});
if (token) request();
