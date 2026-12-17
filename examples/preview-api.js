'use strict';
// This adapter is used only by the standalone preview. It never opens files or a network connection.
const previewState = {
  Revision: 1, Edge: true, Ports:[3000,3001,8000,8080],
  Sites:[
    {ID:'home',Domains:['home.test','www.home.test'],Port:0,Previous:'v1',Current:'v2'},
    {ID:'blog',Domains:['blog.test'],Port:0,Current:'v1'},
    {ID:'app',Domains:['api.test'],Port:3001}
  ].map(s=>({...s,HTTP:true,Enabled:true,Updated:new Date().toISOString()}))
};
async function previewRequest(path, options) {
  const json = value => new Response(JSON.stringify(value), {status:200});
  const reject = (key,...args) => new Response(t(key,...args), {status:400});
  if (path.startsWith('/api?applications=')) return json([3001]);
  if (path.startsWith('/api?verify=')) return json({
    Match:false,Message:t('offline'),DNS:''
  });
  if (!options.body) return json(previewState);
  const fields = JSON.parse(options.body.get('change'));
  const sites = previewState.Sites;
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
      break;
    case 'toggle':
      current.Enabled=!current.Enabled;
      break;
    case 'rollback':
      if (!current.Previous) return reject('noPrevious');
      [current.Current,current.Previous]=[current.Previous,current.Current];
      break;
    default: return reject('unknownAction');
  }
  previewState.Revision=next;
  return json(previewState);
}
