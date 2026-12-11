// Envoi par morceaux : chaque morceau est confirmé par le PC ; si le Wi-Fi coupe, on redemande
// au PC où il en est et on repart de là, sans rien renvoyer deux fois.
const MORCEAU = 16 * 1024 * 1024;
const choix = document.getElementById('choix');
const liste = document.getElementById('liste');
if (/iPhone|iPad|iPod/.test(navigator.userAgent)) document.getElementById('ios').hidden = false;

choix.addEventListener('change', async () => {
  const files = [...choix.files];
  choix.value = '';
  const lignes = files.map(ligne);
  for (let i = 0; i < files.length; i++) await envoyer(files[i], lignes[i]);
});

function mo(n) { return Math.max(1, Math.round(n / 1e6)) + ' Mo'; }

function ligne(f) {
  const d = document.createElement('div');
  d.className = 'fichier';
  const nom = document.createElement('div');
  nom.className = 'nom';
  nom.textContent = f.name + ' · ' + mo(f.size);
  d.append(nom);
  d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div><div class="etat"></div>');
  liste.append(d);
  const etat = d.querySelector('.etat');
  etat.textContent = t('tel.attente');
  return {
    barre: d.querySelector('i'),
    etat(texte, classe) { etat.className = 'etat' + (classe ? ' ' + classe : ''); etat.textContent = texte; },
  };
}

class ErreurHTTP extends Error {
  constructor(statut, corps) { super(corps.erreur || String(statut)); this.statut = statut; this.corps = corps; }
}

// requete renvoie le JSON de la réponse ; une coupure réseau lève une erreur sans statut.
function requete(methode, url, corps, progres) {
  return new Promise((ok, ko) => {
    const x = new XMLHttpRequest();
    x.open(methode, url);
    x.timeout = 120000;
    if (progres) x.upload.onprogress = e => progres(e.loaded);
    x.onload = () => {
      let r = {};
      try { r = JSON.parse(x.responseText); } catch (e) {}
      if (x.status >= 200 && x.status < 300) ok(r); else ko(new ErreurHTTP(x.status, r));
    };
    x.onerror = x.ontimeout = () => ko(new ErreurHTTP(0, {}));
    x.send(corps);
  });
}

const pause = ms => new Promise(r => setTimeout(r, ms));

async function envoyer(f, l) {
  let id, recu = 0, essais = 0;
  const afficher = n => { l.barre.style.width = (100 * n / f.size) + '%'; };
  for (;;) {
    try {
      if (!id) {
        const r = await requete('POST', 'api/envois', JSON.stringify({ nom: f.name, taille: f.size, modifie: f.lastModified }));
        id = r.id; recu = r.recu;
      }
      l.etat(t('tel.envoi'));
      while (recu < f.size) {
        const fin = Math.min(recu + MORCEAU, f.size);
        const depart = recu;
        const r = await requete('PUT', 'api/envois/' + id + '?debut=' + recu, f.slice(recu, fin), n => afficher(depart + n));
        recu = r.recu;
        essais = 0;
        afficher(recu);
        if (r.fini) { l.etat(t('tel.recu', { nom: r.nom }), 'ok'); return; }
      }
    } catch (e) {
      if (e.statut === 404) { l.etat(t('tel.expire'), 'ko'); return; }
      // Le PC dit où il en est (position inattendue, morceau coupé) : on repart de là.
      if (e.corps.recu !== undefined) { recu = e.corps.recu; afficher(recu); continue; }
      if (e.statut) { l.etat(t('tel.echec', { raison: raison(e) }), 'ko'); return; }
      // Coupure : on attend un peu puis on redemande au PC ce qu'il a reçu.
      essais++;
      l.etat(t('tel.reprise'), 'ko');
      await pause(Math.min(1000 * essais, 5000));
      if (id) {
        try { const r = await requete('GET', 'api/envois/' + id); recu = r.recu; afficher(recu);
          if (r.fini) { l.etat(t('tel.recu', { nom: r.nom }), 'ok'); return; }
        } catch (e2) { if (e2.statut === 404) { l.etat(t('tel.expire'), 'ko'); return; } }
      }
    }
  }
}

function raison(e) {
  return { 413: t('err.taille'), 415: t('err.type'), 507: t('err.disque'), 429: t('err.trop') }[e.statut] || e.message;
}
