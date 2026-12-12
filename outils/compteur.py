"""Écrit le nombre total de téléchargements de XendMe (toutes versions, exe et .deb) dans un fichier JSON
que le site affiche. Lancé toutes les heures par cron sur le serveur du site :
    17 * * * * cd <clone du dépôt> && python3 outils/compteur.py site/telechargements.json
Le chiffre vient de l'API publique de GitHub : le navigateur des visiteurs n'interroge jamais GitHub."""
import json
import os
import sys
import tempfile
import urllib.request
from datetime import datetime, timezone

API = "https://api.github.com/repos/rogerfarolix/xendme/releases?per_page=100"


def total(versions):
    """Somme des téléchargements des fichiers de l'application (les empreintes SHA256SUMS ne comptent pas)."""
    return sum(a["download_count"] for v in versions for a in v.get("assets", [])
               if not a["name"].upper().startswith("SHA256SUMS"))


def main(sortie):
    req = urllib.request.Request(API, headers={"Accept": "application/vnd.github+json", "User-Agent": "xendme-compteur"})
    with urllib.request.urlopen(req, timeout=20) as r:
        versions = json.load(r)
    donnees = {"total": total(versions), "maj": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")}
    # Écriture atomique : le site ne lit jamais un fichier à moitié écrit.
    dossier = os.path.dirname(os.path.abspath(sortie))
    fd, tmp = tempfile.mkstemp(dir=dossier, suffix=".tmp")
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(donnees, f)
    os.chmod(tmp, 0o644)
    os.replace(tmp, sortie)
    print(donnees)


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "site/telechargements.json")
