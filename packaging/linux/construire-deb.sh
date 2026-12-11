#!/usr/bin/env bash
# Construit un paquet .deb à partir d'un binaire Linux déjà compilé.
# Usage : construire-deb.sh <version> <amd64|arm64> <binaire> <dossier de sortie>
set -euo pipefail
version="$1"; arch="$2"; binaire="$3"; sortie="$4"
ici="$(cd "$(dirname "$0")" && pwd)"
racine="$(mktemp -d)"
trap 'rm -rf "$racine"' EXIT

install -Dm755 "$binaire" "$racine/usr/bin/xendme"
install -Dm644 "$ici/xendme.desktop" "$racine/usr/share/applications/xendme.desktop"
install -Dm644 "$ici/xendme.svg" "$racine/usr/share/icons/hicolor/scalable/apps/xendme.svg"
mkdir -p "$racine/DEBIAN"
cat > "$racine/DEBIAN/control" <<CONTROLE
Package: xendme
Version: ${version}
Architecture: ${arch}
Maintainer: Roger Gnanih
Section: net
Priority: optional
Depends: xdg-utils
Description: Envoyer des vidéos du téléphone au PC par le Wi-Fi, sans compte
 On lance XendMe, on scanne le QR code avec le téléphone et on envoie ou reçoit
 des vidéos et des photos en qualité d'origine, par le réseau local.
CONTROLE
# Nom sans version : le lien « dernière version » de GitHub reste valable d'une version à l'autre.
dpkg-deb --build --root-owner-group "$racine" "$sortie/xendme-linux-${arch}.deb"
