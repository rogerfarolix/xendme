const recus = document.getElementById('recus');
const enCours = document.getElementById('enCours');
const form = document.getElementById('formDossier');
const champ = document.getElementById('champDossier');
let vus = -1, dossier = '';

function mo(n) { return Math.max(1, Math.round(n / 1e6)) + ' Mo'; }

function carte(texte) {
  const d = document.createElement('div');
  d.className = 'fichier';
  const n = document.createElement('div');
  n.className = 'nom';
  n.textContent = texte;
  d.append(n);
  return d;
}

async function rafraichir() {
  try {
    const r = await fetch('api/etat');
    if (!r.ok) throw new Error(r.status);
    const e = await r.json();
    document.getElementById('url').textContent = e.url;
    dossier = e.dossier;
    document.getElementById('dossier').textContent = e.dossier;

    document.getElementById('blocEnCours').hidden = !e.enCours.length;
    enCours.replaceChildren(...e.enCours.map(f => {
      const d = carte(f.nom + ' · ' + mo(f.recu) + ' / ' + mo(f.taille));
      d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div>');
      d.querySelector('i').style.width = (100 * f.recu / f.taille) + '%';
      return d;
    }));

    const sigPartages = e.partages.map(p => p.id).join(',');
    if (sigPartages !== window.sigPartages) { window.sigPartages = sigPartages; afficherPartages(e.partages); }

    if (e.recus.length !== vus) {
      vus = e.recus.length;
      recus.replaceChildren();
      if (!vus) { const p = document.createElement('p'); p.textContent = t('pc.aucun'); recus.append(p); }
      for (const f of [...e.recus].reverse()) recus.append(carte(f.nom + ' · ' + mo(f.taille)));
    }
  } catch (err) {
    vus = -1;
    recus.replaceChildren();
    const p = document.createElement('p'); p.className = 'ko'; p.textContent = t('pc.ferme'); recus.append(p);
  }
}

document.getElementById('ouvrir').onclick = () => fetch('api/ouvrir', { method: 'POST' });
document.getElementById('changer').onclick = () => {
  form.hidden = !form.hidden;
  if (!form.hidden) { champ.value = dossier; champ.focus(); }
};
form.onsubmit = async ev => {
  ev.preventDefault();
  const r = await fetch('api/dossier', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ dossier: champ.value }) });
  document.getElementById('dossierKo').hidden = r.ok;
  if (r.ok) { form.hidden = true; rafraichir(); }
};
pret.then(() => { rafraichir(); setInterval(rafraichir, 1000); });
