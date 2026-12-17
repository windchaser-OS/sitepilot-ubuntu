'use strict';

// Only named, authenticated operations. Never accept shell commands or file paths.
const opsCenter=(()=>{
  let session,scan,downloading=false;
  const actions={create:'newSite',edit:'editSite',enable:'enable',disable:'disable',rollback:'rollback',delete:'remove',reload:'reloadRoutes'};
  function cancel() {
    liveMonitor.close();
    session?.abort();
    scan?.abort();
    scan=null;
    downloading=false;
  }
  function clear() {
    cancel();
    liveMonitor.clear();
    for (const id of ['opsHealth','opsEvents','opsSites','opsError','opsRevision','scanProgress']) $(id).replaceChildren();
  }
  async function get(query,ctrl) {
    const res=await fetch('/api?'+query,{headers:apiHeaders(token),signal:ctrl.signal});
    if (res.status===401 && !ctrl.signal.aborted) {
      logout();
      $('loginError').textContent=t('expired');
    }
    if (!res.ok) throw Error(await res.text());
    return res;
  }
  function update(site) {
    $('ops').close();
    $('pageFile').value='';
    $('address').value=site.Domains[0];
    setMode(false);
    $('quick').scrollIntoView({block:'center'});
    $('pageFile').focus({preventScroll:true});
  }
  function confirmReload() {
    $('ops').close();
    pending={Action:'reload'};
    $('confirmTitle').textContent=t('reloadRoutes');
    $('details').textContent=t('reloadNote');
    $('verifyLabel').hidden=true;
    $('verify').required=false;
    $('verify').value=$('confirmError').textContent='';
    $('proceed').className='primary';
    $('proceed').textContent=t('reloadRoutes');
    $('confirm').showModal();
  }
  async function backup(s,version,button) {
    if (downloading) return;
    const ctrl=session;
    $('opsError').textContent='';
    const title=button.textContent;
    button.textContent=t('backingUp');
    downloading=true;
    document.querySelectorAll('#ops .backup').forEach(b=>b.disabled=true);
    try {
      const response=await get('backup='+encodeURIComponent(s.ID)+'&version='+encodeURIComponent(version),ctrl);
      if (response.headers.get('Content-Type')!=='application/zip') throw Error(t('exportFailed'));
      const data=await response.blob();
      if (ctrl.signal.aborted) return;
      const link=el('a','');
      const url=URL.createObjectURL(data);
      link.href=url;
      link.download=s.Domains[0]+'-'+version+'.zip';
      document.body.append(link);
      link.click();
      link.remove();
      setTimeout(()=>URL.revokeObjectURL(url),30000);
    } catch (e) {
      if (!ctrl.signal.aborted) $('opsError').textContent=e instanceof TypeError?t('disconnected'):e.message;
    } finally {
      if (!ctrl.signal.aborted) {
        downloading=false;
        button.textContent=title;
        document.querySelectorAll('#ops .backup').forEach(b=>b.disabled=false);
      }
    }
  }
  function siteLine(site,demo) {
    const row=el('div','','opsSite');
    const info=el('div','','opsName');
    const name=el('bdi',site.Domains[0]);
    name.dir='ltr';
    info.append(name,el('small',site.Enabled?(site.Port?t('proxy'):t('staticSite')):t('disabled'),'siteResult'));
    const tools=el('div','','opsTools');
    info.append(el('small','','siteUsage'));
    function button(key,cls,run) {
      const b=el('button',t(key),cls);
      b.onclick=()=>run(b);
      tools.append(b);
    }
    function action(which) {
      $('ops').close();
      confirmSite(site,which);
    }
    if (!site.Port) {
      if (site.Enabled) button('updateSite','siteUpdate',()=>update(site));
      if (!demo) {
        button('backupCurrent','backup backupCurrent',b=>backup(site,site.Current,b));
        if (site.Previous) button('backupPrevious','backup backupPrevious',b=>backup(site,site.Previous,b));
      }
      if (site.Previous) button('rollback','siteRollback',()=>action('rollback'));
    }
    button('accessLogs','openLogs',()=>liveMonitor.logsFor(site.ID));
    button('edit','siteEdit',()=>{$('ops').close();edit(site);});
    button(site.Enabled?'disable':'enable','siteToggle',()=>action('toggle'));
    const details=el('div','','opsChecks');
    row.dataset.id=site.ID;
    row.append(info,tools,details);
    return row;
  }
  async function inspectAll() {
    if (scan) {
      scan.abort();
      scan=null;
      $('scanSites').textContent=t('scanSites');
      $('scanProgress').textContent=t('cancelled');
      return;
    }
    const ctrl=scan=new AbortController();
    const jobs=[];
    for (const site of state.Sites.filter(s=>s.Enabled)) {
      const row=[...$('opsSites').children].find(n=>n.dataset.id===site.ID);
      if (!row) continue;
      const details=row.querySelector('.opsChecks');
      details.replaceChildren();
      const result=row.querySelector('.siteResult');
      result.className='siteResult';
      result.textContent='…';
      const group={passed:0,done:0,total:site.Domains.length,result,details};
      for (const domain of site.Domains) jobs.push({domain,group});
    }
    let position=0,done=0,passed=0;
    const status=()=>$('scanProgress').textContent=done+' / '+jobs.length+' · '+t('pass')+' '+passed;
    status();
    $('scanSites').textContent=t('stopScan');
    async function worker() {
      while (position<jobs.length && !ctrl.signal.aborted) {
        const {domain,group:g}=jobs[position++];
        let check;
        try {check=await (await get('verify='+encodeURIComponent(domain),ctrl)).json();}
        catch {check={Match:false,Message:t('checkFailed')};}
        if (ctrl.signal.aborted) return;
        done++;g.done++;
        if (check.Match) {g.passed++;passed++;}
        else g.details.append(el('small',domain+' · '+check.Message,'issue'));
        g.result.textContent=t('pass')+' '+g.passed+' / '+g.total;
        if (g.done===g.total) g.result.classList.add(g.passed===g.total?'passed':'issue');
        status();
      }
    }
    await Promise.all(Array.from({length:Math.min(4,jobs.length)},worker));
    if (!ctrl.signal.aborted) {
      scan=null;
      $('scanSites').textContent=t('scanSites');
    }
  }
  function draw(data) {
    const badge=(name,ok)=>{
      const box=el('div','',ok?'passed':'issue');
      box.append(el('small',name),el('strong',t(ok?'pass':'inspect')));
      return box;
    };
    $('opsHealth').append(badge('SitePilot API',true),badge(t('edgeLabel'),data.Edge),badge(t('configLabel'),data.ConfigOK));
    $('opsRevision').textContent=(data.Demo?t('roomDemo')+' · ':'')+t('rowSummary',state.Sites.length,state.Sites.length,data.Revision);
    $('reloadRoutes').hidden=!data.ConfigOK;
    if (!data.ConfigOK) $('opsError').textContent=t('configDrift');
    $('scanSites').hidden=!state.Sites.some(s=>s.Enabled);
    $('scanSites').textContent=t('scanSites');
    for (const s of state.Sites) $('opsSites').append(siteLine(s,data.Demo));
    if (!state.Sites.length) $('opsSites').append(el('small',t('empty')));
    $('backupNotice').textContent=t(data.Demo?'offline':'backupNote');
    if (!data.HistoryOK) $('opsEvents').append(el('small',t('historyFailed')));
    else if (!data.Events.length) $('opsEvents').append(el('small',t('emptyHistory')));
    for (const e of data.Events) {
      const line=el('div','','event');
      const at=new Date(e.At).toLocaleString(lang,{dateStyle:'short',timeStyle:'medium'});
      line.append(el('span',at),el('span',t(actions[e.Action]||'unknownAction')),
        el('bdi',e.Domain||'Caddy'),el('span',t(e.OK?'pass':'failed')+' · #'+e.Revision,e.OK?'passed':'issue'));
      $('opsEvents').append(line);
    }
  }
  async function open() {
    clear();
    const ctrl=session=new AbortController();
    $('reloadRoutes').hidden=$('scanSites').hidden=true;
    $('opsRevision').textContent=t('checkingOps');
    if (!$('ops').open) $('ops').showModal();
    try {
      const info=await (await get('operations=1',ctrl)).json();
      if (ctrl.signal.aborted) return;
      if (info.Revision!==state.Revision) throw Error(t('stale'));
      draw(info);
      liveMonitor.open();
    } catch (e) {
      if (ctrl.signal.aborted) return;
      $('opsRevision').textContent='';
      $('opsError').textContent=e instanceof TypeError?t('disconnected'):e.message;
    }
  }
  function init() {
    liveMonitor.init();
    $('maintenance').onclick=open;
    $('ops').onclose=()=>{if (!$('ops').open) cancel();};
    $('reloadRoutes').onclick=confirmReload;
    $('scanSites').onclick=inspectAll;
    $('opsRefresh').onclick=async()=>{
      cancel();
      await request();
      if (state && $('ops').open) open();
    };
  }
  return {init,open,update,clear};
})();
