# Plan de Relais, jalon par jalon

Cocher chaque jalon une fois vérifié pour de vrai, avec une ligne « Vérifié : ... ».

- [x] **1. Socle Go** : module Go, serveur HTTP sur l'IP locale, code de session aléatoire, QR code affiché dans une
  page locale du PC, page téléphone minimale. Port du récepteur de Motivy (`recevoir.py`). Tests de base.
  Vérifié le 11/12/2026 : `go test ./...` vert (codes, noms assainis, refus .exe et `..`, page PC refusée sous un autre
  nom d'hôte) ; `relais.exe` lancé pour de vrai, écoute seulement sur 192.168.1.67:8790 (téléphone) et 127.0.0.1
  (page du PC), contrôlé avec `Get-NetTCPConnection` ; `e2e/parcours.js` en émulation iPhone 15 : fichier de 200 Mo
  envoyé par l'IP du Wi-Fi, SHA-256 identique avant et après, aucune erreur de console, captures relues.
- [ ] **2. Téléphone vers PC, qualité d'origine** : envoi par morceaux avec reprise, écriture en flux, noms et dates
  d'origine, barre de progression, dossier de réception configurable. Vérifier : fichier de 2 Go, SHA-256 identique,
  coupure réseau simulée puis reprise.
- [ ] **3. Parcours iPhone** : test Playwright en émulation iPhone, consignes « Taille réelle » / « Plus compatible » avec
  captures, liste de vérification à faire par Roger sur un vrai iPhone.
- [ ] **4. PC vers téléphone** : glisser-déposer sur le PC, liste des fichiers sur la page du téléphone, téléchargement
  avec reprise, consigne d'enregistrement dans Photos. Vérifier : SHA-256 identique après téléchargement.
- [ ] **5. Interface soignée** : page PC et page téléphone finales (sobres, Inter, gros boutons), français et anglais,
  états d'erreur clairs (pas le même Wi-Fi, session expirée, espace disque plein).
- [ ] **6. Sécurité** : revue complète (code de session en temps constant, chemins, limites, en-têtes), tests dédiés.
  Faire passer l'agent `auditeur-securite`.
- [ ] **7. Livraison** : GitHub Action qui compile Windows et Linux, README avec captures, guide « premier envoi ».
  **Arrêt : publication soumise à l'accord de Roger** (nom définitif, dépôt public, release).
