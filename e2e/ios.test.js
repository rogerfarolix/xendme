// Vérifie web/ios.js : repérer une vidéo qu'iOS a convertie en la donnant depuis la Photothèque.
// Usage : node e2e/ios.test.js
const assert = require('assert');
const { convertieParIOS } = require('../web/ios.js');
const IPHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Mobile/15E148 Safari/604.1';
const ANDROID = 'Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36';
// Constaté sur l'iPhone de Roger le 12/12/2026 : Photothèque → « IMG_0400.mov » converti ; Fichiers → « IMG_0400.MOV » d'origine.
assert.strictEqual(convertieParIOS('IMG_0400.mov', IPHONE), true);
assert.strictEqual(convertieParIOS('B16E0B92-78F4-44EE-8699-C86F0607EC94.mov', IPHONE), true);
assert.strictEqual(convertieParIOS('IMG_0400.MOV', IPHONE), false);
assert.strictEqual(convertieParIOS('ScreenRecording_12-11-2026 23-41-52_1.mp4', IPHONE), false);
assert.strictEqual(convertieParIOS('IMG_7712.HEIC', IPHONE), false);
assert.strictEqual(convertieParIOS('video.mov', ANDROID), false); // Android ne convertit pas
console.log('OK');
