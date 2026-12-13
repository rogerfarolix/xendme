# Plan de Relais, jalon par jalon

Cocher chaque jalon une fois vérifié pour de vrai, avec une ligne « Vérifié : ... ».

Le projet s'appelait « Relais » pendant les jalons 1 à 7 ; il est renommé **XendMe** le 11/12/2026 (décision de
Roger). Les comptes rendus ci-dessous gardent l'ancien nom.

- [x] **1. Socle Go** : module Go, serveur HTTP sur l'IP locale, code de session aléatoire, QR code affiché dans une
  page locale du PC, page téléphone minimale. Port du récepteur de Motivy (`recevoir.py`). Tests de base.
  Vérifié le 11/12/2026 : `go test ./...` vert (codes, noms assainis, refus .exe et `..`, page PC refusée sous un autre
  nom d'hôte) ; `relais.exe` lancé pour de vrai, écoute seulement sur 192.168.1.67:8790 (téléphone) et 127.0.0.1
  (page du PC), contrôlé avec `Get-NetTCPConnection` ; `e2e/parcours.js` en émulation iPhone 15 : fichier de 200 Mo
  envoyé par l'IP du Wi-Fi, SHA-256 identique avant et après, aucune erreur de console, captures relues.
- [x] **2. Téléphone vers PC, qualité d'origine** : envoi par morceaux avec reprise, écriture en flux, noms et dates
  d'origine, barre de progression, dossier de réception configurable. Vérifier : fichier de 2 Go, SHA-256 identique,
  coupure réseau simulée puis reprise.
  Vérifié le 11/12/2026 : tests Go (envoi en morceaux, date conservée, connexion coupée au milieu d'un morceau puis
  reprise au bon octet, mauvaise position refusée, dossier changé depuis le PC). Pour de vrai avec `relais.exe` sur
  l'IP du Wi-Fi : fichier de 2 Go (2 147 483 648 octets) envoyé par `COUPURE=1 e2e/parcours.js` en émulation Pixel 7
  puis iPhone 15, réseau du téléphone coupé 5 s à 30 %, reprise automatique, SHA-256 identique (8cacc7a8...17b6) ;
  mémoire de Relais entre 16,2 et 16,8 Mo pendant l'envoi (60 mesures) ; date de modification identique à la
  milliseconde ; changement de dossier par la page du PC (chemin relatif refusé) et enregistrement dans les réglages.
- [x] **3. Parcours iPhone** : test Playwright en émulation iPhone, consignes « Taille réelle » / « Plus compatible » avec
  captures, liste de vérification à faire par Roger sur un vrai iPhone.
  Vérifié le 11/12/2026 : `e2e/parcours.js` avec le moteur WebKit (celui de Safari) en émulation iPhone 15, SE et
  15 Pro Max, et Chromium en Pixel 7 et Galaxy S9+ : 300 Mo et 2 Go, coupure de 5 s, SHA-256 identique partout,
  aucune erreur de console. WebKit a révélé une corruption (chaque morceau remplacé par le premier) : corrigée
  (morceau lu en mémoire) et rendue impossible à manquer (CRC-32 par morceau vérifié par le PC, test Go dédié).
  Consigne et liste de vérification dans `docs/IPHONE.md`. **Reste : Roger passe la liste sur un vrai iPhone**
  (libellés exacts d'iOS et captures réelles à reporter dans la consigne).
- [x] **4. PC vers téléphone** : glisser-déposer sur le PC, liste des fichiers sur la page du téléphone, téléchargement
  avec reprise, consigne d'enregistrement dans Photos. Vérifier : SHA-256 identique après téléchargement.
  Vérifié le 11/12/2026 : tests Go (téléchargement complet, reprise par `Range` + `If-Range` en 206, retrait,
  dossier temporaire effacé en fermant, dépôt impossible depuis le téléphone). `e2e/telechargement.js` sur
  `relais.exe` : fichier déposé par la page du PC puis téléchargé par le téléphone émulé, WebKit iPhone 15 (2 Go et
  300 Mo), iPhone SE (300 Mo), Chromium Pixel 7 (2 Go) : SHA-256 identique, nom accentué conservé
  (« Montage final été.mp4 »), aucune erreur de console. Reprise réelle : téléchargement de 2 Go coupé à 91 Mo
  par curl, repris avec `-C -` (HTTP 206), empreinte identique. Consigne iPhone (Fichiers > Téléchargements >
  Partager > Enregistrer la vidéo) et Android affichées : à confirmer sur un vrai iPhone (`docs/IPHONE.md`).
- [x] **5. Interface soignée** : page PC et page téléphone finales (sobres, Inter, gros boutons), français et anglais,
  états d'erreur clairs (pas le même Wi-Fi, session expirée, espace disque plein).
  Vérifié le 11/12/2026 : Inter embarquée dans l'exécutable (aucune requête vers Internet), page du PC en deux
  colonnes (une seule en fenêtre étroite), « Téléphone connecté » / « En attente du téléphone », aide « Rien ne
  s'ouvre ? » (même Wi-Fi, pare-feu Windows, adresse à taper), espace libre affiché et contrôlé avant chaque envoi
  (507 si le fichier ne tient pas, test Go), états vides rédigés, erreurs en ligne au lieu de fenêtres d'alerte.
  Captures relues en français et en anglais (navigateur en `en-US`), PC large et étroit, iPhone en WebKit.
  États d'erreur provoqués pour de vrai : Relais arrêté pendant que les pages sont ouvertes (téléphone : « Le PC ne
  répond plus... », PC : « Relais est fermé... »), puis relancé (téléphone : « Relais a été fermé sur le PC.
  Rescanne le QR code. »). Toutes les clés de traduction présentes dans les deux langues, espaces insécables en
  français, aucun tiret cadratin. Série de bout en bout rejouée après la refonte : 2 Go WebKit avec coupure,
  300 Mo Chromium avec coupure, téléchargements 300 Mo et 2 Go, SHA-256 identique partout. Captures dans
  `docs/captures/`.
- [x] **6. Sécurité** : revue complète (code de session en temps constant, chemins, limites, en-têtes), tests dédiés.
  Faire passer l'agent `auditeur-securite`.
  Vérifié le 11/12/2026 : agent `auditeur-securite` passé sur tout le dépôt, verdict « déployable », 0 faille
  critique ou haute, 2 moyennes et 5 basses, toutes traitées : `-ip` refuse 0.0.0.0, IPv6 et adresses publiques
  (vérifié au lancement) ; place disque réservée pour la somme des envois ouverts et revérifiée à chaque morceau ;
  envois abandonnés effacés après 30 min, envois terminés oubliés après 10 min, liste des reçus plafonnée à 100
  pour la page du PC ; restes d'un Relais tué effacés au démarrage (vérifié pour de vrai) ; noms réservés Windows
  complétés (`NUL.x`, `COM0`) ; HTTP en clair documenté comme limite de la v1 (cahier des charges et aide de la page
  du PC « Wi-Fi de confiance »). Tests dédiés dans `internal/serveur/securite_test.go` : chemins piégés encodés,
  en-têtes de sécurité sur toutes les réponses (404 compris), aucun CORS, page du PC refusée sous tout autre hôte,
  noms de fichiers piégés, aucun `innerHTML` ni ressource externe dans les pages, demandes démesurées, envois
  abandonnés, restes temporaires, plafond des reçus. `go vet` Windows et Linux, `go test ./...` vert, parcours de
  bout en bout rejoués. Non fait : `govulncheck` (installation refusée par le mode automatique) ; seule dépendance
  hors bibliothèque standard : `rsc.io/qr` v0.2.0.
- [x] **7. Livraison** : GitHub Action qui compile Windows et Linux, README avec captures, guide « premier envoi ».
  **Arrêt : publication soumise à l'accord de Roger** (nom définitif, dépôt public, release).
  Publié le 11/12/2026 avec l'accord de Roger, sous le nom XendMe : dépôt public github.com/rogerfarolix/xendme,
  Action verte sur GitHub (tests Windows et Linux, binaires, release), release v1.0.0 publiée (6 fichiers +
  SHA256SUMS ; .exe téléchargé, empreinte conforme, `-version` = 1.0.0), landing page https://xendme.nealix.org
  (HTTPS Let's Encrypt, CSP stricte, `construire.py` et `.git` refusés en 403, liens de téléchargement en 206,
  vérifiée en ligne avec Playwright en grand écran, iPhone, 320 px et anglais).
  Préparation :
  `.github/workflows/compiler.yml` (tests Windows et Linux, binaires Windows amd64, Linux amd64 et arm64, paquets
  .deb, SHA256SUMS ; release en **brouillon** seulement sur une étiquette `v*`), `packaging/linux/` (.deb avec
  entrée de menu et icône), option `-version`, `README.md` avec captures, `docs/PREMIER_ENVOI.md`.
  Vérifié en local : compilation croisée des quatre cibles (Windows, Linux amd64 et arm64, macOS arm64), YAML
  valide ; dans un conteneur Ubuntu 24.04, `.deb` construit par le script, installé avec apt, `relais -version`,
  envoi de 50 Mo reçu avec SHA-256 identique et date d'origine conservée, aucun reste après SIGTERM.

## Version 1.1 (conception : `docs/superpowers/specs/2026-12-11-v1.1-design.md`)

- [x] **8. Propositions de design** : 3 ou 4 propositions animées (PC et téléphone) côte à côte, choix de Roger.
- [x] **9. Application Windows** : fenêtre native WebView2, sans console, retour au navigateur si WebView2 manque.
- [x] **10. Interface retenue** : codée sur les pages PC et téléphone, français et anglais, animations sobres.
- [x] **11. Qualité prouvée** : empreinte SHA-256 calculée par le téléphone, vérifiée par le PC, affichée des deux côtés.
- [x] **12. Vidéos iPhone d'origine** : test réel « Photothèque » contre « Choisir un fichier » avec Roger, consigne
  mise à jour, release 1.1.

Vérifié (jalons 8 à 11, 12/12/2026) : choix du design délégué par Roger ; fenêtre WebView2 vérifiée par CDP,
fermeture, repli navigateur avec boîte d'arrêt, deux instances ; empreinte SHA-256 de bout en bout (2 Go avec
coupure, reprise après rechargement, verdict tardif) ; relecture finale indépendante (0 critique, 4 importants
corrigés). Jalon 12 : test réel sur iPhone 12 fait avec Roger (voir
`docs/IPHONE.md`) : Photothèque = vidéo compressée par iOS, « Choisir un fichier » = original HEVC ; consigne et
avertissement en place. Release v1.1.0 publiée le 12/12/2026 après accord de Roger : CI verte (tests Windows et Linux), empreintes
des six fichiers vérifiées, `xendme-windows-amd64.exe -version` = « XendMe 1.1.0 », lien « latest » du site
en 200, site redéployé et réponse iPhone en ligne.

