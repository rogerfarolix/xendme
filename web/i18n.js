// Traductions : français par défaut, anglais si le navigateur n'est pas en français.
const langue = (navigator.language || 'fr').toLowerCase().startsWith('fr') ? 'fr' : 'en';
let textes = {};
function t(cle, vars) {
  let s = textes[cle] || cle;
  for (const k in vars || {}) s = s.replace('{' + k + '}', vars[k]);
  return s;
}
const pret = fetch('i18n/' + langue + '.json').then(r => r.json()).then(j => {
  textes = j;
  document.documentElement.lang = langue;
  document.querySelectorAll('[data-t]').forEach(e => { e.textContent = t(e.dataset.t); });
});
