// Vérifie web/sha256.js contre le SHA-256 de Node, avec des découpages irréguliers.
// Usage : node e2e/sha256.test.js
const assert = require('assert');
const crypto = require('crypto');
const { Sha256 } = require('../web/sha256.js');

function hache(morceaux) {
  const h = new Sha256();
  for (const m of morceaux) h.update(m);
  return h.hex();
}

assert.strictEqual(hache([]), 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
assert.strictEqual(hache([Buffer.from('abc')]), 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad');
// 55, 56 et 64 octets : les cas limites du remplissage.
for (const n of [55, 56, 63, 64, 65, 119, 120]) {
  const b = crypto.randomBytes(n);
  assert.strictEqual(hache([b]), crypto.createHash('sha256').update(b).digest('hex'), `taille ${n}`);
}
const gros = crypto.randomBytes(50 * 1024 * 1024);
const attendu = crypto.createHash('sha256').update(gros).digest('hex');
const tailles = [1, 63, 64, 65, 16 * 1024 * 1024, 7];
const morceaux = [];
for (let i = 0, k = 0; i < gros.length; k++) {
  const t = tailles[k % tailles.length];
  morceaux.push(new Uint8Array(gros.buffer, gros.byteOffset + i, Math.min(t, gros.length - i)));
  i += t;
}
const debut = Date.now();
assert.strictEqual(hache(morceaux), attendu, '50 Mo découpés');
console.log(`OK (50 Mo en ${Date.now() - debut} ms)`);