## Version 1.2 (12/12/2026, demandes des premiers utilisateurs)

- [x] **13. Tous les types de fichiers, compteur, transparence** : envoi de n'importe quel fichier dans les deux
  sens (marque Windows « venu d'Internet » sur chaque fichier reçu, programmes signalés sur le PC, partage au
  téléphone toujours en pièce jointe et isolé) ; compteur de téléchargements sur le site (lu sur GitHub toutes les
  heures par le serveur, `outils/compteur.py`) ; section « Tes données » sur le site.
  Vérifié : `go test ./...` vert (nouveaux tests : tous les types, nom vide refusé, programmes, marque
  Zone.Identifier, date d'origine gardée malgré la marque, partage sans rendu) ; envoi réel d'un PDF de 30 Mo
  (WebKit iPhone 15) et d'un .exe (Chromium Pixel 7), empreintes identiques, marque `ZoneId=3` lue sur le .exe
  reçu, badge « programme » affiché sur le PC. Release v1.2.0 publiée le 12/12/2026 après accord de Roger :
  CI verte, empreintes des six fichiers vérifiées, `-version` = « XendMe 1.2.0 » et version visible dans les
  propriétés de l'exe, lien « latest » en 200 ; site redéployé, compteur en ligne (29), tâche cron horaire installée
  sur le serveur, guide Windows et section « Tes données » vérifiés en ligne (français, anglais, mobile).

## Version 1.3 (13/12/2026)

- [x] **14. Être prévenu des mises à jour** : vérification au démarrage (désactivable), bandeau « XendMe x.y.z est
  disponible » et bouton qui ouvre la page de téléchargement, version affichée en bas de la page du PC ;
  `outils/compteur.py` publie `version.json` (dernière version publiée sur GitHub) ; section « Tes données »,
  FAQ et README mis à jour. Vérifié : `go test ./...` vert (comparaison de versions, réponse farfelue, trop longue,
  trop lente, réglage par défaut actif, réglage depuis le PC seulement, adresse ouverte fixe) ; de bout en bout
  avec un faux site local annonçant 1.3.0 et une compilation 1.2.0, réglages isolés : une requête au lancement et
  bandeau affiché, case décochée enregistrée et bandeau masqué, aucune requête au lancement suivant, requête
  aussitôt la case recochée. Release v1.3.0 publiée le 13/12/2026 après accord de Roger : CI verte, empreintes des
  six fichiers vérifiées, `-version` = « XendMe 1.3.0 » et version dans les propriétés de l'exe, lien « latest » en
  200 ; `version.json` en ligne à 1.3.0 ; en réel, une compilation 1.2.9 interrogeant le vrai site affiche le
  bandeau « XendMe 1.3.0 est disponible ».

## Version 2 (cadrage la semaine du 14/12/2026)

Application web installable xendme.nealix.org, envoi entre deux appareils quelconques sur le même Wi-Fi (WebRTC,
fichiers en direct), service de mise en relation sur le VPS, application PC branchée dessus.
