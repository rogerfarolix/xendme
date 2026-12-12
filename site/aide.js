// Fenêtre d'aide affichée quand on télécharge la version Windows : le téléchargement part normalement,
// et la fenêtre montre, étape par étape, quoi faire devant les avertissements de Windows.
(function () {
  var d = document.getElementById('aideWindows');
  if (!d || typeof d.showModal !== 'function') return;
  var etapes = d.querySelectorAll('.etape-aide');
  var points = d.querySelectorAll('.aide-points li');
  var prec = d.querySelector('[data-precedent]');
  var suiv = d.querySelector('[data-suivant]');
  var n = 0;

  function montrer(i) {
    n = Math.max(0, Math.min(etapes.length - 1, i));
    etapes.forEach(function (e, k) { e.classList.toggle('actif', k === n); });
    points.forEach(function (p, k) { p.classList.toggle('actif', k <= n); });
    prec.hidden = n === 0;
    suiv.textContent = n === etapes.length - 1 ? suiv.dataset.fin : suiv.dataset.suite;
  }

  document.querySelectorAll('a[data-aide="windows"]').forEach(function (a) {
    // Pas de preventDefault : le lien télécharge le fichier, la fenêtre s'ouvre en même temps.
    a.addEventListener('click', function () { montrer(0); d.showModal(); });
  });
  prec.addEventListener('click', function () { montrer(n - 1); });
  suiv.addEventListener('click', function () { if (n === etapes.length - 1) d.close(); else montrer(n + 1); });
  d.querySelector('[data-fermer]').addEventListener('click', function () { d.close(); });
  // Un clic sur le fond sombre, hors de la fenêtre, la ferme.
  d.addEventListener('click', function (e) { if (e.target === d) d.close(); });
  d.addEventListener('keydown', function (e) {
    if (e.key === 'ArrowRight') montrer(n + 1);
    if (e.key === 'ArrowLeft') montrer(n - 1);
  });
})();
