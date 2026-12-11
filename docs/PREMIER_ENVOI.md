# Premier envoi avec XendMe

Compte deux minutes la première fois, dix secondes ensuite.

## 1. Lancer XendMe sur le PC

- **Windows** : double-clique sur `xendme-windows-amd64.exe`.
  - Si Windows affiche « Windows a protégé votre ordinateur » : « Informations complémentaires », puis
    « Exécuter quand même ». Ce message apparaît parce que XendMe n'est pas signé par un éditeur payant.
  - Si le pare-feu demande l'accès au réseau : coche **Réseaux privés** et autorise.
- **Linux** : lance « XendMe » depuis le menu des applications (paquet .deb) ou `./xendme-linux-amd64`.

Une fenêtre noire s'ouvre (laisse-la ouverte : la fermer arrête XendMe) et ton navigateur affiche la page de XendMe
avec un QR code.

## 2. Scanner le QR code

Le téléphone doit être sur **le même Wi-Fi** que le PC, pas en 4G ou 5G.

Ouvre l'appareil photo, vise le QR code, touche le lien qui apparaît. La page « Envoyer vers le PC » s'ouvre dans
le navigateur. Sur le PC, la page affiche « Téléphone connecté ».

Rien ne s'ouvre ? Sur la page du PC, « Rien ne s'ouvre sur le téléphone ? » donne l'adresse à taper à la main et
les vérifications à faire.

## 3. Envoyer des vidéos du téléphone vers le PC

1. Touche **Choisir des vidéos**, puis choisis dans ta photothèque.
2. Sur iPhone, si iOS propose une taille ou un format, choisis « Taille réelle » ou « Actuel » : c'est ce qui
   garde la qualité d'origine.
3. L'envoi démarre tout seul, avec une barre par fichier. Garde l'écran allumé.
4. Sur le PC, les fichiers arrivent dans `Vidéos\XendMe`. Le bouton **Ouvrir le dossier** l'ouvre.

Si le Wi-Fi coupe, la page affiche « Connexion perdue, reprise automatique... » et repart d'elle-même là où elle
s'était arrêtée.

Pour recevoir ailleurs (un disque de montage, par exemple) : **Changer**, puis le chemin complet, comme
`D:\Montage`. XendMe s'en souvient.

## 4. Envoyer un fichier du PC vers le téléphone

1. Glisse la vidéo dans la zone « Glisse ici une vidéo ou une photo » de la page du PC (ou **Ajouter**).
2. Sur le téléphone, elle apparaît sous « Reçu du PC ». Touche **Télécharger**.
3. iPhone : ouvre l'app Fichiers > Téléchargements, touche la vidéo, puis Partager > Enregistrer la vidéo.
   Android : elle est dans Téléchargements.

## 5. Terminer

Ferme la fenêtre noire de XendMe. Le lien du QR code ne marche plus, les fichiers déposés pour le téléphone sont
effacés du PC. Les fichiers reçus restent dans ton dossier.
