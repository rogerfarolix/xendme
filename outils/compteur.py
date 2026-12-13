"""Écrit, à partir de l'API publique de GitHub, deux fichiers JSON du site :
- le nombre total de téléchargements de XendMe (toutes versions, exe et .deb), que le site affiche ;
- version.json, la dernière version publiée, que l'application lit au démarrage pour annoncer une mise à jour.
Lancé toutes les heures par cron sur le serveur du site :
    17 * * * * cd <clone du dépôt> && python3 outils/compteur.py site/telechargements.json
Ni le navigateur des visiteurs ni l'application n'interrogent GitHub directement."""
import json
import os
import re
import sys
import tempfile
import urllib.request
from datetime import datetime, timezone

API = "https://api.github.com/repos/rogerfarolix/xendme/releases?per_page=100"


def total(versions):
    """Somme des téléchargements des fichiers de l'application (les empreintes SHA256SUMS ne comptent pas)."""
    return sum(a["download_count"] for v in versions for a in v.get("assets", [])
               if not a["name"].upper().startswith("SHA256SUMS"))


def derniere_version(versions):
    """Plus haute version publiée (ni brouillon ni préversion), au format 1.2.3, ou None."""
    publiees = []
    for v in versions:
        tag = v.get("tag_name", "").lstrip("v")
        if v.get("draft") or v.get("prerelease") or not re.fullmatch(r"\d{1,4}\.\d{1,4}\.\d{1,4}", tag):
            continue
        publiees.append(tuple(int(x) for x in tag.split(".")))
    return ".".join(map(str, max(publiees))) if publiees else None


def ecrire(chemin, donnees):
    """Écriture atomique : le site ne sert jamais un fichier à moitié écrit."""
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(os.path.abspath(chemin)), suffix=".tmp")
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(donnees, f)
    os.chmod(tmp, 0o644)
    os.replace(tmp, chemin)


def main(sortie):
    req = urllib.request.Request(API, headers={"Accept": "application/vnd.github+json", "User-Agent": "xendme-compteur"})
    with urllib.request.urlopen(req, timeout=20) as r:
        versions = json.load(r)
    donnees = {"total": total(versions), "maj": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")}
    ecrire(sortie, donnees)
    print(donnees)
    version = derniere_version(versions)
    if version:
        ecrire(os.path.join(os.path.dirname(os.path.abspath(sortie)), "version.json"), {"version": version})
        print({"version": version})


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "site/telechargements.json")
