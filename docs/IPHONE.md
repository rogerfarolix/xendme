# XendMe sur iPhone : consignes et vérification

## Ce qui est prouvé en émulation (11/12/2026)

`e2e/parcours.js` avec le moteur de Safari (WebKit de Playwright), en émulation iPhone 15, iPhone SE et
iPhone 15 Pro Max : fichiers de 300 Mo et de 2 Go envoyés au PC, réseau du téléphone coupé 5 secondes au milieu,
reprise automatique, empreinte SHA-256 identique avant et après, aucune erreur de console.

| Accueil | Coupure du Wi-Fi | Reçu |
|---|---|---|
| ![](captures/iphone-accueil.png) | ![](captures/iphone-coupure.png) | ![](captures/iphone-recu.png) |

| Fichiers venant du PC | XendMe relancé sur le PC | PC injoignable |
|---|---|---|
| ![](captures/iphone-du-pc.png) | ![](captures/iphone-session-expiree.png) | ![](captures/iphone-pc-injoignable.png) |

Défaut trouvé et corrigé grâce à WebKit : la version Windows du WebKit de Playwright envoyait le premier morceau du
fichier à la place de chacun des suivants quand on lui passait une tranche de fichier (`Blob.slice`). Le téléphone
lit maintenant chaque morceau en mémoire avant de l'envoyer, et chaque morceau porte un CRC-32 que le PC vérifie :
un morceau abîmé est refusé et renvoyé, il ne peut plus passer en silence.

## Test sur un vrai iPhone (Roger, iPhone 12, 12/12/2026)

Même vidéo filmée (IMG_0400, 4K, 11 s), envoyée de quatre façons avec XendMe 1.1. Empreinte « identique » à chaque
fois : XendMe transmet exactement ce que l'iPhone lui donne. La différence vient d'iOS :

| Chemin dans Safari | Reçu sur le PC | Débit | Taille | Fichier |
|---|---|---|---|---|
| Photothèque | H.264, extension `.mov` | 20 Mbit/s | 26 Mo | recréé au moment du choix |
| Photothèque, bouton sans filtre de type | H.264, `.mov` | 20 Mbit/s | 26 Mo | recréé |
| Photothèque, bouton avec types précis (`video/quicktime`...) | H.264, `.mov` | 20 Mbit/s | 26 Mo | recréé |
| **Choisir un fichier** (app Fichiers) | **HEVC d'origine, `.MOV`** | **53 Mbit/s** | **69 Mo** | **tel que filmé** |

Conclusion : depuis la Photothèque, iOS compresse toujours la vidéo (environ 2,5 fois moins de données) et aucune
page web ne peut l'en empêcher. Seul « Choisir un fichier » donne l'original. Un enregistrement d'écran choisi dans
Fichiers était lui aussi arrivé intact en HEVC (11/12/2026).

## Ce que fait la page du téléphone (1.1)

- Sur iPhone, un encadré ouvert d'office : « Choisir des vidéos > Choisir un fichier (et non Photothèque) ; si la
  vidéo n'est que dans Photos : Partager > Enregistrer dans Fichiers ».
- Si une vidéo arrive quand même par la Photothèque (extension `.mov` en minuscules), le téléphone n'affiche pas
  « identique à l'original » mais « Reçue, mais iOS l'avait compressée (Photothèque). Pour l'original, passe par
  Choisir un fichier ».

## Reste à vérifier sur un vrai iPhone

- [ ] PC vers iPhone : « Télécharger », puis Fichiers > Téléchargements > Partager > « Enregistrer la vidéo » (libellés exacts, capture).
- [ ] Verrouillage de l'iPhone 10 s pendant un envoi : l'envoi reprend-il au déverrouillage ?
- [ ] Débit réel en Wi-Fi avec le calcul d'empreinte (objectif : plus de 15 Mo/s).
