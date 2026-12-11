// Fichiers que le PC met à disposition. Ce suivi sert aussi à prévenir si le PC ne répond plus.
const listePC = document.getElementById('partages');
const compteur = document.getElementById('compteur');
let signature = null, echecs = 0, minuteur;

async function suivrePC() {
  let r;
  try {
    r = await fetch('api/partages');
  } catch (e) {
    if (++echecs >= 3) { bandeau(t('tel.injoignable')); document.getElementById('connexion').className = 'statut'; }
    return;
  }
  if (r.status === 404) { bandeau(t('tel.expire')); document.getElementById('connexion').className = 'statut'; clearInterval(minuteur); return; }
  if (!r.ok) return;
  if (echecs >= 3) { bandeau(''); document.getElementById('connexion').className = 'statut ok'; }
  echecs = 0;
  const l = await r.json();
  const sig = l.map(p => p.id).join(',');
  if (sig === signature) return;
  // Un nouveau fichier du PC, pendant que rien ne part : on l'affiche tout de suite.
  const nouveau = signature !== null && l.some(p => !signature.split(',').includes(p.id));
  signature = sig;
  compteur.hidden = !l.length;
  compteur.textContent = l.length;
  if (nouveau && !envoisEnCours) montrer('ongletRecevoir');
  listePC.replaceChildren(...(l.length ? l.map(p => {
    const d = carte(p.nom, taille(p.taille));
    d.classList.add('ligne');
    const a = document.createElement('a');
    a.className = 'petit';
    a.href = 'partages/' + p.id + '/' + encodeURIComponent(p.nom);
    a.download = p.nom;
    a.textContent = t('tel.telecharger');
    d.append(a);
    return d;
  }) : [vide(t('tel.aucunDuPC'))]));
}

pret.then(async () => {
  document.getElementById('aideTelechargement').textContent =
    t(/iPhone|iPad|iPod/.test(navigator.userAgent) ? 'tel.aideIos' : 'tel.aideAndroid');
  try {
    const i = await (await fetch('api/infos')).json();
    document.getElementById('connexion').textContent = t('tel.connecteA', { pc: i.pc });
  } catch (e) {}
  suivrePC();
  minuteur = setInterval(suivrePC, 2000);
});
