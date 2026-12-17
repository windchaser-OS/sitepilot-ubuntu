'use strict';
// Local preview only. Keep directory metadata in memory. Never send files.
const previewState = {
  Revision: 1, Edge: true, Ports:[3000,3001,8000,8080],
  Sites:[
    {ID:'home',Domains:['home.test','www.home.test'],Port:0,Previous:'v1',Current:'v2'},
    {ID:'blog',Domains:['blog.test'],Port:0,Current:'v1'},
    {ID:'app',Domains:['api.test'],Port:3001}
  ].map(s=>({...s,HTTP:true,Enabled:true,Updated:new Date().toISOString()}))
};
const mockRelease=(mb)=>({Bytes:mb*1048576,Files:2,Entries:3,Pages:1,
  Allocated:mb*1048576+4096,Details:[{Path:'index.html',Bytes:20480,LocalBytes:mb*1048576}]});
const previewSizes={
  home:{Current:mockRelease(10),Previous:mockRelease(8)},
  blog:{Current:mockRelease(4),Previous:{Allocated:0,Bytes:0,Entries:0}}
};
const previewSummary=({Details:_,...metadata})=>metadata;
const previewEvents=[];
function previewLog(action,domain,ok=true) {
  previewEvents.unshift({Action:action,Domain:domain,At:new Date().toISOString(),Revision:previewState.Revision,OK:ok});
  previewEvents.splice(50);
}
function previewRoom() {
  // Fixed simulated host. Its usage changes with each retained release.
  const sites=previewState.Sites,used=sites.length,slot=200-used;
  const Host={CPUs:2,Block:4096,Memory:4*2**30,Available:2.8*2**30,Disk:32*2**30,Free:8*2**30,Inodes:2000000,FreeInodes:1600000};
  const sample={Bytes:0,Entries:0,Allocated:0,Pages:0,Files:0},Sizes={};
  let largest=0,most=0,reserve=0,unwritten=0;
  for (const site of sites.filter(s=>!s.Port)) {
    const {Current:c,Previous:p}=previewSizes[site.ID];
    Sizes[site.ID]={Current:previewSummary(c),Previous:previewSummary(p)};
    for (const key of Object.keys(sample)) sample[key]+=c[key];
    Host.Free-=c.Allocated+p.Allocated+Host.Block;
    Host.FreeInodes-=c.Entries+p.Entries+1;
    largest=Math.max(largest,c.Allocated);
    most=Math.max(most,c.Entries);
    reserve+=Math.max(0,c.Allocated-p.Allocated);
    unwritten+=Math.max(0,c.Entries-p.Entries);
  }
  const n=Object.keys(Sizes).length;
  if (n) for (const key of Object.keys(sample)) sample[key]=Math.ceil(sample[key]/n);
  else Object.assign(sample,previewSummary(mockRelease(10)));
  const Budget={Slots:slot,CPU:slot,RAM:slot,Disk:Host.Free-Host.Disk*.15-64*1048576-reserve,
    Inodes:Host.FreeInodes-Host.Inodes*.05-unwritten,Largest:largest,MostEntries:most};
  const info={Revision:previewState.Revision,Used:used,Limit:200,Host,Sample:sample,Static:n,Budget,Sizes,Demo:true};
  const result=siteFiles.project(info,sample);
  return {...info,Reason:result.reason,Remaining:result.count};
}
// Deterministic examples, updated in memory only. The report carries a Demo flag.
function previewMonitor(q) {
  const period=q.get('period'),Now=Math.floor(Date.now()/1000);
  const Start=period==='hour'?Now-Now%3600:Now-Now%86400-(period==='week'?6*86400:0);
  const Host=previewRoom().Host;
  const Samples=Array.from({length:21},(_,i)=>{
    const At=Math.floor(Now/3)*3-(20-i)*3,v=At/3;
    return {At,CPU:34+17*Math.sin(v*.71)+12*Math.cos(v*1.77),RAM:Host.Memory,
      UsedRAM:Host.Memory-Host.Available+40000000*Math.sin(v*.47),Disk:Host.Disk,
      UsedDisk:Host.Disk-Host.Free,RX:630000+480000*Math.sin(v*.81),TX:2800000+1760000*Math.cos(v*.55)+800000*Math.sin(v*1.61)};
  });
  const base={home:[1640,7480,18,4096000,1731264100],blog:[731,2300,4,2097152,493210098],app:[0,2819,5,9456000,98304000]};
  const scale=period==='hour'?0.11:period==='week'?6.4:1;
  const Totals={Views:0,Requests:0,Errors:0,Received:0,Sent:0};
  const Sites=previewState.Sites.map(s=>{
    const row={ID:s.ID,Name:s.Domains[0]};
    Object.keys(Totals).forEach((key,i)=>{
      row[key]=Math.round((base[s.ID]?.[i]||0)*scale);
      Totals[key]+=row[key];
    });
    return row;
  });
  const Logs=[];
  for (const [i,[ID,Path,Status,Sent,MS]] of [
    ['home','/',200,28836,4.9],['app','/api/articles',200,1283,18.2],
    ['home','/missing',404,0,.8],['blog','/posts/first',200,18230,3.9],
    ['home','/theme.css',200,3150,2.7],['app','/api/status',502,0,3.1],
    ['home','/about',200,9703,2.3],['blog','/favicon.ico',304,0,.8]
  ].entries()) {
    const site=previewState.Sites.find(s=>s.ID===ID);
    const Host=site?.Domains[i===4&&site.Domains.length>1?1:0];
    if (!site || (q.get('site') && q.get('site')!==ID) || !String(Status).startsWith(q.get('code')||'') ||
        !(Host+' '+Path).toLowerCase().includes((q.get('q')||'').toLowerCase())) continue;
    Logs.push({ID,Host,Method:'GET',Path,Status,Sent,MS,Received:0,Peer:['192.0.2.0/24','2001:db8:2::/48','198.51.100.0/24'][i%3],At:Math.max(Start,Now-4*i)*1000});
  }
  return {Demo:true,Ready:true,Revision:previewState.Revision,Since:Start,Start,Now,Updated:Now,Samples,Sites,Totals,Logs,Matches:Logs.length};
}
async function previewRequest(path, options) {
  const json = value => new Response(JSON.stringify(value), {status:200});
  if (path.startsWith('/api?monitor=1')) return json(previewMonitor(new URLSearchParams(path.split('?')[1])));
  const reject = (key,...args) => new Response(t(key,...args), {status:400});
  if (path==='/api?operations=1') return json({Revision:previewState.Revision,Demo:true,Edge:true,ConfigOK:true,HistoryOK:true,Events:previewEvents});
  if (path==='/api?capacity=1') return json(previewRoom());
  if (path.startsWith('/api?pages=')) {
    const site=previewState.Sites.find(s=>s.ID===path.split('=')[1]);
    return site && !site.Port?json({Current:site.Current,Pages:previewSizes[site.ID].Current.Details}):reject('missingSite');
  }
  if (path.startsWith('/api?applications=')) return json([3001]);
  if (path.startsWith('/api?verify=')) return json({
    Match:false,Message:t('offline'),DNS:''
  });
  if (!options.body) return json(previewState);
  const fields = JSON.parse(options.body.get('change'));
  const sites = previewState.Sites;
  if (fields.Action==='reload') {previewLog('reload','');return json(previewState);}
  const index = sites.findIndex(s=>s.ID===fields.ID);
  if (fields.Action !== 'create' && index<0) return reject('missingSite');
  const current = sites[index];
  const next = previewState.Revision+1;
  switch (fields.Action) {
    case 'create':
    case 'edit': {
      if (!current && sites.length>=200) return reject('limitSites');
      const names = fields.Domains.toLowerCase().trim().split(/[,，\s]+/);
      if (!names[0] || names.length>20) return reject('limitDomains');
      for (const name of names) {
        if (!/^[a-z0-9][a-z0-9.-]*\.[a-z][a-z0-9-]*$/.test(name)) return reject('badDomain',name);
        if (sites.some(s=>s!==current&&s.Domains.includes(name)) || names.indexOf(name)!==names.lastIndexOf(name)) {
          return reject('duplicate',name);
        }
      }
      const updated = {...current,ID:current?.ID || 'demo-'+next,
        Enabled:current?.Enabled ?? true,Domains:names,HTTP:fields.HTTP,
        SPA:fields.SPA,Port:fields.Port||0,Updated:new Date().toISOString()};
      if (!updated.Port) {
        if (options.body.has('file')) {
          let data;
          try {
            data=await siteFiles.inspect(options.body.get('file'));
            if (fields.Page) {
              const c=previewSizes[updated.ID].Current;
              data=siteFiles.replaceOne(c,c.Details,fields.Page,data);
            }
          }
          catch(e) {
            previewLog(fields.Action,names[0],false);
            return reject(Object.hasOwn(dictionary.zh,e.message)?e.message:'badZip');
          }
          previewSizes[updated.ID]={Current:data,Previous:previewSizes[updated.ID]?.Current||{Allocated:0,Entries:0,Bytes:0}};
          updated.Previous=current?.Current;
          updated.Current='v'+next;
        }
        if (!updated.Current) return reject('chooseFile');
      }
      if (current) sites[index]=updated;
      else sites.push(updated);
      break;
    }
    case 'delete':
      if (fields.Domains!==current.Domains[0]) return reject('wrongConfirm');
      sites.splice(index,1);
      delete previewSizes[current.ID];
      break;
    case 'toggle':
      current.Enabled=!current.Enabled;
      break;
    case 'rollback':
      if (!current.Previous) return reject('noPrevious');
      [current.Current,current.Previous]=[current.Previous,current.Current];
      const releases=previewSizes[current.ID];
      [releases.Current,releases.Previous]=[releases.Previous,releases.Current];
      break;
    default: return reject('unknownAction');
  }
  previewState.Revision=next;
  previewLog(fields.Action==='toggle'?(current.Enabled?'enable':'disable'):fields.Action,current?.Domains[0]||fields.Domains);
  return json(previewState);
}
