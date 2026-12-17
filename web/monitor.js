'use strict';

// Keep the live view independent of edits and checks in the operations sheet.
// Nothing from an access log is interpreted as markup, a link or a command.
const liveMonitor=(()=>{
  let active=false,paused=false,pane='Sites',report,controller,timer,searchTimer;
  let numbers,days,clock;
  const bytes=n=>siteFiles.bytes(n,1);
  const count=n=>numbers.format(n);
  const percent=n=>!Number.isFinite(n)?'—':(n>0&&n<.1?'<0.1':count(n))+'%';
  const ratio=(used,total)=>total>0?used/total*100:null;
  const byType={Views:'views',Requests:'requests',Errors:'errors',Received:'recvBytes',Sent:'sentBytes'};
  const format=(key,n)=>['Sent','Received'].includes(key)?bytes(n):count(n);
  function svgNode(tag,attrs) {
    const node=document.createElementNS('http://www.w3.org/2000/svg',tag);
    for (const [name,value] of Object.entries(attrs)) node.setAttribute(name,value);
    return node;
  }
  function plot(node,points,series,scale=100) {
    const t0=points.at(-1).At-60;
    const graph=document.createDocumentFragment();
    for (const y of [4,22,40]) graph.append(svgNode('path',{d:'M0 '+y+' H204',stroke:'currentColor',opacity:.11}));
    for (const [i,value] of series.entries()) {
      const group=svgNode('g',{class:i?'rx':'line'});
      let line=[],previous;
      function end() {
        if (!line.length) return;
        const d='M'+line.join(' L'),last=line.at(-1);
        if (!i) group.append(svgNode('path',{d:d+' V44 H'+line[0][0]+' Z',fill:'currentColor',opacity:.12}));
        group.append(svgNode('path',{d,fill:'none',stroke:'currentColor','stroke-width':1.9,'stroke-linejoin':'round','stroke-linecap':'round','stroke-dasharray':i?'4 3':'none'}));
        group.append(svgNode('circle',{cx:last[0],cy:last[1],r:2.5,fill:'currentColor'}));
        line=[];
      }
      for (const point of points) {
        const n=value(point);
        if (point.At<t0 || !Number.isFinite(n) || point.At-previous>6) end();
        if (point.At>=t0 && Number.isFinite(n)) line.push([3+198*(point.At-t0)/60,40-Math.min(1,n/scale)*36]);
        previous=point.At;
      }
      end();
      graph.append(group);
    }
    node.replaceChildren(graph);
  }
  function limits() {
    const p=report?.Samples.at(-1),out=[];
    for (const [key,arrow,id] of [['TX','↑','upLimit'],['RX','↓','downLimit']]) {
      const input=$(id),max=input.valueAsNumber,rate=p?.[key];
      if (max>0 && input.validity.valid && Number.isFinite(rate)) out.push(arrow+' '+percent(rate*8/1e4/max));
    }
    $('loadPercent').textContent=out.join('   ·   ');
  }
  function resources(points) {
    const p=points.at(-1);
    if (!p) return;
    const ram=s=>ratio(s.UsedRAM,s.RAM),disk=s=>ratio(s.UsedDisk,s.Disk);
    $('metricCPU').textContent=percent(p.CPU);
    $('metricRAM').textContent=percent(ram(p));
    $('metricDisk').textContent=percent(disk(p));
    $('ramSize').textContent=p.RAM?bytes(p.UsedRAM)+' / '+bytes(p.RAM):'—';
    $('diskSize').textContent=p.Disk?bytes(p.UsedDisk)+' / '+bytes(p.Disk):'—';
    for (const key of ['TX','RX']) {
      const target=$('metric'+key);
      target.textContent=p[key]==null?'—':bytes(p[key])+'/s';
      target.title=p[key]==null?'':count(p[key]*8/1e6)+' Mbps';
    }
    limits();
    const [cpu,mem,drive,net]=$('monitorCards').querySelectorAll('svg');
    plot(cpu,points,[s=>s.CPU]);
    plot(mem,points,[ram]);
    plot(drive,points,[disk]);
    plot(net,points,[s=>s.TX,s=>s.RX],Math.max(1,...points.map(s=>Math.max(s.RX||0,s.TX||0))));
  }
  function stamp(error='') {
    const dest=$('monitorStamp');
    const now=report?.Now;
    const stale=now && (!report.Samples.length || now-report.Samples.at(-1).At>12);
    const label=paused?'paused':(error||stale)?'failed':!now?'checkingOps':report.Demo?'roomDemo':'live';
    dest.className=label==='live'?'running':label==='failed'?'issue':'';
    const origin=report?.Demo && label!=='roomDemo'?t('roomDemo')+' · ':'';
    dest.textContent=origin+t(label)+(now?' · '+clock.format(now*1000):'');
    $('pauseMonitor').textContent=t(paused?'resumeMonitor':'pauseMonitor');
    const warning=[error];
    if (stale || report?.Fault || report?.Partial || (report?.Updated && now-report.Updated>12)) warning.push(t('partialStats'));
    if (report?.Skipped) warning.push(t('skippedRows',count(report.Skipped)));
    if (report && !report.Ready) warning.push(t('checkingOps'));
    $('monitorWarning').textContent=warning.filter(Boolean).join(' · ');
  }
  function summary() {
    const sites=new Map(report.Sites.map(s=>[s.ID,s]));
    for (const row of $('opsSites').children) {
      const item=sites.get(row.dataset.id);
      if (item) row.querySelector('.siteUsage').textContent=t('views')+' '+count(item.Views)+' · '+t('requests')+' '+count(item.Requests)+' · ↑ '+bytes(item.Sent);
    }
    const from=Math.max(report.Start,report.Since);
    const utc=timestamp=>new Date(timestamp*1000).toISOString().slice(0,16).replace('T',' ');
    $('periodHint').textContent=utc(from)+' – '+utc(report.Now)+' UTC';
  }
  function renderTraffic() {
    if (!report?.Ready || pane!=='Traffic' || report.period!==$('trafficPeriod').value) return;
    const totals=$('trafficTotals');
    totals.replaceChildren();
    for (const [key,label] of Object.entries(byType)) {
      const box=el('div','');
      box.append(el('small',t(label)),el('strong',format(key,report.Totals[key])));
      totals.append(box);
    }
    const rows=$('trafficRows'),sort=$('sortTraffic').value;
    const sorted=[...report.Sites].sort((a,b)=>b[sort]-a[sort] || a.Name.localeCompare(b.Name));
    if (!sorted.length) {rows.replaceChildren(el('small',t('empty')));return;}
    const existing=new Map([...rows.children].map(row=>[row.dataset.id,row]));
    for (const [i,site] of sorted.entries()) {
      let row=existing.get(site.ID);
      if (!row) {
        row=el('div','','trafficRow');
        row.dataset.id=site.ID;
        row.append(el('bdi',site.Name));
        for (const [key,label] of Object.entries(byType)) {
          const cell=el('span','');
          cell.dataset.label=t(label);
          row.append(cell);
        }
        const open=el('button',t('accessLogs'),'openLogs');
        open.onclick=()=>logsFor(site.ID);
        row.append(open);
      }
      for (const [j,key] of Object.keys(byType).entries()) {
        const cell=row.children[j+1],value=format(key,site[key]);
        cell.className=key==='Errors' && site[key]?'issue':key===sort?'sorted':'';
        if (cell.textContent!==value) cell.textContent=value;
      }
      if (rows.children[i]!==row) rows.insertBefore(row,rows.children[i]||null);
    }
  }
  function logRow(hit) {
    const row=el('div','','logRow');
    const time=el('div',clock.format(hit.At));
    time.append(el('small',days.format(hit.At)));
    const status=el('b',hit.Status,'httpStatus s'+Math.floor(hit.Status/100));
    const route=el('div','','logRoute');
    route.dir='ltr';
    route.append(el('bdi',hit.Method+' '+hit.Path),el('small',hit.Host));
    const duration=el('span',count(hit.MS)+' ms');
    duration.dataset.label=t('duration');
    const traffic=el('span',bytes(hit.Received)+' / '+bytes(hit.Sent));
    traffic.dataset.label=t('logBytes');
    row.append(time,status,route,el('bdi',hit.Peer),duration,traffic);
    return row;
  }
  function renderLogs() {
    const rows=$('accessRows'),fragment=document.createDocumentFragment();
    for (const hit of report.Logs) fragment.append(logRow(hit));
    rows.replaceChildren(fragment);
    $('logEmpty').hidden=!!report.Logs.length;
    $('logCount').textContent=t('logCount',count(report.Logs.length),count(report.Matches));
  }
  function resetLogs() {
    $('accessRows').replaceChildren();
    $('logCount').textContent='';
    $('logEmpty').hidden=true;
  }
  function stop() {
    clearTimeout(timer);
    clearTimeout(searchTimer);
    controller?.abort();
  }
  async function refresh() {
    stop();
    if (!active || document.hidden || !$('ops').open) return;
    const ctrl=controller=new AbortController();
    const at=Date.now();
    const timeout=setTimeout(()=>ctrl.abort('timeout'),12000);
    const q=new URLSearchParams({monitor:'1',period:$('trafficPeriod').value});
    if (pane==='Logs') {
      q.set('logs',1);
      q.set('site',$('logSite').value);
      q.set('code',$('logCode').value);
      q.set('q',$('logSearch').value.trim());
    }
    try {
      const response=await fetch('/api?'+q,{headers:apiHeaders(token),signal:ctrl.signal});
      if (ctrl.signal.aborted) return;
      if (response.status===401) {
        logout();
        $('loginError').textContent=t('expired');
        return;
      }
      if (!response.ok) throw Error(t('disconnected'));
      const result=await response.json();
      if (ctrl.signal.aborted) return;
      if (result.Revision!==state.Revision) throw Error(t('stale'));
      report={...result,period:q.get('period')};
      resources(report.Samples);
      stamp();
      if (report.Ready) {
        summary();
        if (pane==='Traffic') renderTraffic();
        if (pane==='Logs') renderLogs();
      }
    } catch(e) {
      if (!ctrl.signal.aborted) stamp(e instanceof TypeError?t('disconnected'):e.message);
    } finally {
      clearTimeout(timeout);
      if (controller===ctrl && active && $('ops').open) {
        if (ctrl.signal.reason==='timeout') stamp(t('disconnected'));
        if (!paused && !document.hidden && (!ctrl.signal.aborted || ctrl.signal.reason==='timeout'))
          timer=setTimeout(refresh,Math.max(500,3000-(Date.now()-at)));
      }
    }
  }
  function selectTab(next) {
    pane=next;
    for (const button of $('opsTabs').children) {
      const on=button.id==='tab'+pane;
      button.setAttribute('aria-pressed',String(on));
      $(button.getAttribute('aria-controls')).hidden=!on;
    }
    if (next==='Traffic') renderTraffic();
    if (next==='Logs') resetLogs();
    if (active) refresh();
  }
  function logsFor(id) {
    $('logSite').value=id;
    $('logSearch').value=$('logCode').value='';
    selectTab('Logs');
    $('logSite').focus({preventScroll:true});
    if ($('logSite').getBoundingClientRect().top<$('ops').getBoundingClientRect().top)
      $('opsTabs').scrollIntoView({block:'start'});
  }
  function open() {
    numbers=new Intl.NumberFormat(lang,{maximumFractionDigits:1});
    days=new Intl.DateTimeFormat(lang,{month:'short',day:'numeric'});
    clock=new Intl.DateTimeFormat(lang,{timeStyle:'medium',hourCycle:'h23'});
    $('logSite').add(new Option(t('allSites'),''));
    for (const s of state.Sites) $('logSite').add(new Option(s.Domains[0],s.ID));
    active=true;
    stamp();
    refresh();
  }
  function close() {
    active=false;
    stop();
  }
  function clear() {
    close();
    paused=false;
    report=null;
    $('trafficPeriod').value='day';
    $('sortTraffic').value='Sent';
    $('logCode').value=$('logSearch').value='';
    if (!state) $('upLimit').value=$('downLimit').value='';
    selectTab('Sites');
    resetLogs();
    for (const id of ['monitorStamp','monitorWarning','logSite','loadPercent','periodHint','trafficTotals','trafficRows']) $(id).replaceChildren();
    for (const id of ['metricCPU','metricRAM','metricDisk','ramSize','diskSize','metricTX','metricRX']) {
      $(id).textContent='—';
      $(id).removeAttribute('title');
    }
    for (const node of $('monitorCards').querySelectorAll('svg')) node.replaceChildren();
    $('monitorInfo').open=false;
    $('pauseMonitor').textContent=t('pauseMonitor');
  }
  function init() {
    for (const button of $('opsTabs').children) button.onclick=()=>selectTab(button.id.substring(3));
    $('pauseMonitor').onclick=()=>{
      paused=!paused;
      stop();
      stamp();
      if (!paused) refresh();
    };
    $('upLimit').oninput=$('downLimit').oninput=limits;
    $('sortTraffic').onchange=renderTraffic;
    $('trafficPeriod').onchange=()=>{
      $('trafficRows').replaceChildren();
      $('trafficTotals').replaceChildren();
      $('periodHint').textContent='';
      for (const el of $('opsSites').querySelectorAll('.siteUsage')) el.textContent='';
      resetLogs();
      refresh();
    };
    $('logCode').onchange=$('logSite').onchange=()=>{resetLogs();refresh();};
    $('logSearch').oninput=()=>{
      stop();
      resetLogs();
      searchTimer=setTimeout(refresh,220);
    };
    $('logReset').onclick=()=>logsFor('');
    document.addEventListener('visibilitychange',()=>{
      if (document.hidden) stop();
      else if (active && !paused) refresh();
    });
  }
  return {init,open,close,clear,logsFor};
})();
