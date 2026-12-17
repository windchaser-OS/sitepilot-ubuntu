'use strict';
const $ = id => document.getElementById(id);
const el = (tag, text, cls = '') => {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = cls;
  return node;
};
let token = sessionStorage.getItem('sitepilot') || '';
let state, editing, pending, timer, busy = false, tab = 'all';

function notify(text) {
  clearTimeout(timer);
  $('notice').textContent = text;
  $('notice').hidden = false;
  timer = setTimeout(() => $('notice').hidden = true, 3600);
}
function logout() {
  token = '';
  sessionStorage.removeItem('sitepilot');
  $('key').value = '';
  $('dashboard').hidden = $('tools').hidden = true;
  $('auth').hidden = false;
  $('rows').replaceChildren();
  document.querySelectorAll('dialog').forEach(d => d.close());
  $('key').focus();
}
async function request(change, file) {
  if (busy) return;
  busy = true;
  const dialog = document.querySelector('dialog[open]');
  const error = dialog === $('editor') ? $('editError') :
    dialog === $('confirm') ? $('confirmError') : $('auth').hidden ? null : $('loginError');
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
      dialog.close();
      $('query').value = '';
      tab = 'all';
      $('notice').hidden = true;
      if (change.Action === 'create') checkSite(state.Sites.at(-1));
      else notify(change.Action === 'delete' ? '已移除路由，原文件保留在服务器上' : '网站配置已保存');
    }
    render();
  } catch (e) {
    $('notice').hidden = true;
    const text = e instanceof TypeError ? '连接失败，请检查 SSH 隧道和服务状态' : e.message;
    if (error) error.textContent = text;
    else notify(text);
  } finally {
    busy = false;
    document.querySelectorAll('button').forEach(b => b.disabled = false);
  }
}
function checkSite(site) {
  const name = site.Domains[0];
  $('nextStep').textContent = site.HTTP ? '配置已保存。在 Ubuntu 终端执行下面的命令，直接检查本机分流。' :
    '配置已保存。解析生效、证书签发后，在外网终端执行下面的命令。';
  $('checkCmd').textContent = site.HTTP ? 'curl -H "Host: ' + name + '" http://127.0.0.1/' :
    'curl -i https://' + name + '/';
  $('expected').textContent = name === 'hello.test' && site.HTTP ? '示例应返回 SitePilot OK。浏览器直接打开 .test 域名需要另行设置 hosts。' :
    site.Port ? '检查后端返回内容。出现 502 时请先确认本机服务可用。' :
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
  $('tabs').querySelectorAll('button').forEach(b => b.classList.toggle('selected', tab === b.dataset.tab));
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
    const service = el('div',s.Port ? '反向代理' : '静态网站');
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
    row.append(names,service,protocol,status,actions);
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
  request({...pending,Domains:$('verify').value.trim()});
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
