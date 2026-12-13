# XendMe

Envoie tes vidéos du téléphone au PC, et l'inverse, en qualité d'origine, par le Wi-Fi de la maison.
Sans compte, sans application à installer sur le téléphone, sans rien qui passe par Internet.

![Page du PC](docs/captures/pc.png)

## Comment ça marche

1. Sur le PC, lance XendMe : une page s'ouvre avec un QR code.
2. Sur le téléphone, scanne le QR code avec l'appareil photo.
3. Touche « Choisir des vidéos » : elles arrivent dans `Vidéos\XendMe` (sous Linux, `~/Vidéos/XendMe`), à l'octet près.

Dans l'autre sens, glisse un fichier dans la page du PC : il apparaît sur le téléphone avec un bouton Télécharger.

| Téléphone | Fichiers venant du PC | Coupure du Wi-Fi |
|---|---|---|
| ![](docs/captures/iphone-accueil.png) | ![](docs/captures/iphone-du-pc.png) | ![](docs/captures/iphone-coupure.png) |

Le guide pas à pas est dans [docs/PREMIER_ENVOI.md](docs/PREMIER_ENVOI.md).

## Ce que XendMe garantit

- **Qualité d'origine** : aucun réencodage. Le fichier reçu a la même empreinte SHA-256 que l'original
  (vérifié sur des fichiers de 2 Go). Nom et date d'origine conservés.
- **Gros fichiers** : envoi par morceaux de 16 Mo, écrit au fil de l'eau ; la mémoire de XendMe reste vers 17 Mo
  pendant un envoi de 2 Go.
- **Coupure du Wi-Fi** : l'envoi reprend là où il s'était arrêté. Chaque morceau porte un CRC-32 vérifié par le PC.
- **Rien ne sort de chez toi** : XendMe n'écoute que sur l'adresse du réseau local, la page du PC seulement sur
  127.0.0.1. Aucune télémétrie, aucune ressource chargée depuis Internet. Seule exception, depuis la 1.3 : au
  démarrage, une requête vers `https://xendme.nealix.org/version.json` pour annoncer une nouvelle version
  (désactivable en bas de la fenêtre, rien n'est jamais téléchargé ni installé automatiquement).
- **Session éphémère** : le lien du QR code contient un code aléatoire de 128 bits qui disparaît quand tu fermes
  XendMe. Tous les types de fichiers passent ; aucun fichier reçu n'est jamais ouvert par XendMe, chacun porte la
  marque « venu d'Internet » de Windows (avertissement avant d'ouvrir un programme), et les programmes reçus sont
  signalés sur le PC.

Limite à connaître : les échanges passent en HTTP sur le réseau local. Utilise XendMe sur un Wi-Fi de confiance
(maison, bureau) ; sur un Wi-Fi public, un voisin de réseau pourrait voir les fichiers.

## Installer

Télécharge la dernière version dans les Releases :

- **Windows 10 / 11** : `xendme-windows-amd64.exe`, à double-cliquer. Aucun programme à installer.
- **Ubuntu / Debian** : `xendme-linux-amd64.deb` (`sudo apt install ./xendme-linux-amd64.deb`), ou le binaire seul
  `xendme-linux-amd64` (`chmod +x` puis `./xendme-linux-amd64`).

Windows SmartScreen affiche « Windows a protégé votre ordinateur » car l'exécutable n'est pas signé :
clique sur « Informations complémentaires » puis « Exécuter quand même ». Au premier lancement, autorise XendMe sur
les **réseaux privés** quand le pare-feu le demande, sinon le téléphone ne pourra pas joindre le PC.

Téléphones : iPhone (iOS 16 ou plus, Safari) et Android (Chrome).

## Options

```
xendme -dossier "D:\Montage"   dossier de réception (retenu pour les fois suivantes)
xendme -port 8790              port pour le téléphone (un autre est pris s'il est occupé)
xendme -ip 192.168.1.20        adresse locale à utiliser si la détection se trompe
xendme -sans-navigateur        ne pas ouvrir la page du PC
xendme -version
```

## Compiler soi-même

Il faut Go (version indiquée dans `go.mod`).

```
go test ./...
go build -o xendme.exe ./cmd/xendme
```

Tests de bout en bout (Playwright, navigateurs isolés) : `e2e/parcours.js` (téléphone vers PC, avec coupure du
réseau) et `e2e/telechargement.js` (PC vers téléphone). Les instructions sont en tête de chaque fichier.

## Organisation du code

| Dossier | Rôle |
|---|---|
| `cmd/xendme` | point d'entrée : adresse locale, écoute, ouverture de la page du PC |
| `internal/serveur` | pages, envoi par morceaux, téléchargements, sécurité |
| `internal/fichiers` | noms de fichiers assainis, création sans écrasement |
| `internal/session` | codes de session et comparaison en temps constant |
| `internal/reseau` | détection de l'adresse du réseau local |
| `internal/reglages` | dossier de réception retenu |
| `web` | pages du PC et du téléphone, traductions, police Inter (licence OFL) |
