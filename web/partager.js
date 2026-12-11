// Dépôt de fichiers sur la page du PC pour les rendre visibles sur le téléphone.
const depot = document.getElementById('depot');
const ajout = document.getElementById('ajout');
const zonePartages = document.getElementById('partages');
const enAjout = new Map();
const erreursAjout = [];
let derniers = [];

ajout.addEventListener('change', () => { deposer([...ajout.files]); ajout.value = ''; });
['dragenter', 'dragover'].forEach(ev => depot.addEventListener(ev, e => { e.preventDefault(); depot.classList.add('survol'); }));
['dragleave', 'drop'].forEach(ev => depot.addEventListener(ev, e => { e.preventDefault(); depot.classList.remove('survol'); }));
depot.addEventListener('drop', e => deposer([...e.dataTransfer.files]));
// Un fichier lâché à côté de la zone ne doit pas remplacer la page.
window.addEventListener('dragover', e => e.preventDefault());
window.addEventListener('drop', e => e.preventDefault());

function raisonAjout(statut) {
  return { 415: t('err.type'), 413: t('err.taille'), 507: t('err.disque') }[statut] || t('err.inconnue');
}

async function deposer(files) {
  erreursAjout.length = 0;
  for (const f of files) {
    const cle = Math.random().toString(36).slice(2);
    enAjout.set(cle, { nom: f.name, taille: f.size, fait: 0 });
    afficherPartages();
    await new Promise(fin => {
      const x = new XMLHttpRequest();
      x.open('PUT', 'api/partages?nom=' + encodeURIComponent(f.name));
      x.upload.onprogress = e => { enAjout.get(cle).fait = e.loaded; afficherPartages(); };
      x.onloadend = () => {
        if (x.status !== 201) erreursAjout.push({ nom: f.name, raison: raisonAjout(x.status) });
        enAjout.delete(cle);
        fin();
        rafraichir();
        afficherPartages();
      };
      x.send(f);
    });
  }
}

function afficherPartages(liste) {
  if (liste) derniers = liste;
  const cartes = [];
  for (const er of erreursAjout) {
    const d = carte(er.nom);
    const s = document.createElement('div');
    s.className = 'etat ko';
    s.textContent = t('tel.echec', { raison: er.raison });
    d.append(s);
    cartes.push(d);
  }
  for (const a of enAjout.values()) {
    const d = carte(a.nom, t('pc.ajoutEnCours'));
    barre(d, a.fait / a.taille);
    cartes.push(d);
  }
  for (const p of derniers) {
    const d = carte(p.nom, taille(p.taille) + ' · ' + t('pc.dispo'));
    d.classList.add('ligne');
    const b = document.createElement('button');
    b.className = 'petit secondaire';
    b.textContent = t('pc.retirer');
    b.onclick = async () => { await fetch('api/partages/' + p.id, { method: 'DELETE' }); rafraichir(); };
    d.append(b);
    cartes.push(d);
  }
  if (!cartes.length) cartes.push(vide(t('pc.aucunPartage')));
  zonePartages.replaceChildren(...cartes);
}
