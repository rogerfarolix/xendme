// PC vers téléphone : on dépose un fichier sur la page du PC, le téléphone émulé le télécharge, on compare l'empreinte.
// Usage : NODE_PATH=... node e2e/telechargement.js <url téléphone> <url PC> <fichier> <dossier captures> [appareil]
// MOTEUR=webkit : moteur de Safari.
const { chromium, webkit, devices } = require('playwright');
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const [urlTel, urlPC, fichier, captures, appareil = 'iPhone 15'] = process.argv.slice(2);
const sha256 = f => new Promise((ok, ko) => {
  const h = crypto.createHash('sha256');
  fs.createReadStream(f).on('data', d => h.update(d)).on('end', () => ok(h.digest('hex'))).on('error', ko);
});

(async () => {
  fs.mkdirSync(captures, { recursive: true });
  const nom = path.basename(fichier);
  const nav = await (process.env.MOTEUR === 'webkit' ? webkit : chromium).launch();
  const navPC = await chromium.launch();
  const pc = await (await navPC.newContext({ locale: 'fr-FR', viewport: { width: 1100, height: 1100 } })).newPage();
  await pc.goto(urlPC);
  await pc.waitForSelector('text=Envoyer au téléphone');
  await pc.setInputFiles('#ajout', fichier);
  await pc.locator('.fichier', { hasText: nom }).getByText('Visible sur le téléphone').waitFor({ timeout: 10 * 60 * 1000 });
  await pc.screenshot({ path: path.join(captures, 'pc-partage.png') });

  const tel = await nav.newContext({ ...devices[appareil], locale: 'fr-FR', acceptDownloads: true });
  const page = await tel.newPage();
  const erreurs = [];
  let enCapture = false; // la capture de Playwright sous WebKit injecte un style que la CSP refuse (voir parcours.js)
  page.on('console', m => { if (m.type() === 'error' && !enCapture) erreurs.push(m.text()); });
  await page.goto(urlTel);
  await page.click('#ongletRecevoir');
  const lien = page.locator('.fichier', { hasText: nom }).getByText('Télécharger');
  await lien.waitFor();
  const nomCapture = appareil.replace(/\W+/g, '-').toLowerCase() + (process.env.MOTEUR ? '-' + process.env.MOTEUR : '');
  const debut = Date.now();
  const [dl] = await Promise.all([page.waitForEvent('download', { timeout: 10 * 60 * 1000 }), lien.click()]);
  const dest = path.join(captures, 'telecharge-' + nomCapture + '-' + dl.suggestedFilename());
  await dl.saveAs(dest);
  const duree = (Date.now() - debut) / 1000;
  enCapture = true;
  await page.screenshot({ path: path.join(captures, `telephone-${nomCapture}-du-pc.png`) });
  await page.waitForTimeout(100);
  await nav.close(); await navPC.close();

  const [avant, apres] = await Promise.all([sha256(fichier), sha256(dest)]);
  fs.unlinkSync(dest);
  const taille = fs.statSync(fichier).size;
  console.log(JSON.stringify({ appareil, moteur: process.env.MOTEUR || 'chromium', nomPropose: dl.suggestedFilename(), taille,
    debitMoS: +(taille / 1e6 / duree).toFixed(1), identique: avant === apres, erreurs }));
  process.exit(avant === apres && dl.suggestedFilename() === nom && !erreurs.length ? 0 : 1);
})().catch(e => { console.error(e); process.exit(1); });
