// Parcours de bout en bout : un téléphone émulé envoie un fichier, on vérifie l'empreinte sur le PC.
// Usage : NODE_PATH=<node_modules avec playwright> node e2e/parcours.js <url téléphone> <url PC> <fichier> <dossier reçu> <dossier captures> [appareil]
// COUPURE=1 : coupe le réseau du téléphone vers 30 % de l'envoi pendant 5 secondes, puis le rétablit.
const { chromium, webkit, devices } = require('playwright');
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const [urlTel, urlPC, fichier, dossierRecu, captures, appareil = 'iPhone 15'] = process.argv.slice(2);

function sha256(f) {
  return new Promise((ok, ko) => {
    const h = crypto.createHash('sha256');
    fs.createReadStream(f).on('data', d => h.update(d)).on('end', () => ok(h.digest('hex'))).on('error', ko);
  });
}

(async () => {
  fs.mkdirSync(captures, { recursive: true });
  const nav = await chromium.launch();
  const tel = await nav.newContext({ ...devices[appareil], locale: 'fr-FR' });
  const page = await tel.newPage();
  const erreurs = [];
  page.on('console', m => {
    // Pendant la coupure voulue, les requêtes échouent : c'est attendu.
    if (m.type() === 'error' && !(process.env.COUPURE && m.text().includes('ERR_INTERNET_DISCONNECTED'))) erreurs.push(m.text());
  });
  await page.goto(urlTel);
  await page.waitForSelector('text=Choisir des vidéos');
  const nomCapture = appareil.replace(/\W+/g, '-').toLowerCase();
  await page.screenshot({ path: path.join(captures, `telephone-${nomCapture}-accueil.png`) });
  const debut = Date.now();
  await page.setInputFiles('#choix', fichier);
  let coupure = null;
  if (process.env.COUPURE) {
    await page.waitForFunction(() => parseFloat(document.querySelector('.barre i').style.width) > 30, null, { timeout: 10 * 60 * 1000 });
    await tel.setOffline(true);
    const a = parseFloat(await page.evaluate(() => document.querySelector('.barre i').style.width));
    await page.waitForSelector('text=Connexion perdue', { timeout: 60000 });
    await page.screenshot({ path: path.join(captures, `telephone-${appareil.replace(/\W+/g, '-').toLowerCase()}-coupure.png`) });
    await page.waitForTimeout(5000);
    await tel.setOffline(false);
    coupure = { coupeA: a.toFixed(1) + ' %' };
  }
  await page.waitForSelector('text=Reçu sur le PC', { timeout: 30 * 60 * 1000 });
  const duree = (Date.now() - debut) / 1000;
  await page.screenshot({ path: path.join(captures, `telephone-${nomCapture}-recu.png`) });
  const nomRecu = (await page.textContent('.etat.ok')).replace(/^.*: /, '').trim();

  const pc = await (await nav.newContext({ locale: 'fr-FR', viewport: { width: 1100, height: 900 } })).newPage();
  await pc.goto(urlPC);
  await pc.waitForSelector(`text=${nomRecu}`);
  await pc.screenshot({ path: path.join(captures, 'pc-recu.png') });
  await nav.close();

  const [avant, apres] = await Promise.all([sha256(fichier), sha256(path.join(dossierRecu, nomRecu))]);
  const taille = fs.statSync(fichier).size;
  console.log(JSON.stringify({ appareil, coupure, nomRecu, taille, duree, debitMoS: +(taille / 1e6 / duree).toFixed(1), avant, apres, identique: avant === apres, erreurs }, null, 1));
  process.exit(avant === apres && !erreurs.length ? 0 : 1);
})().catch(e => { console.error(e); process.exit(1); });
