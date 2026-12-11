// Dépôt de fichiers sur la page du PC pour les rendre visibles sur le téléphone.
const depot = document.getElementById('depot');
const ajout = document.getElementById('ajout');
const zonePartages = document.getElementById('partages');
const enAjout = new Map();

ajout.addEventListener('change', () => { deposer([...ajout.files]); ajout.value = ''; });
['dragenter', 'dragover'].forEach(ev => depot.addEventListener(ev, e => { e.preventDefault(); depot.classList.add('survol'); }));
['dragleave', 'drop'].forEach(ev => depot.addEventListener(ev, e => { e.preventDefault(); depot.classList.remove('survol'); }));
depot.addEventListener('drop', e => deposer([...e.dataTransfer.files]));
// Un fichier lâché à côté de la zone ne doit pas remplacer la page.
window.addEventListener('dragover', e => e.preventDefault());
window.addEventListener('drop', e => e.preventDefault());

async function deposer(files) {
  for (const f of files) {
    const cle = Math.random().toString(36).slice(2);
    enAjout.set(cle, { nom: f.name, taille: f.size, fait: 0 });
    afficherPartages();
    await new Promise(fin => {
      const x = new XMLHttpRequest();
      x.open('PUT', 'api/partages?nom=' + encodeURIComponent(f.name));
      x.upload.onprogress = e => { enAjout.get(cle).fait = e.loaded; afficherPartages(); };
      x.onloadend = () => {
        if (x.status !== 201) {
          let r = {}; try { r = JSON.parse(x.responseText); } catch (e) {}
          alert(f.name + ' : ' + (r.erreur || x.status));
        }
        enAjout.delete(cle); fin(); rafraichir();
      };
      x.send(f);
    });
  }
}

let derniers = [];
function afficherPartages(liste) {
  if (liste) derniers = liste;
  const cartes = [];
  for (const a of enAjout.values()) {
    const d = carte(a.nom + ' · ' + t('pc.ajoutEnCours'));
    d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div>');
    d.querySelector('i').style.width = (100 * a.fait / a.taille) + '%';
    cartes.push(d);
  }
  for (const p of derniers) {
    const d = carte(p.nom + ' · ' + mo(p.taille));
    d.classList.add('ligne');
    const etat = document.createElement('span');
    etat.className = 'etat ok';
    etat.textContent = t('pc.dispo');
    const b = document.createElement('button');
    b.className = 'petit secondaire';
    b.textContent = t('pc.retirer');
    b.onclick = async () => { await fetch('api/partages/' + p.id, { method: 'DELETE' }); rafraichir(); };
    d.append(etat, b);
    cartes.push(d);
  }
  zonePartages.replaceChildren(...cartes);
}
