'use strict';

// Read only the ZIP directory for the local preview. Never inflate, parse or
// navigate to untrusted HTML in the panel. Go validates the archive at publish.
const siteFiles = (() => {
  const MiB=1048576;
  const fail = code => { throw Error(code); };
  const bytes = (n,precision=2) => {
    if (!Number.isFinite(n) || n<0) return '—';
    const units=['B','KiB','MiB','GiB','TiB','PiB'];
    let i=0;
    while (i<units.length-1 && n>=1024) {n/=1024;i++;}
    return n.toLocaleString(lang,{maximumFractionDigits:precision})+' '+units[i];
  };
  function archive(buffer) {
    const view=new DataView(buffer);
    const u16=i=>view.getUint16(i,true), u32=i=>view.getUint32(i,true);
    const valid=i=>i>=0 && i+22<=view.byteLength && u32(i)===0x06054b50 && i+22+u16(i+20)===view.byteLength;
    let end=view.byteLength-22;
    const start=Math.max(0,end-65535);
    while (end>=start && !valid(end)) end--;
    if (end<start || u32(end+4)!==0 || u16(end+8)!==u16(end+10)) fail('badZip');
    const count=u16(end+10), length=u32(end+12);
    let offset=u32(end+16);
    if (count>3000 || length+offset!==end) fail('badZip');
    const entries=[];
    const decoder=new TextDecoder('utf-8',{fatal:true,ignoreBOM:true});
    for (let i=0;i<count;i++) {
      if (offset+46>end || u32(offset)!==0x02014b50 || u16(offset+8)&1 ||
          ![0,8].includes(u16(offset+10))) fail('badZip');
      const size=u32(offset+24), n=u16(offset+28), mode=u32(offset+38)>>>16;
      const next=offset+46+n+u16(offset+30)+u16(offset+32);
      if (!n || next>end || u32(offset+42)>=end) fail('badZip');
      const name=decoder.decode(new Uint8Array(buffer,offset+46,n));
      const parts=name.replace(/\/$/,'').split('/');
      if (n>1024 || /[\\:\0]/.test(name) || parts.some(p=>!p||p==='.'||p==='..') ||
          ![0,0x4000,0x8000].includes(mode&0xf000)) fail('unsafeZip');
      if (parts.some(p=>p.startsWith('.')||p.toUpperCase()==='__MACOSX')) fail('hiddenZip');
      if (!name.endsWith('/') && (mode&0xf000)!==0x4000) entries.push({name,size});
      offset=next;
    }
    if (offset!==end) fail('badZip');
    const root=entries[0]?.name.split('/')[0]+'/';
    if (entries.every(f=>f.name.startsWith(root))) {
      for (const f of entries) f.name=f.name.slice(root.length);
    }
    return entries;
  }
  async function inspect(file,block=4096) {
    if (!file.size || file.size>32*MiB) fail('badSize');
    let entries;
    if (/\.html?$/i.test(file.name)) entries=[{name:'index.html',size:file.size}];
    else if (/\.zip$/i.test(file.name)) entries=archive(await file.arrayBuffer());
    else fail('badFile');
    const dirs=new Set(['']), names=new Set(), pages=[];
    let total=0,alloc=0;
    for (const {name,size} of entries) {
      if (names.has(name) || dirs.has(name)) fail('badZip');
      names.add(name);
      total+=size;
      if (total>100*MiB) fail('expandedZip');
      alloc+=Math.max(1,Math.ceil(size/block))*block;
      if (/\.html?$/i.test(name)) pages.push({Path:name,Bytes:size});
      let p=name.lastIndexOf('/');
      while (p>0) {
        const dir=name.slice(0,p);
        if (names.has(dir)) fail('badZip');
        if (dirs.has(dir)) break;
        dirs.add(dir);
        if (dirs.size>12000) fail('badZip');
        p=name.lastIndexOf('/',p-1);
      }
    }
    if (!pages.some(p=>p.Path==='index.html' && p.Bytes>0)) fail('missingIndex');
    pages.sort((a,b)=>b.Bytes-a.Bytes || a.Path.localeCompare(b.Path));
    return {Upload:file.size,Bytes:total,Allocated:alloc+dirs.size*block,
      Entries:dirs.size+names.size,Files:names.size,Pages:pages.length,Details:pages};
  }

  // The server provides already adjusted budgets. For a new site, subtract
  // one of the identical slots. An edit keeps its own slot and first version.
  function project(report,sample,editID,creating=false) {
    if (!report?.Budget || report.Reason==='unknown' || report.Incomplete || !sample?.Allocated) return {count:null,reason:'unknown'};
    const b=report.Budget,h=report.Host,old=report.Sizes[editID];
    let disk=b.Disk-Math.max(b.Largest,sample.Allocated);
    let items=b.Inodes-Math.max(b.MostEntries,sample.Entries);
    if (old) {
      // Subtract the net change in retained bytes and rollback reserves.
      const delta=k=>sample[k]+Math.max(0,sample[k]-old.Current[k])-Math.max(old.Previous[k],old.Current[k]);
      disk-=delta('Allocated');
      items-=delta('Entries');
    }
    const counts={limit:b.Slots,cpu:b.CPU,memory:b.RAM,
      disk:Math.max(0,Math.floor(disk/(2*sample.Allocated+h.Block)))};
    if (h.Inodes>0) counts.inodes=Math.max(0,Math.floor(items/(2*sample.Entries+1)));
    const reason=Object.keys(counts).reduce((a,b)=>counts[a]<=counts[b]?a:b);
    if (!Number.isFinite(counts[reason])) return {count:null,reason:'unknown'};
    return {count:Math.max(0,counts[reason]-(creating && !editID?1:0)),reason,counts};
  }
  function replaceOne(current,pages,path,upload,block=4096) {
    const old=pages.find(p=>p.Path===path);
    if (!old) fail('invalidPage');
    const total=current.Bytes-old.Bytes+upload.Bytes;
    if (total>100*MiB) fail('expandedZip');
    const allocation=Math.max(1,Math.ceil(old.Bytes/block))*block;
    const details=pages.map(p=>({Path:p.Path,Bytes:p===old?upload.Bytes:p.Bytes}));
    details.sort((a,b)=>b.Bytes-a.Bytes || a.Path.localeCompare(b.Path));
    return {...current,Upload:upload.Upload,Bytes:total,Details:details,
      Allocated:current.Allocated-allocation+upload.Allocated-block};
  }
  return {inspect,project,bytes,replaceOne};
})();
