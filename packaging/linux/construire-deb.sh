#!/usr/bin/env bash
# Construit un paquet .deb à partir d'un binaire Linux déjà compilé.
# Usage : construire-deb.sh <version> <amd64|arm64> <binaire> <dossier de sortie>
set -euo pipefail
version="$1"; arch="$2"; binaire="$3"; sortie="$4"
ici="$(cd "$(dirname "$0")" && pwd)"
racine="$(mktemp -d)"
trap 'rm -rf "$racine"' EXIT

install -Dm755 "$binaire" "$racine/usr/bin/relais"
install -Dm644 "$ici/relais.desktop" "$racine/usr/share/applications/relais.desktop"
install -Dm644 "$ici/relais.svg" "$racine/usr/share/icons/hicolor/scalable/apps/relais.svg"
mkdir -p "$racine/DEBIAN"
cat > "$racine/DEBIAN/control" <<CONTROLE
Package: relais
Version: ${version}
Architecture: ${arch}
Maintainer: Roger Gnanih
Section: net
Priority: optional
Depends: xdg-utils
Description: Envoyer des vidéos du téléphone au PC par le Wi-Fi, sans compte
 On lance Relais, on scanne le QR code avec le téléphone et on envoie ou reçoit
 des vidéos et des photos en qualité d'origine, par le réseau local.
CONTROLE
dpkg-deb --build --root-owner-group "$racine" "$sortie/relais_${version}_${arch}.deb"
