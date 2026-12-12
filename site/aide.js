// Fenêtre d'aide de la version Windows : le clic sur Télécharger ouvre d'abord le guide (quoi faire devant
// les avertissements de Windows), et le fichier ne se télécharge qu'au dernier bouton, « J'ai compris ».
// Sans JavaScript ou sans <dialog>, le lien télécharge directement.
(function () {
  var d = document.getElementById('aideWindows');
  if (!d || typeof d.showModal !== 'function') return;
  var etapes = d.querySelectorAll('.etape-aide');
  var points = d.querySelectorAll('.aide-points li');
  var prec = d.querySelector('[data-precedent]');
  var suiv = d.querySelector('[data-suivant]');
  var n = 0;
  var fichier = '';

  function montrer(i) {
    n = Math.max(0, Math.min(etapes.length - 1, i));
    etapes.forEach(function (e, k) { e.classList.toggle('actif', k === n); });
    points.forEach(function (p, k) { p.classList.toggle('actif', k <= n); });
    prec.hidden = n === 0;
    suiv.textContent = n === etapes.length - 1 ? suiv.dataset.fin : suiv.dataset.suite;
  }

  document.querySelectorAll('a[data-aide="windows"]').forEach(function (a) {
    a.addEventListener('click', function (e) {
      e.preventDefault();
      fichier = a.href;
      montrer(0);
      d.showModal();
    });
  });
  prec.addEventListener('click', function () { montrer(n - 1); });
  suiv.addEventListener('click', function () {
    if (n < etapes.length - 1) { montrer(n + 1); return; }
    d.close();
    // Le serveur répond en pièce jointe : le navigateur télécharge sans quitter la page.
    if (fichier) location.href = fichier;
  });
  d.querySelector('[data-fermer]').addEventListener('click', function () { d.close(); });
  // Un clic sur le fond sombre, hors de la fenêtre, la ferme.
  d.addEventListener('click', function (e) { if (e.target === d) d.close(); });
  d.addEventListener('keydown', function (e) {
    if (e.key === 'ArrowRight') montrer(n + 1);
    if (e.key === 'ArrowLeft') montrer(n - 1);
  });
})();
