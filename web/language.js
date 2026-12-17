'use strict';

// Bundled by the server. No translation service or third-party scripts.
const supported = ['zh','en','es','fr','de','pt','ru','ja','ko','ar'];
const dictionary = sitepilotLocales;
const preferences = storage => ({
  get(key) { try { return window[storage].getItem(key); } catch { return null; } },
  set(key,value) { try { window[storage].setItem(key,value); } catch { /* local files may disallow storage */ } },
  remove(key) { try { window[storage].removeItem(key); } catch {} }
});
const settings = preferences('localStorage');
const session = preferences('sessionStorage');
const languageKey = 'sitepilot-language';
let lang = settings.get(languageKey);
if (!supported.includes(lang)) lang = 'zh';
const t = (key,...params) => (dictionary[lang][key] ?? dictionary.zh[key] ?? key)
  .replace(/\{(\d+)\}/g, (_,index) => String(params[index] ?? ''));
const apiHeaders = token => ({Authorization:'Bearer '+token,'X-SitePilot-Language':lang});
const languages = [...document.querySelectorAll('.language select')];
for (const select of languages) {
  for (const code of supported) {
    const option = new Option(dictionary[code].language,code);
    option.lang = code;
    option.dir = 'auto';
    select.add(option);
  }
  select.onchange = () => {
    lang = select.value;
    settings.set(languageKey,lang);
    translatePage();
    document.dispatchEvent(new Event('sitepilotlanguage'));
  };
}
function translatePage() {
  document.documentElement.lang = lang === 'zh' ? 'zh-CN' : lang;
  document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr';
  for (const select of languages) select.value = lang;
  document.querySelectorAll('[data-msg]').forEach(node => {
    const text = [...node.childNodes].find(n => n.nodeType === Node.TEXT_NODE && n.data.trim());
    if (text) text.data = text.data.replace(/\S[\s\S]*\S|\S/, () => t(node.dataset.msg));
  });
  for (const attr of ['title','aria-label','placeholder']) {
    document.querySelectorAll('[data-'+attr+']').forEach(node =>
      node.setAttribute(attr,t(node.getAttribute('data-'+attr))));
  }
}
translatePage();
