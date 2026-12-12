// Affiche le nombre de téléchargements, lu dans /telechargements.json (même site).
// Ce fichier est mis à jour toutes les heures par le serveur depuis GitHub : le navigateur n'interroge jamais GitHub.
(function () {
  var p = document.querySelector('[data-compteur]');
  if (!p || !window.fetch) return;
  fetch('/telechargements.json', { cache: 'no-cache' })
    .then(function (r) { return r.ok ? r.json() : null; })
    .then(function (d) {
      if (!d || typeof d.total !== 'number' || d.total < 1) return;
      var n = d.total.toLocaleString(document.documentElement.lang);
      p.textContent = (d.total === 1 ? p.dataset.un : p.dataset.plusieurs).replace('{n}', n);
      p.hidden = false;
    })
    .catch(function () {});
})();
