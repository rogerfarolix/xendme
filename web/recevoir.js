// Fichiers que le PC met à disposition : la liste se met à jour toute seule.
const blocPC = document.getElementById('blocPC');
const listePC = document.getElementById('partages');
let signature = '';

async function suivrePC() {
  try {
    const r = await fetch('api/partages');
    if (!r.ok) return;
    const l = await r.json();
    const sig = l.map(p => p.id).join(',');
    if (sig === signature) return;
    signature = sig;
    blocPC.hidden = !l.length;
    listePC.replaceChildren(...l.map(p => {
      const d = document.createElement('div');
      d.className = 'fichier ligne';
      const n = document.createElement('div');
      n.className = 'nom';
      n.textContent = p.nom + ' · ' + mo(p.taille);
      const a = document.createElement('a');
      a.className = 'petit';
      a.href = 'partages/' + p.id + '/' + encodeURIComponent(p.nom);
      a.download = p.nom;
      a.textContent = t('tel.telecharger');
      d.append(n, a);
      return d;
    }));
  } catch (e) { /* PC injoignable : on réessaie au prochain tour */ }
}

pret.then(() => {
  document.getElementById('aideTelechargement').textContent =
    t(/iPhone|iPad|iPod/.test(navigator.userAgent) ? 'tel.aideIos' : 'tel.aideAndroid');
  suivrePC();
  setInterval(suivrePC, 2000);
});
