// Fichiers que le PC met à disposition. Ce suivi sert aussi à prévenir si le PC ne répond plus.
const blocPC = document.getElementById('blocPC');
const listePC = document.getElementById('partages');
let signature = '', echecs = 0, minuteur;

async function suivrePC() {
  let r;
  try {
    r = await fetch('api/partages');
  } catch (e) {
    if (++echecs >= 3) bandeau(t('tel.injoignable'));
    return;
  }
  if (r.status === 404) { bandeau(t('tel.expire')); clearInterval(minuteur); return; }
  if (!r.ok) return;
  if (echecs >= 3) bandeau('');
  echecs = 0;
  const l = await r.json();
  const sig = l.map(p => p.id).join(',');
  if (sig === signature) return;
  signature = sig;
  blocPC.hidden = !l.length;
  listePC.replaceChildren(...l.map(p => {
    const d = carte(p.nom, taille(p.taille));
    d.classList.add('ligne');
    const a = document.createElement('a');
    a.className = 'petit';
    a.href = 'partages/' + p.id + '/' + encodeURIComponent(p.nom);
    a.download = p.nom;
    a.textContent = t('tel.telecharger');
    d.append(a);
    return d;
  }));
}

pret.then(() => {
  document.getElementById('aideTelechargement').textContent =
    t(/iPhone|iPad|iPod/.test(navigator.userAgent) ? 'tel.aideIos' : 'tel.aideAndroid');
  suivrePC();
  minuteur = setInterval(suivrePC, 2000);
});
