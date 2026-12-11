const choix = document.getElementById('choix');
const liste = document.getElementById('liste');
if (/iPhone|iPad|iPod/.test(navigator.userAgent)) document.getElementById('ios').hidden = false;

choix.addEventListener('change', async () => {
  const files = [...choix.files];
  choix.value = '';
  for (const f of files) await envoyer(f);
});

function ligne(f) {
  const d = document.createElement('div');
  d.className = 'fichier';
  const nom = document.createElement('div');
  nom.className = 'nom';
  nom.textContent = f.name + ' · ' + Math.max(1, Math.round(f.size / 1e6)) + ' Mo';
  d.append(nom);
  d.insertAdjacentHTML('beforeend', '<div class="barre"><i></i></div><div class="etat"></div>');
  liste.append(d);
  return { barre: d.querySelector('i'), etat: d.querySelector('.etat') };
}

function envoyer(f) {
  return new Promise(fin => {
    const l = ligne(f);
    const x = new XMLHttpRequest();
    x.open('PUT', 'envoi');
    x.setRequestHeader('X-Nom', encodeURIComponent(f.name));
    x.upload.onprogress = e => { l.barre.style.width = (100 * e.loaded / e.total) + '%'; };
    x.onload = () => {
      let r = {};
      try { r = JSON.parse(x.responseText); } catch (e) {}
      if (x.status === 200) { l.etat.className = 'etat ok'; l.etat.textContent = t('tel.recu', { nom: r.nom }); }
      else { l.etat.className = 'etat ko'; l.etat.textContent = t('tel.echec', { raison: r.erreur || x.status }); }
      fin();
    };
    x.onerror = () => { l.etat.className = 'etat ko'; l.etat.textContent = t('tel.perdu'); fin(); };
    x.send(f);
  });
}
