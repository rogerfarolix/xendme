// Outils partagés par la page du PC et celle du téléphone.
const ICONE_COCHE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';
const ICONE_ALERTE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><path d="M12 7v6M12 17h.01"/><circle cx="12" cy="12" r="9.5"/></svg>';

function taille(n) {
  const fr = langue === 'fr';
  if (n >= 1e9) return (n / 1e9).toLocaleString(langue, { maximumFractionDigits: 1 }) + (fr ? ' Go' : ' GB');
  if (n >= 1e6) return Math.round(n / 1e6).toLocaleString(langue) + (fr ? ' Mo' : ' MB');
  return Math.max(1, Math.round(n / 1e3)).toLocaleString(langue) + (fr ? ' Ko' : ' KB');
}

function debit(octetsParSeconde) {
  return (octetsParSeconde / 1e6).toLocaleString(langue, { maximumFractionDigits: 1 }) + (langue === 'fr' ? ' Mo/s' : ' MB/s');
}

function duree(secondes) {
  if (!isFinite(secondes) || secondes < 0) return '';
  if (secondes < 60) return t('temps.secondes', { n: Math.max(1, Math.round(secondes)) });
  return t('temps.minutes', { n: Math.round(secondes / 60) });
}

// carte crée une carte de fichier : le nom, puis des détails (chaînes) côte à côte.
function carte(nom, ...details) {
  const d = document.createElement('div');
  d.className = 'fichier';
  const bloc = document.createElement('div');
  const n = document.createElement('div');
  n.className = 'nom';
  n.textContent = nom;
  bloc.append(n);
  const reste = details.filter(Boolean);
  if (reste.length) {
    const s = document.createElement('div');
    s.className = 'detail';
    for (const texte of reste) { const e = document.createElement('span'); e.textContent = texte; s.append(e); }
    bloc.append(s);
  }
  d.append(bloc);
  return d;
}

// progression ajoute (ou met à jour) le grand pourcentage, la vitesse et la barre d'une carte.
function progression(d, fraction, texteVitesse) {
  let p = d.querySelector('.progression');
  if (!p) {
    p = document.createElement('div');
    p.className = 'progression';
    p.insertAdjacentHTML('beforeend', '<span class="pourcent"></span><span class="vitesse"></span>');
    d.append(p);
  }
  p.querySelector('.pourcent').textContent = Math.floor(Math.min(1, fraction) * 100) + ' %';
  p.querySelector('.vitesse').textContent = texteVitesse || '';
  barre(d, fraction);
}

function barre(d, fraction) {
  let b = d.querySelector('.barre i');
  if (!b) { d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div>'); b = d.querySelector('.barre i'); }
  b.style.width = Math.min(100, 100 * fraction) + '%';
}

// badge : pastille « identique à l'original » (ok) ou d'alerte (ko).
function badge(texte, ok) {
  const b = document.createElement('div');
  b.className = 'badge' + (ok ? '' : ' ko');
  b.insertAdjacentHTML('beforeend', ok ? ICONE_COCHE : ICONE_ALERTE);
  const s = document.createElement('span');
  s.textContent = texte;
  b.append(s);
  return b;
}

function bandeau(texte) {
  const b = document.getElementById('bandeau');
  b.hidden = !texte;
  b.textContent = texte || '';
}

function vide(texte) {
  const p = document.createElement('p');
  p.className = 'vide';
  p.textContent = texte;
  return p;
}

// Suivi de vitesse : moyenne glissante sur les dernières secondes.
class Chrono {
  constructor() { this.points = []; }
  mesure(octets) {
    const maintenant = performance.now();
    this.points.push([maintenant, octets]);
    while (this.points.length > 2 && maintenant - this.points[0][0] > 4000) this.points.shift();
    const [t0, o0] = this.points[0];
    return maintenant - t0 > 300 ? (octets - o0) / ((maintenant - t0) / 1000) : 0;
  }
}
