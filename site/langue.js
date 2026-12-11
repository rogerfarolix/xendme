// Première visite : un navigateur qui n'est pas en français va vers la version anglaise.
// Un choix fait dans le pied de page est retenu et passe avant.
(function () {
  try {
    document.querySelectorAll('[data-langue]').forEach(function (a) {
      a.addEventListener('click', function () { localStorage.setItem('langue', a.dataset.langue); });
    });
    var choix = localStorage.getItem('langue');
    var fr = (navigator.language || 'fr').toLowerCase().indexOf('fr') === 0;
    var page = document.documentElement.lang;
    if (!choix && page === 'fr' && !fr) location.replace('/en/');
  } catch (e) {}
})();
