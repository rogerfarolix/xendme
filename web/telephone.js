// Envoi par morceaux : chaque morceau est confirmé par le PC ; si le Wi-Fi coupe, on redemande
// au PC où il en est et on repart de là, sans rien renvoyer deux fois.
const MORCEAU = 16 * 1024 * 1024;
const choix = document.getElementById('choix');
const liste = document.getElementById('liste');
if (estIPhone(navigator.userAgent)) document.getElementById('ios').hidden = false;

// Onglets Envoyer / Recevoir.
function montrer(onglet) {
  for (const [bouton, panneau] of [['ongletEnvoyer', 'panneauEnvoyer'], ['ongletRecevoir', 'panneauRecevoir']]) {
    const actif = bouton === onglet;
    document.getElementById(bouton).setAttribute('aria-selected', String(actif));
    document.getElementById(panneau).hidden = !actif;
  }
}
document.getElementById('ongletEnvoyer').onclick = () => montrer('ongletEnvoyer');
document.getElementById('ongletRecevoir').onclick = () => montrer('ongletRecevoir');
let envoisEnCours = 0;

choix.addEventListener('change', async () => {
  const files = [...choix.files];
  choix.value = '';
  const lignes = files.map(ligne);
  envoisEnCours++;
  for (let i = 0; i < files.length; i++) await envoyer(files[i], lignes[i]);
  envoisEnCours--;
});

