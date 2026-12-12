// Le PC vérifie encore l'empreinte quand le téléphone redemande où en est l'envoi : la page ne doit pas se
// figer, elle doit attendre le verdict. On perd la réponse du dernier morceau, puis le premier état demandé
// répond « tout reçu, pas encore fini ».
// Usage : NODE_PATH=... node e2e/verdict-tardif.js <url téléphone> <fichier>
const { chromium, devices } = require('playwright');
const [urlTel, fichier] = process.argv.slice(2);
(async () => {
  const nav = await chromium.launch();
  const page = await (await nav.newContext({ ...devices['Pixel 7'], locale: 'fr-FR' })).newPage();
  let etatsTruques = 0;
  await page.route(/api\/envois\/[^/?]+\?.*empreinte=/, async route => {
    await route.fetch();          // le PC reçoit bien le dernier morceau...
    await route.abort('failed');  // ...mais la réponse se perd
  });
  await page.route(/api\/envois\/[^/?]+$/, async route => {
    if (route.request().method() === 'GET' && etatsTruques++ === 0) {
      const taille = require('fs').statSync(fichier).size;
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ recu: taille, taille, fini: false, nom: '', verifie: '' }) });
    }
    return route.continue();
  });
  await page.goto(urlTel);
  await page.waitForSelector('text=Choisir des fichiers');
  await page.setInputFiles('#choix', fichier);
  // Une page figée ne répond plus à evaluate : la course avec un délai le détecte.
  const vivant = () => Promise.race([page.evaluate(() => 1), new Promise(r => setTimeout(() => r(0), 3000))]);
  const debut = Date.now();
  while (Date.now() - debut < 60000) {
    if (!(await vivant())) { console.log('ECHEC : page figée'); process.exit(1); }
    const ok = await page.$('.etat.ok');
    if (ok) { console.log('OK :', (await ok.textContent()).trim(), '| états truqués :', etatsTruques); await nav.close(); process.exit(0); }
    await page.waitForTimeout(500);
  }
  console.log('ECHEC : pas de verdict en 60 s');
  process.exit(1);
})().catch(e => { console.error(e.message); process.exit(1); });
