const recus = document.getElementById('recus');
const enCours = document.getElementById('enCours');
const form = document.getElementById('formDossier');
const champ = document.getElementById('champDossier');
const carte3d = document.getElementById('carte3d');
let vus = -1, dossier = '', sigPartages = null, telephoneAvant = false;
const chronos = new Map(); // vitesse de chaque envoi en cours, par nom

document.querySelector('.verso .coche').insertAdjacentHTML('beforeend', ICONE_COCHE);

function heure(iso) {
  return new Date(iso).toLocaleTimeString(langue, { hour: '2-digit', minute: '2-digit' });
}

// La carte QR se retourne quand un téléphone se connecte, et revient sur demande.
function retourner(versConnecte) {
  carte3d.classList.toggle('retournee', versConnecte);
  carte3d.querySelector('.verso').setAttribute('aria-hidden', String(!versConnecte));
  carte3d.querySelector('.recto').setAttribute('aria-hidden', String(versConnecte));
}
document.getElementById('revoirQR').onclick = () => retourner(false);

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
  majAJour(e);
  document.getElementById('url').textContent = e.url;
  const statut = document.getElementById('statut');
  statut.textContent = t(e.telephone ? 'pc.connecte' : 'pc.attente');
  statut.className = 'statut' + (e.telephone ? ' ok' : '');
  if (e.telephone && !telephoneAvant) retourner(true);
  telephoneAvant = e.telephone;

  dossier = e.dossier;
  document.getElementById('dossier').textContent = e.dossier;
  document.getElementById('dossier').title = e.dossier;
  const libre = document.getElementById('libre');
  libre.hidden = e.libre < 0;
  libre.textContent = t(e.libre < 1e9 ? 'pc.peuDePlace' : 'pc.libre', { taille: taille(e.libre) });
  libre.className = 'libre' + (e.libre >= 0 && e.libre < 1e9 ? ' ko' : '');

  enCours.replaceChildren(...e.enCours.map(f => {
    if (!chronos.has(f.nom)) chronos.set(f.nom, new Chrono());
    const v = chronos.get(f.nom).mesure(f.recu);
    const d = carte(f.nom, taille(f.recu) + ' / ' + taille(f.taille));
    d.style.animation = 'none';
    progression(d, f.recu / f.taille, v > 0 ? debit(v) + '  ' + t('temps.reste', { duree: duree((f.taille - f.recu) / v) }) : '');
    return d;
  }));

  if (e.totalRecus !== vus) {
    const premier = vus < 0;
    const avant = Math.max(vus, 0);
    vus = e.totalRecus;
    recus.replaceChildren();
    if (!vus) recus.append(vide(t('pc.aucun')));
    const liste = [...e.recus].reverse();
    liste.forEach((f, i) => {
      const d = carte(f.nom, taille(f.taille), heure(f.quand));
      if (f.verifie) d.append(badge(t(f.verifie === 'identique' ? 'pc.identique' : 'pc.different'), f.verifie === 'identique'));
      if (f.programme) d.append(badge(t('pc.programme'), false));
      // Les fichiers arrivés depuis le dernier passage entrent avec leur pastille animée.
      if (!premier && i < vus - avant) d.classList.add('nouveau');
      else d.style.animation = 'none';
      recus.append(d);
    });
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

// Mises à jour : bandeau si le site annonce une version plus récente, numéro de version et réglage en bas.
const verifMaj = document.getElementById('verifMaj');
function majAJour(e) {
  const maj = document.getElementById('maj');
  maj.hidden = !e.miseAJour;
  if (e.miseAJour) document.getElementById('majTitre').textContent = t('pc.majTitre', { version: e.miseAJour });
  document.getElementById('version').textContent = e.version ? 'XendMe ' + e.version : '';
  if (document.activeElement !== verifMaj) verifMaj.checked = e.verifierMiseAJour;
}
document.getElementById('majOuvrir').onclick = () => fetch('api/site', { method: 'POST' });
verifMaj.onchange = async () => {
  const r = await fetch('api/reglages', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ verifierMiseAJour: verifMaj.checked }) });
  if (!r.ok) verifMaj.checked = !verifMaj.checked;
  rafraichir();
};
