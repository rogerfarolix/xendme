# XendMe : envoyer une vidéo du téléphone au PC (et l'inverse), en deux clics, sans compte

À lire en entier avant toute action. Tout ce qu'il faut pour mener le projet de A à Z est ici et dans `docs/`.

## Quand Roger dit « attaque »

Tu mènes le projet seul, jalon par jalon (`docs/PLAN.md`), sans redemander ce qui est déjà décidé ici.
1. Lis `docs/CAHIER_DES_CHARGES.md` puis `docs/PLAN.md`. Repère le premier jalon non coché.
2. Fais ce jalon en entier : code, tests, vérification réelle (voir « Prouver, pas déclarer »).
3. Coche-le dans `docs/PLAN.md`, note ce qui a été vérifié et comment, fais un commit (message en français,
   **jamais de ligne Co-Authored-By ni de mention de Claude**).
4. Enchaîne le jalon suivant. Ne t'arrête que pour : une décision qui appartient à Roger (liste plus bas), un test sur
   un vrai téléphone que tu ne peux pas faire, ou une action publique (publier une release, un site, un message).
5. À chaque arrêt : un résumé court en français de ce qui est fait, de ce qui est vérifié et de ce qu'il doit faire.

## Décidé par Roger le 11/12/2026

- Nom définitif : **XendMe** (le dossier local s'appelle encore `relais`, c'était le nom de travail).
- Licence : Apache 2.0. Dépôt public : `github.com/rogerfarolix/xendme`.
- Landing page : `https://xendme.nealix.org`, fichiers statiques dans `site/` (générés par
  `python site/construire.py` à partir des textes français et anglais). Détails du serveur et commande de
  déploiement : `CLAUDE.local.md` (non publié, le dépôt est public).

Décisions réservées à Roger (demande avant) : le nom définitif et le domaine, publier une version ou un site,
dépenser de l'argent (certificat de signature de code, nom de domaine, serveur), ajouter un serveur sur Internet.

## Le produit en une phrase

On lance XendMe sur son PC (Windows ou Linux), on scanne le QR code avec son iPhone ou son Android, et on envoie ou
on reçoit des vidéos et des photos **en qualité d'origine**, par le Wi-Fi local, **sans compte, sans application à
installer sur le téléphone** (le téléphone utilise son navigateur), en deux ou trois gestes.

## Décisions déjà prises (ne pas les rediscuter)

- **Local d'abord** : les fichiers passent directement du téléphone au PC sur le même Wi-Fi. Rien ne transite par
  Internet, aucun serveur à payer, aucune donnée stockée ailleurs. Le mode « pas sur le même réseau » est une piste de
  la version 2 (WebRTC), pas du départ.
- **Pas d'application sur le téléphone** : une page web servie par le PC, ouverte en scannant le QR code. C'est ce qui
  fait les « deux clics ». Une app native (Flutter) n'est envisagée qu'en version 2 si iOS bloque un besoin clé.
- **Un seul exécutable sur le PC, sans installation de dépendances** : langage **Go** (un binaire autonome par système,
  compilation croisée Windows / Linux / macOS, serveur HTTP et QR code en bibliothèque standard ou petites dépendances).
  L'interface du PC est une page web locale ouverte dans le navigateur (ou une petite fenêtre via webview en option).
  Raison : Python ou Electron imposeraient d'installer un environnement ou d'embarquer 100 Mo ; Go donne un fichier de
  quelques Mo qu'on double-clique.
- **Qualité d'origine** : envoi par morceaux (upload découpé, reprise si le Wi-Fi coupe), aucun réencodage, nom et date
  d'origine conservés. Côté iPhone, la page explique de choisir « Taille réelle » / les options « Plus compatible » à
  désactiver (sinon iOS convertit HEVC en H.264 et réduit la qualité) : à documenter avec captures dans le jalon 3.
- **Sécurité minimale obligatoire** : un code de session aléatoire dans l'URL du QR code (comparé en temps constant),
  le serveur n'écoute que sur l'adresse du réseau local, la session expire quand on ferme XendMe, chemins de fichiers
  assainis (pas de `..`, pas de nom absolu), taille limitée, aucune exécution de fichier reçu. Depuis la 1.2
  (décision de Roger du 12/12/2026, à la demande des premiers utilisateurs) : tous les types de fichiers sont
  acceptés ; chaque fichier reçu porte la marque Windows Zone.Identifier (zone 3), les programmes sont signalés
  sur le PC, et un fichier partagé au téléphone est toujours servi en pièce jointe, isolé (CSP sandbox).
- **Mises à jour** (décision de Roger du 13/12/2026) : depuis la 1.3, vérification automatique au démarrage,
  désactivable sur la page du PC. Une seule requête GET vers `https://xendme.nealix.org/version.json` (écrit par
  `outils/compteur.py`), rien d'autre envoyé, jamais de téléchargement ni d'installation automatique ; bandeau et
  bouton qui ouvre la page de téléchargement du site. Toute nouvelle connexion de l'application à Internet doit être
  annoncée dans la section « Tes données » du site.
- **Langue** : interface en français d'abord, anglais ensuite (fichiers de traduction dès le départ).
- **Licence** : open source Apache 2.0, comme Motivy (à confirmer par Roger au moment de publier).

## Prérequis sur le PC de Roger

Go n'est pas installé (vérifié le 10/12/2026). Première action du jalon 1 : `winget install GoLang.Go`, puis
rouvrir le terminal et vérifier `go version`. Gratuit, local : pas besoin de demander.

## Code à réutiliser

`C:\xampp\htdocs\Projets\nealix\motivy\publisher\videos\recevoir.py` : récepteur Wi-Fi + QR code de Motivy (118 lignes,
Python). Il résout déjà : adresse IP locale, code dans l'URL, envoi par PUT, noms de fichiers sûrs, conseil
« Taille réelle » pour iOS. Le porter en Go est le point de départ du jalon 1.

## Prouver, pas déclarer

- Chaque jalon se vérifie pour de vrai : envoi d'un fichier de plus de 1 Go, comparaison de l'empreinte SHA-256 avant et
  après (identique = qualité d'origine prouvée), coupure du Wi-Fi au milieu puis reprise.
- Le parcours téléphone se teste avec Playwright en émulation iPhone et Android (navigateur isolé, jamais celui de Roger),
  captures à l'appui. Le test sur un vrai iPhone est demandé à Roger avec une liste de cases à cocher.
- Tests Go (`go test ./...`) verts avant chaque commit.

## Style

- Interface sobre (noir, blanc, une couleur d'accent), police Inter, gros boutons, aucun emoji, aucun tiret cadratin.
- Textes courts, en tutoiement, comme Motivy.
