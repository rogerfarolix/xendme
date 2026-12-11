// Parcours de bout en bout : un téléphone émulé envoie un fichier, on vérifie l'empreinte sur le PC.
// Usage : NODE_PATH=<node_modules avec playwright> node e2e/parcours.js <url téléphone> <url PC> <fichier> <dossier reçu> <dossier captures> [appareil]
// MOTEUR=webkit : moteur de Safari au lieu de Chromium (conseillé pour l'iPhone).
// RECHARGE=1 : recharge la page du téléphone vers 40 % et rechoisit le même fichier (reprise sans état).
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
  const nav = await (process.env.MOTEUR === 'webkit' ? webkit : chromium).launch();
  const tel = await nav.newContext({ ...devices[appareil], locale: 'fr-FR' });
  const page = await tel.newPage();
  const erreurs = [];
  let enCapture = false, enCoupure = false;
  page.on('console', m => {
    // Ignorés : la capture de Playwright sous WebKit injecte une feuille de style que la CSP refuse (vérifié :
    // une capture seule suffit à le provoquer) ; pendant la coupure voulue, les requêtes échouent.
    if (m.type() === 'error' && !enCapture && !enCoupure &&
      !(process.env.RECHARGE && m.text().includes('409'))) erreurs.push(m.text()); // RECHARGE : l'ancien envoi tient encore le morceau, le PC renvoie la bonne position (409) et l'envoi continue
  });
  const capture = async nom => { enCapture = true; await page.screenshot({ path: path.join(captures, nom) }); await page.waitForTimeout(100); enCapture = false; };
  await page.goto(urlTel);
  await page.waitForSelector('text=Choisir des vidéos');
  const nomCapture = appareil.replace(/\W+/g, '-').toLowerCase() + (process.env.MOTEUR ? '-' + process.env.MOTEUR : '');
  await capture(`telephone-${nomCapture}-accueil.png`);
  const debut = Date.now();
  await page.setInputFiles('#choix', fichier);
  if (process.env.RECHARGE) {
    await page.waitForFunction(() => parseFloat(document.querySelector('.barre i').style.width) > 40, null, { timeout: 10 * 60 * 1000 });
    await page.reload();
    await page.waitForSelector('text=Choisir des vidéos');
    await page.setInputFiles('#choix', fichier);
  }
  let coupure = null;
  if (process.env.COUPURE) {
    await page.waitForFunction(() => parseFloat(document.querySelector('.barre i').style.width) > 30, null, { timeout: 10 * 60 * 1000 });
    enCoupure = true;
    await tel.setOffline(true);
    const a = parseFloat(await page.evaluate(() => document.querySelector('.barre i').style.width));
    await page.waitForSelector('text=Connexion perdue', { timeout: 60000 });
    await capture(`telephone-${nomCapture}-coupure.png`);
    await page.waitForTimeout(5000);
    await tel.setOffline(false);
    // Laisse passer la reprise avant de compter à nouveau les erreurs.
    await page.waitForSelector('.etat:not(.ko)', { timeout: 60000 });
    enCoupure = false;
    coupure = { coupeA: a.toFixed(1) + ' %' };
  }
  await page.waitForSelector('text=identique à l\'original', { timeout: 30 * 60 * 1000 });
  const duree = (Date.now() - debut) / 1000;
  await capture(`telephone-${nomCapture}-recu.png`);
  const nomRecu = (await page.textContent('.etat.ok')).replace(/^.*: /, '').trim();

  const pc = await (await nav.newContext({ locale: 'fr-FR', viewport: { width: 1100, height: 900 } })).newPage();
  await pc.goto(urlPC);
  await pc.waitForSelector(`text=${nomRecu}`);
  await pc.waitForSelector("text=identique à l'original", { timeout: 60000 });
  await pc.screenshot({ path: path.join(captures, 'pc-recu.png') });
  await nav.close();

  const [avant, apres] = await Promise.all([sha256(fichier), sha256(path.join(dossierRecu, nomRecu))]);
  const taille = fs.statSync(fichier).size;
  console.log(JSON.stringify({ appareil, moteur: process.env.MOTEUR || 'chromium', coupure, nomRecu, taille, duree, debitMoS: +(taille / 1e6 / duree).toFixed(1), avant, apres, identique: avant === apres, erreurs }, null, 1));
  process.exit(avant === apres && !erreurs.length ? 0 : 1);
})().catch(e => { console.error(e); process.exit(1); });