function ligne(f) {
  const d = carte(f.name, taille(f.size));
  const chrono = new Chrono();
  progression(d, 0, '');
  const etat = document.createElement('div');
  etat.className = 'etat';
  etat.textContent = t('tel.attente');
  d.append(etat);
  liste.append(d);
  return {
    avancer(n) {
      const v = chrono.mesure(n);
      progression(d, n / f.size, v > 0 ? debit(v) + '  ' + t('temps.reste', { duree: duree((f.size - n) / v) }) : '');
    },
    etat(texte, classe) { etat.className = 'etat' + (classe ? ' ' + classe : ''); etat.textContent = texte; },
    // fin : remplace la progression par la pastille finale.
    fin(texte, ok, nomFinal) {
      d.querySelector('.progression')?.remove();
      d.querySelector('.barre')?.remove();
      etat.remove();
      const b = badge(texte, ok);
      b.classList.add('etat', ok ? 'ok' : 'ko');
      b.dataset.nom = nomFinal; // nom sous lequel le PC a enregistré le fichier
      d.classList.add('nouveau');
      if (nomFinal && nomFinal !== f.name) {
        const r = document.createElement('div');
        r.className = 'detail';
        r.textContent = t('tel.renomme', { nom: nomFinal });
        d.firstChild.append(r);
      }
      d.append(b);
    },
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
  let id, recu = 0, essais = 0, abimes = 0;
  // Empreinte SHA-256 du fichier, calculée pendant l'envoi : hache = octets déjà passés dans le calcul.
  const empreinte = new Sha256();
  let hache = 0;
  const afficher = n => l.avancer(n);
  const finir = r => {
    // Depuis la Photothèque, iOS a déjà compressé la vidéo : identique à ce qu'il a fourni, pas à l'original.
    if (r.verifie === 'identique' && convertieParIOS(f.name, navigator.userAgent)) l.fin(t('tel.compresseeIOS'), false, r.nom);
    else if (r.verifie === 'identique') l.fin(t('tel.identique'), true, r.nom);
    else if (r.verifie === 'different') l.fin(t('tel.different'), false, r.nom);
    else l.fin(t('tel.recu'), true, r.nom);
  };
  // rattraper fait passer dans le calcul les octets [hache, jusqua) lus sur le téléphone (après une reprise).
  async function rattraper(jusqua) {
    if (hache >= jusqua) return;
    l.etat(t('tel.verification'));
    while (hache < jusqua) {
      const fin = Math.min(hache + MORCEAU, jusqua);
      empreinte.update(new Uint8Array(await f.slice(hache, fin).arrayBuffer()));
      hache = fin;
    }
  }
  for (;;) {
    try {
      if (!id) {
        const r = await requete('POST', 'api/envois', JSON.stringify({ nom: f.name, taille: f.size, modifie: f.lastModified }));
        id = r.id; recu = r.recu;
      }
      while (recu < f.size) {
        await rattraper(recu);
        l.etat(t('tel.envoi'));
        const fin = Math.min(recu + MORCEAU, f.size);
        const depart = recu;
        // La tranche est lue en mémoire avant l'envoi : certains moteurs envoient mal un Blob découpé.
        const octets = new Uint8Array(await f.slice(recu, fin).arrayBuffer());
        let url = 'api/envois/' + id + '?debut=' + recu + '&crc=' + crc32(octets);
        const dernier = fin === f.size;
        if (dernier) {
          // L'empreinte doit couvrir tout le fichier avant d'être envoyée.
          if (hache === depart) { empreinte.update(octets); hache = fin; } else if (hache < fin) await rattraper(fin);
          url += '&empreinte=' + empreinte.hex();
        }
        // Envoyés sous forme de Blob construit sur ces mêmes octets : bien plus rapide qu'un tableau sous Chrome.
        const envoi = requete('PUT', url, new Blob([octets]), n => afficher(depart + n));
        // Pendant que le morceau part sur le Wi-Fi, on le passe dans le calcul de l'empreinte.
        if (!dernier && hache === depart) { empreinte.update(octets); hache = fin; }
        const r = await envoi;
        recu = r.recu;
        essais = 0;
        afficher(recu);
        if (r.fini) { finir(r); return; }
      }
      // Tout est reçu mais le PC n'a pas encore rendu son verdict (il relit le fichier) : on l'attend.
      l.etat(t('tel.verificationPC'));
      await pause(1500);
      const etat = await requete('GET', 'api/envois/' + id);
      recu = etat.recu;
      if (etat.fini) { finir(etat); return; }
      continue;
    } catch (e) {
      if (e.statut === 404) { l.etat(t('tel.expire'), 'ko'); bandeau(t('tel.expire')); return; }
      // Le PC dit où il en est (position inattendue, morceau coupé) : on repart de là.
      if (e.corps.recu !== undefined) {
        recu = e.corps.recu;
        afficher(recu);
        if (e.statut === 409) await pause(500); // l'ancien morceau est encore en cours côté PC
        continue;
      }
      // Morceau abîmé en route : le PC l'a retiré, on le renvoie (trois fois au plus).
      if (e.statut === 422 && ++abimes <= 3) continue;
      if (e.statut) { l.etat(t('tel.echec', { raison: raison(e) }), 'ko'); return; }
      // Coupure : on attend un peu puis on redemande au PC ce qu'il a reçu.
      essais++;
      l.etat(t('tel.reprise'), 'ko');
      await pause(Math.min(1000 * essais, 5000));
      if (id) {
        try { const r = await requete('GET', 'api/envois/' + id); recu = r.recu; afficher(recu);
          if (r.fini) { finir(r); return; }
        } catch (e2) { if (e2.statut === 404) { l.etat(t('tel.expire'), 'ko'); bandeau(t('tel.expire')); return; } }
      }
    }
  }
}

// CRC-32 (IEEE) du morceau : le PC le recalcule et refuse un morceau abîmé en route.
const TABLE_CRC = (() => {
  const t = new Uint32Array(256);
  for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xEDB88320 ^ (c >>> 1) : c >>> 1; t[n] = c >>> 0; }
  return t;
})();
function crc32(b) {
  let c = 0xFFFFFFFF;
  for (let i = 0; i < b.length; i++) c = TABLE_CRC[(c ^ b[i]) & 0xFF] ^ (c >>> 8);
  return ((c ^ 0xFFFFFFFF) >>> 0).toString(16);
}

function raison(e) {
  return { 422: t('err.abime'), 413: t('err.taille'), 415: t('err.type'), 507: t('err.disque'), 429: t('err.trop') }[e.statut] || e.message;
}
