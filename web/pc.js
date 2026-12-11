const recus = document.getElementById('recus');
const enCours = document.getElementById('enCours');
const form = document.getElementById('formDossier');
const champ = document.getElementById('champDossier');
let vus = -1, dossier = '', sigPartages = null;

function heure(iso) {
  return new Date(iso).toLocaleTimeString(langue, { hour: '2-digit', minute: '2-digit' });
}

async function rafraichir() {
  let e;
  try {
    const r = await fetch('api/etat');
    if (!r.ok) throw new Error(r.status);
    e = await r.json();
  } catch (err) {
    bandeau(t('pc.ferme'));
    document.getElementById('statut').textContent = '';
    return;
  }
  bandeau('');
  document.getElementById('url').textContent = e.url;
  const statut = document.getElementById('statut');
  statut.textContent = t(e.telephone ? 'pc.connecte' : 'pc.attente');
  statut.className = 'statut' + (e.telephone ? ' ok' : '');

  dossier = e.dossier;
  document.getElementById('dossier').textContent = e.dossier;
  const libre = document.getElementById('libre');
  libre.hidden = e.libre < 0;
  libre.textContent = t(e.libre < 1e9 ? 'pc.peuDePlace' : 'pc.libre', { taille: taille(e.libre) });
  libre.className = 'libre' + (e.libre >= 0 && e.libre < 1e9 ? ' ko' : '');

  enCours.replaceChildren(...e.enCours.map(f => {
    const d = carte(f.nom, taille(f.recu) + ' / ' + taille(f.taille));
    barre(d, f.recu / f.taille);
    return d;
  }));

  if (e.totalRecus !== vus) {
    vus = e.totalRecus;
    recus.replaceChildren();
    if (!vus) recus.append(vide(t('pc.aucun')));
    for (const f of [...e.recus].reverse()) {
      const d = carte(f.nom, taille(f.taille) + ' · ' + heure(f.quand));
      if (f.verifie) {
        const v = document.createElement('div');
        v.className = 'etat ' + (f.verifie === 'identique' ? 'ok' : 'ko');
        v.textContent = t(f.verifie === 'identique' ? 'pc.identique' : 'pc.different');
        d.append(v);
      }
      recus.append(d);
    }
  }

  const sig = e.partages.map(p => p.id).join(',');
  if (sig !== sigPartages) { sigPartages = sig; afficherPartages(e.partages); }
}

document.getElementById('ouvrir').onclick = () => fetch('api/ouvrir', { method: 'POST' });
document.getElementById('changer').onclick = () => {
  form.hidden = !form.hidden;
  document.getElementById('dossierKo').hidden = true;
  if (!form.hidden) { champ.value = dossier; champ.focus(); champ.select(); }
};
form.onsubmit = async ev => {
  ev.preventDefault();
  const r = await fetch('api/dossier', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ dossier: champ.value }) });
  document.getElementById('dossierKo').hidden = r.ok;
  if (r.ok) { form.hidden = true; rafraichir(); }
};
pret.then(() => { rafraichir(); setInterval(rafraichir, 1000); });
