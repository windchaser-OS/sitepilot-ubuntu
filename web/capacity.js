'use strict';
(() => {
  const byId = id => document.getElementById(id);
  const box = byId('budget');
  const groups = byId('groups');
  const fields = ['nSites','siteMiB','pageMiB','dailyPV','peakPV'];
  // MiB are binary. ISPs quote bandwidth in decimal megabits per second.
  function estimate() {
    let sites=0, files=0, maxSite=0, daily=0, peak=0;
    let error = [...box.querySelectorAll('input')].some(i => !i.validity.valid) ? t('badInput') : '';
    for (const row of groups.children) {
      const [count,size,page,views,rate] = [...row.querySelectorAll('input')].map(i => i.valueAsNumber);
      sites += count;
      files += size*count;
      maxSite = Math.max(maxSite,size);
      daily += count*views*page;
      peak += rate*page;
      if (size>100) error = t('expandedZip');
    }
    if (sites>200) error = t('limitSites');
    byId('budgetError').textContent = error;
    byId('figures').hidden = !!error;
    if (error) return;
    const format = n => n.toLocaleString(lang,{maximumFractionDigits:2});
    const base = sites<=10 ? 1 : sites<=100 ? 2 : 4;
    const cpu = sites<=50 ? 1 : 2;
    const ram = base+byId('appRAM').valueAsNumber;
    const disk = byId('otherDisk').valueAsNumber+(files*2+maxSite+64)/1024;
    byId('compute').textContent = cpu+' vCPU · '+format(ram)+' GiB';
    byId('disk').textContent = Math.ceil(disk*1.3)+' GiB';
    byId('monthly').textContent = format(daily*30/1024)+' GiB';
    byId('bandwidth').textContent = format(peak*8*1048576/1000000*1.3)+' Mbps';
    byId('diskDetail').textContent = t('diskDetail',(files*2/1024).toLocaleString(lang,{maximumFractionDigits:4}));
  }
  function labelRows() {
    for (const row of groups.children) {
      row.querySelectorAll('span').forEach((s,i) => s.textContent=t(fields[i])+(i===1||i===2?' (MiB)':''));
      row.querySelector('button').setAttribute('aria-label',t('remove'));
      row.querySelector('button').hidden = groups.children.length===1;
    }
    estimate();
  }
  function addRow(values) {
    const row = document.createElement('div');
    row.className='budgetGroup';
    values.forEach((value,i) => {
      const cell = document.createElement('label');
      const input = document.createElement('input');
      input.type='number';
      input.required=true;
      input.min=i===0?'1':'0';
      input.max=['200','100','1000000','1000000000000','1000000000'][i];
      input.step=i===0||i===3?'1':'any';
      input.value=value;
      cell.append(document.createElement('span'),input);
      row.append(cell);
    });
    const remove = document.createElement('button');
    remove.textContent='−';
    remove.className='danger';
    remove.onclick=() => { row.remove(); labelRows(); };
    row.append(remove);
    groups.append(row);
    labelRows();
  }
  function reset() {
    groups.replaceChildren();
    byId('appRAM').value=0;
    byId('otherDisk').value=20;
    addRow([10,10,2,100,3]);
  }
  byId('calculator')?.addEventListener('click',() => box.showModal());
  byId('addGroup').onclick=() => addRow([1,1,0.25,100,1]);
  byId('resetGroups').onclick=reset;
  box.oninput=estimate;
  document.addEventListener('sitepilotlanguage', labelRows);
  reset();
})();
