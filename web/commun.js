// Petits outils partagés par les deux pages.
function taille(n) {
  const fr = langue === 'fr';
  if (n >= 1e9) return (n / 1e9).toLocaleString(langue, { maximumFractionDigits: 1 }) + (fr ? ' Go' : ' GB');
  if (n >= 1e6) return Math.round(n / 1e6).toLocaleString(langue) + (fr ? ' Mo' : ' MB');
  return Math.max(1, Math.round(n / 1e3)).toLocaleString(langue) + (fr ? ' Ko' : ' KB');
}

// carte crée une carte de fichier : nom en haut, détail en dessous.
function carte(nom, detail) {
  const d = document.createElement('div');
  d.className = 'fichier';
  const bloc = document.createElement('div');
  const n = document.createElement('div');
  n.className = 'nom';
  n.textContent = nom;
  bloc.append(n);
  if (detail) {
    const s = document.createElement('div');
    s.className = 'detail';
    s.textContent = detail;
    bloc.append(s);
  }
  d.append(bloc);
  return d;
}

function barre(d, fraction) {
  let b = d.querySelector('.barre i');
  if (!b) { d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div>'); b = d.querySelector('.barre i'); }
  b.style.width = Math.min(100, 100 * fraction) + '%';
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
