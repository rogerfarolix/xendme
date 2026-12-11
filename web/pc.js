const recus = document.getElementById('recus');
let vus = -1;

async function rafraichir() {
  try {
    const r = await fetch('api/etat');
    if (!r.ok) throw new Error(r.status);
    const e = await r.json();
    document.getElementById('url').textContent = e.url;
    document.getElementById('dossier').textContent = e.dossier;
    if (e.recus.length !== vus) {
      vus = e.recus.length;
      recus.replaceChildren();
      if (!vus) { const p = document.createElement('p'); p.textContent = t('pc.aucun'); recus.append(p); }
      for (const f of [...e.recus].reverse()) {
        const d = document.createElement('div');
        d.className = 'fichier';
        d.textContent = f.nom + ' · ' + Math.max(1, Math.round(f.taille / 1e6)) + ' Mo';
        recus.append(d);
      }
    }
  } catch (err) {
    recus.replaceChildren();
    const p = document.createElement('p'); p.className = 'ko'; p.textContent = t('pc.ferme'); recus.append(p);
  }
}
pret.then(() => { rafraichir(); setInterval(rafraichir, 1500); });
