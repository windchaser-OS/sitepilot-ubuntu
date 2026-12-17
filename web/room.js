'use strict';

const room=(() => {
  const {inspect,bytes,project}=siteFiles;
  const previews={};
  let report=null,capacityRequest,pageRequest,receiptID,loadError='';
  const number=n=>n==null?'—':n.toLocaleString(lang);
  const unit=n=>bytes(n,3);
  const label=r=>t(({limit:'slotLimit',cpu:'cpuLimit',memory:'ramLimit',disk:'diskLimit',inodes:'inodeLimit'})[r]||'roomUnknown');
  function note(result) {
    return result.count==null?t('roomUnknown'):t('boundBy',label(result.reason));
  }
  function amount(n) {
    const span=el('bdi',unit(n));
    span.title=number(n)+' B';
    return span;
  }
  function item(name,value,cls='') {
    const line=el('div','','capacityLine '+cls);
    line.append(el('span',name),el('bdi',value));
    return line;
  }
  function list(pages,withAssets) {
    const table=el('div','','fileList');
    const row=(path,size,total,header=false)=>{
      const line=el('div','',header?'fileHead':'fileLine');
      const name=el('bdi',path);
      name.dir='ltr';
      line.append(name,header?el('span',size):amount(size));
      if (withAssets) line.append(header?el('span',total):amount(total));
      table.append(line);
    };
    if (withAssets) table.classList.add('assets');
    row(t('pageName'),'HTML',t('withAssets'),true);
    for (const p of pages) row(p.Path,p.Bytes,p.LocalBytes);
    return table;
  }
  function field(mode) {
    return mode==='quick'?$('pageFile'):$('upload');
  }
  function reset(mode) {
    previews[mode]?.controller?.abort();
    delete previews[mode];
    const box=$(mode+'Size');
    box.hidden=true;
    box.replaceChildren();
  }
  function scope(mode,id,info,box) {
    const site=state?.Sites.find(s=>s.ID===id);
    const current=report?.Sizes[id]?.Current;
    const key=site && !site.Port && /\.html?$/i.test(info.file.name) && current?.Files!==1 ? site.Current : '';
    if (key!==info.version) {
      info.controller?.abort();
      info.version=key;
      info.target=key?'index.html':'';
      info.pages=null;
      info.problem='';
      if (key) {
        const ctrl=info.controller=new AbortController();
        get('pages='+encodeURIComponent(id),ctrl).then(value=>{
          if (ctrl.signal.aborted) return;
          if (value.Current!==key) throw Error('stale');
          info.pages=value.Pages;
        }).catch(e=>{
          if (!ctrl.signal.aborted) info.problem=e.message==='stale'?'stale':'roomFailed';
        }).finally(()=>{
          if (!ctrl.signal.aborted && previews[mode]===info) redraw(mode);
        });
      }
    }
    if (!key) return info.data;
    const choice=el('label',t('updateMode'),'target');
    const select=el('select','');
    select.id=mode+'Target';
    const paths=['index.html',...(info.pages||[]).map(p=>p.Path).filter(p=>p!=='index.html')];
    for (const path of paths) select.add(new Option(t('onePage',path),path));
    select.add(new Option(t('wholeSite'),''));
    select.value=info.target;
    select.onchange=()=>{
      info.target=select.value;
      redraw(mode);
      $(mode+'Target')?.focus({preventScroll:true});
    };
    choice.append(select);
    box.append(choice);
    if (!info.target) return info.data;
    if (!info.pages || !current?.Bytes) {
      box.append(el('small',t(info.problem||loadError||(!current?.Bytes && report?'roomUnknown':'roomPending'))));
      return null;
    }
    try {return siteFiles.replaceOne(current,info.pages,info.target,info.data,info.block);}
    catch (e) {
      box.append(el('small',t(e.message),'error'));
      return null;
    }
  }
  // Until the first read finishes prefer a safe home-page replacement.
  function target(mode,id,file) {
    if (!id || !file || !/\.html?$/i.test(file.name)) return '';
    const info=previews[mode];
    const site=state.Sites.find(s=>s.ID===id);
    if (site && info?.file===file && info.version===site.Current) return info.target;
    return report?.Sizes[id]?.Current.Files===1?'':'index.html';
  }
  function redraw(mode) {
    const info=previews[mode];
    if (!info) return;
    const box=$(mode+'Size');
    box.hidden=false;
    const open=box.querySelector('details')?.open;
    box.replaceChildren();
    if (info.error || !info.data) {
      box.append(el('small',t(info.error||'roomPending'),info.error?'error':''));
      return;
    }
    let id;
    if (mode==='edit') id=editing?.ID;
    else {
      try { id=addressInfo().site?.ID; } catch { /* Assume a new site until a known name is entered. */ }
    }
    const s=scope(mode,id,info,box);
    if (!s) return;
    const result=project(report,s,id,true);
    const headline=el('div','','intakeHead');
    headline.append(el('strong',t('unpacked')+' '+bytes(s.Bytes)+' · '+t('pageCount',number(s.Pages))),
      el('span',t('transferSize')+' '+bytes(s.Upload)));
    const count=el('div',result.count==null?t(loadError||(!report?'roomPending':'roomUnknown')):
      t('afterPublish',number(result.count))+' · '+note(result),'estimateCount');
    count.classList.toggle('low',result.count===0);
    count.setAttribute('role','status');
    const detail=el('details','');
    detail.open=!!open;
    // Build the table only when requested, even for a 3000-page archive.
    const fill=()=>{
      if (detail.open && !detail.querySelector('.fileList')) detail.append(list(s.Details,false),el('small',t('rawNote')));
    };
    detail.append(el('summary',t('pageList')+' · '+t('fileCount',number(s.Files))));
    detail.ontoggle=fill;
    fill();
    box.append(headline,count);
    if (report?.Host.Disk && report.Host.Free<s.Allocated) box.append(el('small',t('noRoom'),'error'));
    box.append(detail);
  }
  async function preview(mode,recheck=true) {
    const file=field(mode).files[0];
    if (!file || (mode==='edit'?$('kind').value==='proxy':connecting)) return reset(mode);
    const block=report?.Host.Block || 4096;
    if (previews[mode]?.file===file && previews[mode].block===block) return redraw(mode);
    previews[mode]?.controller?.abort();
    const info={file,block};
    previews[mode]=info;
    redraw(mode);
    if (recheck) load();
    try {
      info.data=await inspect(file,block);
    } catch (e) {
      info.error=Object.hasOwn(dictionary.zh,e.message)?e.message:'badZip';
    }
    if (info===previews[mode]) redraw(mode);
  }
  function meter(id,bar,free,total) {
    $(id).textContent=total>0?bytes(free):'—';
    $(bar).value=total>0?Math.min(100,Math.max(0,100*free/total)):0;
    $(bar).classList.toggle('low',total>0 && free/total<=0.15);
    $(bar).title=total>0?bytes(free)+' / '+bytes(total):'—';
  }
  function draw() {
    const r=report,h=r?.Host||{};
    const basis=r?.Static?'roomAverage':'roomExample';
    $('roomBasis').textContent=r&&!r.Incomplete?t(basis,bytes(r.Sample.Bytes)):t(loadError||(!r?'roomPending':'roomUnknown'));
    $('roomCount').textContent=number(r?.Remaining);
    $('roomCount').classList.toggle('low',r?.Remaining===0);
    $('roomReason').textContent=r?(r.Demo?t('roomDemo')+' · ':'')+note({count:r.Remaining,reason:r.Reason}):'';
    $('roomCPU').textContent=h.CPUs?number(h.CPUs)+' vCPU':'—';
    meter('roomDisk','diskBar',h.Free,h.Disk);
    meter('roomMemory','ramBar',h.Available,h.Memory);
    const summary=$('roomSummary'),limits=$('roomLimits');
    summary.replaceChildren();
    limits.replaceChildren();
    summary.append(el('strong',t('canAdd')+'  '+number(r?.Remaining)),
      el('small',[$('roomBasis').textContent,$('roomReason').textContent].filter(Boolean).join(' · ')));
    if (r) {
      const ratio=(free,total)=>total?bytes(free)+' / '+bytes(total):'—';
      summary.append(item('CPU',$('roomCPU').textContent),item(t('diskFree'),ratio(h.Free,h.Disk)),item(t('ramFree'),ratio(h.Available,h.Memory)));
      const counts=project(r,r.Sample).counts;
      if (counts) {
        limits.append(el('h3',t('limitsTitle')));
        for (const [key,n] of Object.entries(counts)) limits.append(item(label(key),number(n),key===r.Reason?'bound':''));
      }
    }
    for (const btn of document.querySelectorAll('.sizeLink')) {
      const s=r?.Sizes[btn.dataset.site]?.Current;
      btn.hidden=!s?.Bytes;
      if (!btn.hidden) {
        btn.textContent=bytes(s.Bytes)+' · '+t('pageCount',number(s.Pages))+' ›';
        btn.title=t('pageList')+' · '+number(s.Bytes)+' B';
      }
    }
    for (const mode of Object.keys(previews)) {
      if (h.Block && previews[mode].block!==h.Block) preview(mode,false);
      else redraw(mode);
    }
    const s=r?.Sizes[receiptID]?.Current;
    $('sizeReceipt').hidden=!s?.Bytes;
    $('sizeReceipt').replaceChildren();
    if (s?.Bytes) {
      const result=project(r,s);
      $('sizeReceipt').append(el('strong',t('currentSize')+' '+bytes(s.Bytes)+' · '+t('pageCount',number(s.Pages))),
        el('small',result.count==null?t('roomUnknown'):t('sameSites',number(result.count))+' · '+note(result)));
    }
  }
  async function get(query,controller) {
    const response=await fetch('/api?'+query,{headers:apiHeaders(token),signal:controller.signal});
    if (response.status===401 && !controller.signal.aborted) {
      logout();
      $('loginError').textContent=t('expired');
    }
    if (!response.ok) throw Error('roomFailed');
    return response.json();
  }
  async function load(clear=false) {
    if (!state) return;
    capacityRequest?.abort();
    const ctrl=capacityRequest=new AbortController();
    if (clear) {
      report=null;
      loadError='';
    }
    try {
      const value=await get('capacity=1',ctrl);
      if (ctrl.signal.aborted || !state) return;
      if (value.Revision!==state.Revision) throw Error('stale');
      if (!value.Sizes || !value.Host || !value.Sample) throw Error('roomFailed');
      report=value;
      loadError='';
    } catch (e) {
      if (ctrl.signal.aborted) return;
      report=null;
      loadError=e.message==='stale'?'stale':'roomFailed';
    }
    if (state) draw();
  }
  async function pages(site) {
    pageRequest?.abort();
    const ctrl=pageRequest=new AbortController();
    const release=report?.Sizes[site.ID];
    if (!release) return;
    $('sizeDomain').textContent=site.Domains[0];
    const history=$('sizeHistory');
    history.replaceChildren(item(t('currentSize'),unit(release.Current.Bytes)));
    if (release.Previous.Bytes) history.append(item(t('previousSize'),unit(release.Previous.Bytes)));
    const body=$('sizeBody');
    body.textContent=t('roomPending');
    $('sizeCaveat').textContent='';
    $('pageSizes').showModal();
    try {
      const data=await get('pages='+encodeURIComponent(site.ID),ctrl);
      if (ctrl.signal.aborted) return;
      if (data.Current!==site.Current) {body.textContent=t('stale');return;}
      const local=data.Pages.every(p=>Number.isFinite(p.LocalBytes));
      body.replaceChildren(list(data.Pages,local));
      $('sizeCaveat').textContent=t(local?'pageNote':'rawNote')+(data.Pages.some(p=>p.Partial)?' '+t('partialNote'):'');
    } catch {
      if (!ctrl.signal.aborted) body.textContent=t('roomFailed');
    }
  }
  function receipt(site) {receiptID=site?.ID; draw();}
  function clear() {
    capacityRequest?.abort();
    pageRequest?.abort();
    receiptID=report=null;
    loadError='';
    reset('quick');
    reset('edit');
    $('sizeBody').replaceChildren();
    $('sizeDomain').textContent='';
    $('sizeHistory').replaceChildren();
    draw();
  }
  function init() {
    $('roomDetails').onclick=()=>{$('roomSheet').showModal();load();};
    $('roomReload').onclick=()=>request();
    $('roomCalc').onclick=()=>{$('roomSheet').close();$('budget').showModal();};
    $('pageSizes').onclose=()=>pageRequest?.abort();
    $('editor').onclose=()=>reset('edit');
    $('check').addEventListener('close',()=>{receiptID=null;});
    setInterval(()=>{if (state && !busy && !document.hidden) load();},60000);
    document.addEventListener('visibilitychange',()=>{if (!document.hidden && state && !busy) load();});
  }
  return {init,load,clear,draw,preview,redraw,receipt,pages,target};
})();
