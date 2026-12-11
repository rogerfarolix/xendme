# Relais sur iPhone : consignes et vérification

## Ce qui est prouvé en émulation (11/12/2026)

`e2e/parcours.js` avec le moteur de Safari (WebKit de Playwright), en émulation iPhone 15, iPhone SE et
iPhone 15 Pro Max : fichiers de 300 Mo et de 2 Go envoyés au PC, réseau du téléphone coupé 5 secondes au milieu,
reprise automatique, empreinte SHA-256 identique avant et après, aucune erreur de console.

| Accueil | Coupure du Wi-Fi | Reçu |
|---|---|---|
| ![](captures/iphone-accueil.png) | ![](captures/iphone-coupure.png) | ![](captures/iphone-recu.png) |

| Fichiers venant du PC | Relais relancé sur le PC | PC injoignable |
|---|---|---|
| ![](captures/iphone-du-pc.png) | ![](captures/iphone-session-expiree.png) | ![](captures/iphone-pc-injoignable.png) |

Défaut trouvé et corrigé grâce à WebKit : la version Windows du WebKit de Playwright envoyait le premier morceau du
fichier à la place de chacun des suivants quand on lui passait une tranche de fichier (`Blob.slice`). Le téléphone
lit maintenant chaque morceau en mémoire avant de l'envoyer, et chaque morceau porte un CRC-32 que le PC vérifie :
un morceau abîmé est refusé et renvoyé, il ne peut plus passer en silence.

## La consigne affichée sur la page

« Sur iPhone, si iOS te propose une taille ou un format, choisis « Taille réelle » ou « Actuel » pour garder la
qualité d'origine. »

Pourquoi elle est conditionnelle : selon les versions d'iOS, le sélecteur de photos peut proposer une taille (pour
les photos) ou un format (« Automatique », « Actuel », « Le plus compatible »), ou rien du tout. Les sources
consultées ne s'accordent pas sur les libellés exacts d'iOS 17 et 18 : la consigne sera précisée, avec de vraies
captures, après le test ci-dessous.

## Test sur un vrai iPhone (à faire par Roger)

Préparer : sur le PC, lancer `dist\relais.exe` (si Windows demande l'accès au réseau pour Relais, autoriser les
**réseaux privés**). iPhone sur le même Wi-Fi.

- [ ] Le QR code scanné avec l'appareil photo ouvre la page « Envoyer vers le PC » dans Safari.
- [ ] Les titres et le gros bouton sont en gras (police Inter embarquée ; le WebKit de Playwright pour Windows ne
  l'affiche pas en gras, Safari sur iPhone devrait).
- [ ] Le bouton « Choisir des vidéos » ouvre un menu (Photothèque, Prendre une photo ou une vidéo, Choisir un fichier).
- [ ] Dans la Photothèque, iOS propose-t-il une option de taille ou de format ? **Faire une capture d'écran** de
  chaque écran où un choix apparaît, et noter les libellés exacts.
- [ ] Envoyer une vidéo 4K HEVC d'au moins 1 Go. Sur le PC, clic droit > Propriétés : la taille correspond-elle à
  celle affichée dans Photos (iPhone : Photos > la vidéo > bouton (i)) ?
- [ ] Le fichier reçu est-il en HEVC (Propriétés > Détails, ou VLC > Outils > Informations sur le codec) ?
- [ ] Refaire l'envoi en choisissant « Choisir un fichier » (app Fichiers) au lieu de la Photothèque, si la vidéo
  y est : même taille ?
- [ ] Pendant un envoi, couper le Wi-Fi de l'iPhone 10 secondes (Centre de contrôle) puis le remettre : la page
  affiche « Connexion perdue, reprise automatique... » puis l'envoi repart et finit.
- [ ] Verrouiller l'iPhone 10 secondes pendant un envoi, puis le déverrouiller : l'envoi reprend-il ? (noter ce qui
  se passe)
- [ ] Envoyer 5 photos d'un coup : toutes arrivent, au format d'origine (HEIC si l'iPhone filme en « Haute efficacité »).
- [ ] La date du fichier reçu (Propriétés > Modifié le) correspond-elle à la date de la prise de vue ?
- [ ] PC vers iPhone : glisser une vidéo dans la page du PC, toucher « Télécharger » sur l'iPhone. Le fichier
  arrive-t-il dans Fichiers > Téléchargements ? Partager > « Enregistrer la vidéo » le met-il dans Photos ? (noter
  les libellés exacts, faire une capture)
- [ ] Débit : noter la durée de l'envoi de la vidéo de 1 Go (objectif : moins d'une minute en Wi-Fi 5).

Me renvoyer les cases cochées, les notes et les captures : je mets à jour la consigne de la page et ce guide.
