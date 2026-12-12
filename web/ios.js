// Sur iPhone, une vidéo choisie dans la Photothèque est convertie par iOS (H.264, environ 2,5 fois moins de
// données) avant d'arriver dans la page ; seul « Choisir un fichier » donne l'original. Constaté sur un
// iPhone 12 le 12/12/2026 : la vidéo convertie porte l'extension « .mov » en minuscules, l'original « .MOV ».
(function (racine) {
  function estIPhone(ua) { return /iPhone|iPad|iPod/.test(ua || ''); }
  function convertieParIOS(nom, ua) { return estIPhone(ua) && /\.mov$/.test(nom); }
  if (typeof module !== 'undefined' && module.exports) module.exports = { convertieParIOS, estIPhone };
  else { racine.convertieParIOS = convertieParIOS; racine.estIPhone = estIPhone; }
})(this);
