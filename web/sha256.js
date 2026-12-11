// SHA-256 incrémental (FIPS 180-4). Web Crypto n'est pas disponible sur une page en HTTP :
// le téléphone calcule l'empreinte avec ce code, morceau par morceau, pendant l'envoi.
(function (racine) {
  const K = new Int32Array([
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
  ]);

  // Traite tous les blocs complets de 64 octets de b à partir de p ; renvoie le nombre d'octets consommés.
  function blocs(h, w, b, p, len) {
    let a0 = h[0], b0 = h[1], c0 = h[2], d0 = h[3], e0 = h[4], f0 = h[5], g0 = h[6], h0 = h[7];
    let pos = p;
    while (len >= 64) {
      for (let t = 0; t < 16; t++) {
        const j = pos + t * 4;
        w[t] = (b[j] << 24) | (b[j + 1] << 16) | (b[j + 2] << 8) | b[j + 3];
      }
      for (let t = 16; t < 64; t++) {
        const x = w[t - 15], y = w[t - 2];
        w[t] = ((((y >>> 17) | (y << 15)) ^ ((y >>> 19) | (y << 13)) ^ (y >>> 10)) + w[t - 7] +
          (((x >>> 7) | (x << 25)) ^ ((x >>> 18) | (x << 14)) ^ (x >>> 3)) + w[t - 16]) | 0;
      }
      let a = a0, bb = b0, c = c0, d = d0, e = e0, f = f0, g = g0, hh = h0;
      for (let t = 0; t < 64; t++) {
        const t1 = ((((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7))) +
          ((e & f) ^ (~e & g)) + ((hh + ((K[t] + w[t]) | 0)) | 0)) | 0;
        const t2 = ((((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10))) +
          ((a & bb) ^ (a & c) ^ (bb & c))) | 0;
        hh = g; g = f; f = e; e = (d + t1) | 0; d = c; c = bb; bb = a; a = (t1 + t2) | 0;
      }
      a0 = (a0 + a) | 0; b0 = (b0 + bb) | 0; c0 = (c0 + c) | 0; d0 = (d0 + d) | 0;
      e0 = (e0 + e) | 0; f0 = (f0 + f) | 0; g0 = (g0 + g) | 0; h0 = (h0 + hh) | 0;
      pos += 64; len -= 64;
    }
    h[0] = a0; h[1] = b0; h[2] = c0; h[3] = d0; h[4] = e0; h[5] = f0; h[6] = g0; h[7] = h0;
    return pos - p;
  }

  class Sha256 {
    constructor() {
      this.h = new Int32Array([0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19]);
      this.w = new Int32Array(64);
      this.bloc = new Uint8Array(64);
      this.rempli = 0;   // octets en attente dans this.bloc
      this.total = 0;    // octets reçus en tout
    }

    update(octets) {
      let i = 0;
      const n = octets.length;
      this.total += n;
      if (this.rempli) {
        const pris = Math.min(64 - this.rempli, n);
        this.bloc.set(octets.subarray(0, pris), this.rempli);
        this.rempli += pris;
        i = pris;
        if (this.rempli < 64) return this;
        blocs(this.h, this.w, this.bloc, 0, 64);
        this.rempli = 0;
      }
      i += blocs(this.h, this.w, octets, i, n - i);
      if (i < n) { this.bloc.set(octets.subarray(i), 0); this.rempli = n - i; }
      return this;
    }

    hex() {
      const bits = this.total * 8;
      const fin = new Uint8Array(this.rempli < 56 ? 64 : 128);
      fin.set(this.bloc.subarray(0, this.rempli));
      fin[this.rempli] = 0x80;
      const v = new DataView(fin.buffer);
      v.setUint32(fin.length - 8, Math.floor(bits / 0x100000000));
      v.setUint32(fin.length - 4, bits >>> 0);
      const copie = new Int32Array(this.h);
      blocs(this.h, this.w, fin, 0, fin.length);
      let s = '';
      for (const x of this.h) s += (x >>> 0).toString(16).padStart(8, '0');
      this.h.set(copie); // hex() ne modifie pas l'état : on peut continuer après
      return s;
    }
  }

  if (typeof module !== 'undefined' && module.exports) module.exports = { Sha256 };
  else racine.Sha256 = Sha256;
})(this);
