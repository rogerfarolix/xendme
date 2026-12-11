# Cahier des charges de XendMe

## Le besoin

Beaucoup de créateurs filment sur iPhone et montent sur un PC Windows ou Linux. Passer une vidéo de l'un à l'autre est
pénible : câble, iCloud lent ou payant, WhatsApp et Telegram qui compressent, AirDrop réservé à Apple. Et dans l'autre
sens, renvoyer la vidéo montée vers le téléphone pour la publier pose le même problème. Plusieurs personnes l'ont dit à
Roger après l'annonce de Motivy.

## Les deux parcours (le cœur du produit)

**Téléphone vers PC**
1. Sur le PC, on ouvre XendMe : un QR code s'affiche.
2. Sur le téléphone, on scanne le QR code avec l'appareil photo : une page s'ouvre.
3. On touche « Choisir des vidéos », on sélectionne, l'envoi démarre. Une barre de progression par fichier.
4. Sur le PC, les fichiers arrivent dans un dossier (par défaut `Vidéos\XendMe`), avec un bouton « Ouvrir le dossier ».

**PC vers téléphone**
1. Sur le PC, on glisse un fichier dans la fenêtre de XendMe (ou bouton « Ajouter »).
2. Le téléphone, déjà connecté par le QR code, voit le fichier apparaître dans sa page avec un bouton « Télécharger ».
3. Sur iPhone, la page explique en une ligne comment l'enregistrer dans Photos (Fichiers > Partager > Enregistrer la
   vidéo). Sur Android, il va dans Téléchargements.

## Exigences

| Exigence | Critère de réussite |
|---|---|
| Sans compte | Aucune inscription, aucun e-mail, aucun identifiant |
| Deux ou trois gestes | Scanner, choisir, envoyer. Pas d'application sur le téléphone |
| Qualité d'origine | SHA-256 identique entre le fichier d'origine et le fichier reçu |
| Gros fichiers | 4 Go sans erreur, mémoire du PC stable (écriture en flux, pas tout en RAM) |
| Coupure Wi-Fi | L'envoi reprend où il s'était arrêté (envoi par morceaux) |
| Systèmes | PC : Windows 10/11, Linux (Ubuntu/Debian). Téléphone : iOS 16+ Safari, Android Chrome |
| Vitesse | Proche du débit du Wi-Fi (objectif : plus de 20 Mo/s en Wi-Fi 5) |
| Confidentialité | Rien ne sort du réseau local ; aucune télémétrie |
| Sécurité | Code de session dans l'URL, écoute sur l'IP locale seulement, chemins assainis, session éphémère |

## Limite connue de la version 1 : HTTP sur le réseau local

Les échanges passent en HTTP, pas en HTTPS : un certificat auto-signé déclenche sur iPhone un avertissement que
l'utilisateur ne sait pas franchir, ce qui casserait les « deux clics ». Conséquence, relevée par l'audit du
11/12/2026 : sur un Wi-Fi ouvert ou partagé, un appareil qui écoute le réseau peut lire le code de session et les
fichiers. XendMe le dit dans l'aide de la page du PC (« Wi-Fi de confiance »). Piste de la version 2 : HTTPS avec un
certificat dont l'empreinte est épinglée dans le QR code, ou chiffrement de bout en bout par WebRTC.

## Hors du périmètre de la version 1

Comptes, historique dans le cloud, transfert à travers Internet, application mobile native, édition de vidéo.

## Version 2 (pistes, sur décision de Roger)

- Pas le même réseau : connexion WebRTC de pair à pair avec un petit serveur de signalisation.
- App mobile Flutter si iOS bloque un besoin (envoi en arrière-plan, accès direct à la photothèque).
- Intégration à Motivy : XendMe devient le récepteur par défaut de Motivy.

## Distribution

- Release GitHub avec les binaires Windows (`.exe`) et Linux (binaire + `.deb`), générés par une GitHub Action.
- Windows SmartScreen avertira sur un `.exe` non signé : documenter « Informations complémentaires > Exécuter quand
  même », et proposer à Roger un certificat de signature plus tard (payant, décision de Roger).
- Une page d'accueil simple (comme le site de Motivy) au moment du lancement, sur décision de Roger.
