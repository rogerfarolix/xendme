"""Construit site/index.html (français) et site/en/index.html (anglais) depuis un seul modèle.
Usage : python site/construire.py"""
from pathlib import Path
from string import Template
import hashlib

ICI = Path(__file__).parent
DEPOT = "https://github.com/rogerfarolix/xendme"
DL = DEPOT + "/releases/latest/download/"
NBSP = "\u00a0"

# Icônes au trait (24 × 24), blanches, dessinées pour XendMe.
ICONES = {
    "qualite": '<rect x="3" y="5" width="18" height="14" rx="3"/><path d="m8.5 12 2.5 2.5 4.5-5"/>',
    "reprise": '<path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/>',
    "sens": '<path d="M4 8h14l-4-4M20 16H6l4 4"/>',
    "compte": '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.6-6 8-6 1.4 0 2.7.2 3.8.6"/><path d="m16 17 5 5m0-5-5 5"/>',
    "maison": '<path d="M3 11 12 4l9 7"/><path d="M5 10v10h14V10"/><path d="M9.5 15.5a3.5 3.5 0 0 1 5 0"/><circle cx="12" cy="18" r=".6"/>',
    "code": '<path d="m8 7-5 5 5 5M16 7l5 5-5 5M13.5 4l-3 16"/>',
    "telephone": '<rect x="7" y="2.5" width="10" height="19" rx="2.5"/><path d="M11 18.5h2"/>',
    "portable": '<rect x="4" y="5" width="16" height="11" rx="1.5"/><path d="M2 19h20"/>',
    "tablette": '<rect x="4.5" y="2.5" width="15" height="19" rx="2.5"/><path d="M11 18.5h2"/>',
}


def icone(nom, taille=44):
    return (f'<svg width="{taille}" height="{taille}" viewBox="0 0 24 24" fill="none" stroke="currentColor" '
            f'stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{ICONES[nom]}</svg>')


def logo(n):
    return LOGO.replace('id="lg"', f'id="lg{n}"').replace("url(#lg)", f"url(#lg{n})")


LOGO = ('<svg width="34" height="34" viewBox="0 0 64 64" aria-hidden="true"><defs><linearGradient id="lg" x1="0" y1="0" x2="1" y2="1">'
        '<stop offset="0" stop-color="#ff9898"/><stop offset="1" stop-color="#8054ff"/></linearGradient></defs>'
        '<rect width="64" height="64" rx="18" fill="url(#lg)"/><path d="M18 24h24l-6-6M46 40H22l6 6" fill="none" stroke="#fff" '
        'stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/></svg>')

PLUS = '<span class="plus" aria-hidden="true"></span>'

MODELE = Template("""<!doctype html>
<html lang="${lang}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>${titre_page}</title>
<meta name="description" content="${description}">
<link rel="canonical" href="https://xendme.nealix.org${chemin}">
<link rel="alternate" hreflang="fr" href="https://xendme.nealix.org/">
<link rel="alternate" hreflang="en" href="https://xendme.nealix.org/en/">
<link rel="alternate" hreflang="x-default" href="https://xendme.nealix.org/en/">
<meta property="og:type" content="website">
<meta property="og:title" content="${titre_page}">
<meta property="og:description" content="${description}">
<meta property="og:url" content="https://xendme.nealix.org${chemin}">
<meta property="og:image" content="https://xendme.nealix.org/img/og.png">
<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#000000">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="preload" href="/fonts/poppins-600.woff2" as="font" type="font/woff2" crossorigin>
<link rel="preload" href="/fonts/poppins-400.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="/style.css?v=${version_css}">
<script type="application/ld+json">{"@context":"https://schema.org","@type":"SoftwareApplication","name":"XendMe","operatingSystem":"Windows, Linux","applicationCategory":"UtilitiesApplication","offers":{"@type":"Offer","price":"0","priceCurrency":"EUR"},"license":"https://www.apache.org/licenses/LICENSE-2.0","url":"https://xendme.nealix.org/"}</script>
</head>
<body>
<header class="menu">
  <div class="cadre menu-in">
    <a class="logo" href="${chemin}">${logo1}<span>XendMe</span></a>
    <nav aria-label="${nav_label}">
      <a class="lien" href="#comment">${nav_comment}</a>
      <a class="lien" href="#donnees">${nav_donnees}</a>
      <a class="lien" href="#questions">${nav_questions}</a>
      <a class="bouton" href="#telecharger">${nav_telecharger}</a>
    </nav>
  </div>
</header>
<div class="haut">
  <div class="lignes" aria-hidden="true"></div>
  <img class="deco halo" src="/img/deco/halo.svg" alt="" width="538" height="538">
  <img class="deco sphere s1" src="/img/deco/sphere.svg" alt="" width="136" height="136">
  <img class="deco sphere s2" src="/img/deco/sphere.svg" alt="" width="136" height="136">
  <img class="deco sphere s3" src="/img/deco/sphere.svg" alt="" width="136" height="136">


  <section class="accueil">
    <h1>${h1_a}<br>${h1_b}</h1>
    <p class="chapo">${chapo}</p>
    <a class="bouton" href="${dl}xendme-windows-amd64.exe" data-aide="windows">${cta_windows}</a>
    <p class="precision">${precision}</p>
    <p class="compteur" data-compteur data-un="${compteur_un}" data-plusieurs="${compteur_plusieurs}" hidden></p>
    <div class="vitrine">
      <img class="courbe" src="/img/deco/courbe.svg" alt="" width="1446" height="474">
      <div class="ecran">
        <img class="ecran-pc" src="/img/${img_pc}" width="1770" height="1020" alt="${alt_pc}">
        <img class="ecran-tel" src="/img/${img_tel}" width="590" height="989" alt="${alt_tel}">
      </div>
    </div>
  </section>
</div>

<main>
  <section class="cadre atouts" id="garanties">
    <h2>${h2_garanties}</h2>
    <p class="intro">${garanties_intro}</p>
    <div class="grille">
      <article class="carte"><div class="tuile">${i_qualite}</div><h3>${b1_titre}</h3><p>${b1_texte}</p></article>
      <article class="carte"><div class="tuile">${i_reprise}</div><h3>${b2_titre}</h3><p>${b2_texte}</p></article>
      <article class="carte"><div class="tuile vive">${i_sens}</div><h3>${b3_titre}</h3><p>${b3_texte}</p></article>
      <article class="carte"><div class="tuile">${i_compte}</div><h3>${b4_titre}</h3><p>${b4_texte}</p></article>
      <article class="carte"><div class="tuile">${i_maison}</div><h3>${b5_titre}</h3><p>${b5_texte}</p></article>
      <article class="carte"><div class="tuile">${i_code}</div><h3>${b6_titre}</h3><p>${b6_texte}</p></article>
    </div>
  </section>

  <section class="cadre orbite" id="comment">
    <div class="systeme" aria-hidden="true">
      <img class="anneaux" src="/img/deco/orbite.svg" alt="" width="678" height="678">
      <div class="centre">${logo2}</div>
      <div class="ronde">
        <span class="astre a1">${i_telephone}</span>
        <span class="astre a2">${i_portable}</span>
        <span class="astre a3">${i_tablette}</span>
        <img class="lune l1" src="/img/deco/planete.svg" alt="" width="32" height="32">
        <img class="lune l2" src="/img/deco/planete.svg" alt="" width="32" height="32">
        <img class="lune l3" src="/img/deco/planete.svg" alt="" width="32" height="32">
      </div>
    </div>
    <div class="texte">
      <h2>${h2_comment}</h2>
      <ol class="etapes">
        <li><strong>${e1_titre}</strong> ${e1_texte}</li>
        <li><strong>${e2_titre}</strong> ${e2_texte}</li>
        <li><strong>${e3_titre}</strong> ${e3_texte}</li>
      </ol>
      <a class="bouton" href="#telecharger">${nav_telecharger}</a>
    </div>
  </section>

  <div class="bande">
    <section class="cadre appareils">
      <h2>${h2_appareils}</h2>
      <ul class="marques">
        <li>iPhone</li><li>Android</li><li>Windows</li><li>Linux</li><li>Safari</li><li>Chrome</li>
      </ul>
    </section>
    <section class="cadre">
      <div class="appel">
        <div class="appel-texte">
          <p class="petit-titre">${appel_sur}</p>
          <h2>${h2_fin}</h2>
          <a class="bouton noir" href="${dl}xendme-windows-amd64.exe" data-aide="windows">${cta_windows}</a>
        </div>
        <img class="carte-monde" src="/img/deco/carte.svg" alt="" width="554" height="369">
      </div>
    </section>
  </div>

  <section class="cadre telecharger" id="telecharger">
    <div class="globe" aria-hidden="true">
      <img src="/img/deco/globe.svg" alt="" width="542" height="542">
      <img class="deco sphere s4" src="/img/deco/sphere.svg" alt="" width="136" height="136">
      <img class="deco sphere s5" src="/img/deco/sphere.svg" alt="" width="136" height="136">
    </div>
    <div class="texte">
      <h2>${h2_dl}</h2>
      <p class="intro">${dl_intro}</p>
      <a class="ligne" href="${dl}xendme-windows-amd64.exe" data-aide="windows"><span>Windows 10 ${et} 11</span><span class="ext">.exe</span></a>
      <a class="ligne" href="${dl}xendme-linux-amd64.deb"><span>Ubuntu, Debian (x86-64)</span><span class="ext">.deb</span></a>
      <a class="ligne" href="${dl}xendme-linux-arm64.deb"><span>Ubuntu, Debian (ARM64)</span><span class="ext">.deb</span></a>
      <div class="note">
        <p>${win_smartscreen}</p>
        <p>${linux_install} <code>sudo apt install ./xendme-linux-amd64.deb</code></p>
      </div>
      <a class="bouton" href="${depot}">${fin_github}</a>
    </div>
  </section>

  <section class="cadre donnees" id="donnees">
    <div class="donnees-tete">
      <h2>${h2_donnees}</h2>
      <p class="intro">${donnees_intro}</p>
    </div>
    <div class="donnees-liste">
      <article><div class="tuile petite">${i_maison}</div><div><h3>${d1_titre}</h3><p>${d1_texte}</p></div></article>
      <article><div class="tuile petite">${i_compte}</div><div><h3>${d2_titre}</h3><p>${d2_texte}</p></div></article>
      <article><div class="tuile petite">${i_qualite}</div><div><h3>${d3_titre}</h3><p>${d3_texte}</p></div></article>
      <article><div class="tuile petite vive">${i_code}</div><div><h3>${d4_titre}</h3><p>${d4_texte}</p></div></article>
    </div>
  </section>

  <section class="cadre questions" id="questions">
    <h2>${h2_faq}</h2>
    <div class="colonnes-faq"><div>${faq_a}</div><div>${faq_b}</div></div>
  </section>
</main>

<footer>
  <div class="pied">
    <div class="cadre pied-grille">
      <div><a class="logo" href="${chemin}">${logo3}<span>XendMe</span></a>
        <p>${pied_texte}</p></div>
      <div class="liens">
        <h4>${pied_sections}</h4>
        <ul><li><a href="#garanties">${pied_atouts}</a></li><li><a href="#comment">${nav_comment}</a></li><li><a href="#telecharger">${nav_telecharger}</a></li><li><a href="#donnees">${nav_donnees}</a></li><li><a href="#questions">${nav_questions}</a></li></ul>
        <ul><li><a href="${depot}">GitHub</a></li><li><a href="${depot}/blob/main/LICENSE">${pied_licence}</a></li><li><a href="${depot}/releases">${pied_versions}</a></li><li><a href="${depot}/blob/main/docs/PREMIER_ENVOI.md">${pied_guide}</a></li></ul>
        <ul><li><a href="/" data-langue="fr" hreflang="fr">Français</a></li><li><a href="/en/" data-langue="en" hreflang="en">English</a></li><li><a href="https://roger.nealix.org">${pied_contact}</a></li></ul>
      </div>
    </div>
  </div>
  <div class="cadre bas">
    <span>${pied_copyright} ${pied_vie_privee}</span>
    <a class="rond" href="${depot}" aria-label="GitHub"><svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 .5a12 12 0 0 0-3.8 23.4c.6.1.8-.3.8-.6v-2.2c-3.3.7-4-1.4-4-1.4-.6-1.4-1.4-1.8-1.4-1.8-1.1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1.1 1.8 2.8 1.3 3.5 1 .1-.8.4-1.3.8-1.6-2.7-.3-5.5-1.3-5.5-5.9 0-1.3.5-2.4 1.2-3.2-.1-.3-.5-1.5.1-3.2 0 0 1-.3 3.3 1.2a11.5 11.5 0 0 1 6 0C17.3 4.7 18.3 5 18.3 5c.7 1.7.2 2.9.1 3.2.8.8 1.2 1.9 1.2 3.2 0 4.6-2.8 5.6-5.5 5.9.4.4.8 1.1.8 2.2v3.3c0 .3.2.7.8.6A12 12 0 0 0 12 .5Z"/></svg></a>
  </div>
</footer>
<dialog class="aide" id="aideWindows" aria-labelledby="aideTitre">
<div class="aide-boite">
  <div class="aide-tete">
    <div><p class="aide-sur">${aide_sur}</p><h2 id="aideTitre">${aide_titre}</h2></div>
    <button class="fermer" type="button" data-fermer aria-label="${aide_fermer}"><span aria-hidden="true"></span></button>
  </div>
  <ol class="aide-points" aria-hidden="true"><li class="actif"></li><li></li><li></li><li></li></ol>

  <section class="etape-aide actif" data-etape="1">
    <h3><span class="num">1</span>${a1_titre}</h3>
    <p>${a1_texte}</p>
    <div class="ecran-win telechargements">
      <div class="dl-ligne"><span class="dl-icone"></span><div><b>xendme-windows-amd64.exe</b><small>${a1_rare}</small></div><span class="dl-points cible">&middot;&middot;&middot;</span></div>
      <div class="dl-menu"><span>${a1_supprimer}</span><span class="cible">${a1_conserver}</span><span>${a1_signaler}</span></div>
    </div>
    <p class="aide-astuce">${a1_astuce}</p>
  </section>

  <section class="etape-aide" data-etape="2">
    <h3><span class="num">2</span>${a2_titre}</h3>
    <p>${a2_texte}</p>
    <div class="ecran-win smartscreen">
      <p class="ss-titre">${ss_titre}</p>
      <p class="ss-texte">${ss_texte}</p>
      <p class="ss-lien cible">${ss_plus}</p>
      <div class="ss-boutons"><span class="ss-bouton">${ss_non}</span></div>
    </div>
  </section>

  <section class="etape-aide" data-etape="3">
    <h3><span class="num">3</span>${a3_titre}</h3>
    <p>${a3_texte}</p>
    <div class="ecran-win smartscreen">
      <p class="ss-titre">${ss_titre}</p>
      <p class="ss-texte">${ss_texte}</p>
      <p class="ss-infos">${ss_app} xendme-windows-amd64.exe<br>${ss_editeur}</p>
      <div class="ss-boutons"><span class="ss-bouton cible">${ss_oui}</span><span class="ss-bouton">${ss_non}</span></div>
    </div>
  </section>

  <section class="etape-aide" data-etape="4">
    <h3><span class="num">4</span>${a4_titre}</h3>
    <p>${a4_texte}</p>
    <div class="ecran-win parefeu">
      <p class="pf-titre">${pf_titre}</p>
      <p class="pf-texte">${pf_texte}</p>
      <p class="pf-case cible"><span class="coche"></span>${pf_prive}</p>
      <p class="pf-case"><span class="coche vide"></span>${pf_public}</p>
      <div class="pf-boutons"><span class="pf-bouton bleu cible">${pf_autoriser}</span><span class="pf-bouton">${pf_annuler}</span></div>
    </div>
    <p class="aide-astuce">${a4_astuce}</p>
  </section>

  <div class="aide-pied">
    <button class="secondaire" type="button" data-precedent>${aide_precedent}</button>
    <button class="bouton" type="button" data-suivant data-fin="${aide_fin}" data-suite="${aide_suivant}">${aide_suivant}</button>
  </div>
</div>
</dialog>
<script src="/langue.js"></script>
<script src="/compteur.js?v=${version_compteur}"></script>
<script src="/aide.js?v=${version_js}"></script>
</body>
</html>
""")


def faq(paires):
    """Deux colonnes, comme la maquette ; la première question de la seconde colonne est ouverte."""
    items = [f"<details{' open' if i == (len(paires) + 1) // 2 else ''}><summary>{q}{PLUS}</summary><p>{r}</p></details>"
             for i, (q, r) in enumerate(paires)]
    m = (len(items) + 1) // 2
    return "".join(items[:m]), "".join(items[m:])


def fr_typo(s):
    """Espaces insécables du français avant : ; ! ? et dans les guillemets."""
    for signe in (" :", " ;", " !", " ?", " »"):
        s = s.replace(signe, NBSP + signe[1:])
    return s.replace("« ", "«" + NBSP)


FAQ_FR = [
    ("C'est vraiment gratuit ?", "Oui. XendMe est open source (licence Apache 2.0) et ne coûte rien : pas d'abonnement, pas de version payante, pas de publicité."),
    ("Mes fichiers passent-ils par Internet ?", "Non. Ils vont directement du téléphone au PC, par ton Wi-Fi. Aucun serveur ne les voit passer, ni le nôtre ni un autre, et XendMe ne collecte aucune donnée. Le détail est dans « Tes données »."),
    ("Quels fichiers puis-je envoyer ?", "Tous : vidéos, photos, PDF, documents, archives, musique. Un programme reçu (.exe, .apk, script...) est signalé sur le PC, et Windows affiche son avertissement avant de l'ouvrir. N'ouvre un programme que si tu sais d'où il vient."),
    ("Faut-il une application sur le téléphone ?", "Non. Le QR code ouvre une page dans le navigateur du téléphone (Safari sur iPhone, Chrome sur Android). C'est tout."),
    ("L'iPhone garde-t-il la qualité de mes vidéos ?", "Oui, si tu passes par « Choisir un fichier ». Depuis la Photothèque, iOS compresse les vidéos avant de les donner à la page (environ 2,5 fois moins de données) ; par l'app Fichiers, la vidéo arrive telle que filmée, en HEVC. XendMe te guide et te prévient si une vidéo a été compressée par iOS."),
    ("Et si le Wi-Fi coupe pendant l'envoi ?", "L'envoi reprend tout seul là où il s'était arrêté, sans tout renvoyer. Garde juste l'écran du téléphone allumé."),
    ("Il faut être sur le même Wi-Fi ?", "Oui, le téléphone et le PC doivent être sur le même réseau. Utilise XendMe sur un Wi-Fi de confiance (maison, bureau) : sur un Wi-Fi public, un voisin de réseau pourrait voir les fichiers."),
    ("Pourquoi Windows affiche un avertissement ?", "Parce que XendMe n'est pas signé par un certificat payant. Clique sur « Informations complémentaires » puis « Exécuter quand même ». Le code est public sur GitHub : tu peux vérifier ce qu'il fait."),
    ("Comment savoir s'il y a une nouvelle version ?", "Depuis la version 1.3, XendMe vérifie au démarrage et affiche un bandeau quand une nouvelle version est disponible. Télécharge-la sur ce site et remplace l'ancien fichier : tes réglages sont gardés. Tu peux couper cette vérification en bas de la fenêtre. Avec une version plus ancienne, reviens simplement sur ce site."),
    ("Et sur Mac ?", "Pas encore. XendMe existe pour Windows et Linux ; une version Mac viendra si elle est demandée."),
]

FAQ_EN = [
    ("Is it really free?", "Yes. XendMe is open source (Apache 2.0 license) and costs nothing: no subscription, no paid tier, no ads."),
    ("Do my files go through the internet?", "No. They go straight from the phone to the PC over your Wi-Fi. No server sees them, ours or anyone else's, and XendMe collects no data. Details are in “Your data”."),
    ("Which files can I send?", "Any file: videos, photos, PDFs, documents, archives, music. A received program (.exe, .apk, script...) is flagged on the PC, and Windows shows its warning before opening it. Only open a program if you know where it came from."),
    ("Do I need an app on the phone?", "No. The QR code opens a page in the phone's browser (Safari on iPhone, Chrome on Android). That's it."),
    ("Does the iPhone keep my video quality?", "Yes, if you use “Choose File”. From the Photo Library, iOS compresses videos before handing them to the page (about 2.5 times less data); through the Files app, the video arrives exactly as filmed, in HEVC. XendMe guides you and warns you if iOS compressed a video."),
    ("What if the Wi-Fi drops during a transfer?", "The transfer picks up where it left off, without starting over. Just keep the phone screen on."),
    ("Do both devices need the same Wi-Fi?", "Yes, the phone and the PC must be on the same network. Use XendMe on a trusted Wi-Fi (home, office): on public Wi-Fi, someone on the same network could see the files."),
    ("Why does Windows show a warning?", "Because XendMe is not signed with a paid certificate. Click “More info”, then “Run anyway”. The code is public on GitHub, so you can check what it does."),
    ("How do I know a new version is out?", "Since version 1.3, XendMe checks at startup and shows a banner when a new version is available. Download it from this site and replace the old file: your settings are kept. You can turn this check off at the bottom of the window. With an older version, just come back to this site."),
    ("What about Mac?", "Not yet. XendMe is available for Windows and Linux; a Mac version will come if people ask for it."),
]

FR = dict(
    lang="fr", chemin="/", img_pc="app-pc.webp", img_tel="app-tel.webp", et="et",
    titre_page="XendMe : tes vidéos et tes fichiers du téléphone au PC, en qualité d'origine",
    description="Envoie tes vidéos, tes photos et tous tes fichiers de l'iPhone ou d'Android vers ton PC Windows ou Linux par le Wi-Fi, en qualité d'origine. Sans compte, sans app sur le téléphone, gratuit et open source.",
    nav_label="Menu principal", nav_comment="Comment ça marche", nav_telecharger="Télécharger", nav_questions="Questions", nav_donnees="Tes données",
    h1_a="Du téléphone au PC,", h1_b="sans rien abîmer",
    chapo="XendMe envoie tes vidéos, tes photos et tous tes fichiers de ton iPhone ou de ton Android vers ton PC, en qualité d'origine, par ton Wi-Fi. Pas de compte, rien à installer sur le téléphone.",
    cta_windows="Télécharger pour Windows",
    precision="Gratuit et open source. Windows 10 et 11, Ubuntu et Debian.", compteur_un="{n} téléchargement, compté par GitHub", compteur_plusieurs="{n} téléchargements, comptés par GitHub",
    alt_pc="La fenêtre de XendMe sur le PC : téléphone connecté, une vidéo et un PDF reçus, marqués identiques à l'original.",
    alt_tel="La page de XendMe sur l'iPhone : une vidéo et un PDF envoyés, reçus sur le PC et identiques à l'original.",
    h2_garanties="Ce que XendMe garde intact",
    garanties_intro="WhatsApp et Telegram compressent tes vidéos. AirDrop s'arrête aux appareils Apple. XendMe envoie le fichier tel qu'il est sorti de ton téléphone.",
    b1_titre="Qualité d'origine, prouvée", b1_texte="Aucune recompression. Le PC compare l'empreinte du fichier reçu à celle du téléphone et affiche « identique à l'original ».",
    b2_titre="Le Wi-Fi coupe ? Ça reprend", b2_texte="La vidéo part par morceaux vérifiés un par un. Si la connexion saute, l'envoi repart là où il s'était arrêté.",
    b3_titre="Tous tes fichiers, dans les deux sens", b3_texte="Vidéos, photos, PDF, archives, musique : glisse un fichier dans la fenêtre du PC, il apparaît sur le téléphone avec un bouton Télécharger.",
    b4_titre="Sans compte", b4_texte="Pas d'inscription, pas d'e-mail, pas d'application sur le téléphone. Un QR code et c'est parti.",
    b5_titre="Rien ne sort de chez toi", b5_texte="Les fichiers vont directement du téléphone au PC par ton Wi-Fi. Aucun serveur entre les deux, aucune télémétrie.",
    b6_titre="Gratuit et open source", b6_texte="Pas d'abonnement, pas de publicité. Le code est public sous licence Apache 2.0.",
    h2_comment="Trois gestes, c'est tout",
    e1_titre="Lance XendMe sur le PC.", e1_texte="Sa fenêtre s'ouvre avec un QR code.",
    e2_titre="Scanne-le avec ton téléphone,", e2_texte="sur le même Wi-Fi. La page d'envoi s'ouvre dans le navigateur.",
    e3_titre="Choisis tes fichiers.", e3_texte="Ils arrivent dans le dossier Vidéos du PC, avec leur nom et leur date.",
    h2_appareils="Fonctionne avec ce que tu as déjà",
    appel_sur="Gratuit, pour toujours",
    h2_fin="Envoie ta prochaine vidéo en qualité d'origine",
    h2_dl="Télécharger XendMe", dl_intro="Un seul fichier, rien d'autre à installer. Sur le téléphone, rien à installer non plus.",
    win_smartscreen="Windows affiche « Windows a protégé votre ordinateur » parce que XendMe n'est pas signé par un éditeur payant : clique sur « Informations complémentaires » puis « Exécuter quand même ». Au premier lancement, autorise XendMe sur les réseaux privés.",
    linux_install="Sous Linux :", fin_github="Voir le code sur GitHub",
    h2_donnees="Tes données restent chez toi",
    donnees_intro="Personne d'autre que toi ne voit tes fichiers, pas même nous. Voici exactement ce qui passe par où.",
    d1_titre="Tes fichiers ne passent par aucun serveur", d1_texte="Ils vont directement du téléphone au PC, sur ton Wi-Fi. Ni nous ni personne d'autre ne peut les voir : ils ne sortent jamais de ton réseau.",
    d2_titre="L'application ne demande qu'une chose à Internet", d2_texte="Depuis la version 1.3, au démarrage, XendMe demande à notre site s'il existe une nouvelle version : une seule requête, sans compte ni statistiques, que tu peux couper en bas de la fenêtre. Notre serveur voit alors ton adresse IP, comme pour une visite du site. Le reste du temps, rien ne sort : XendMe marche même sans connexion Internet.",
    d3_titre="Le site, lui, garde un journal des visites", d3_texte="Comme tout site web, notre serveur note l'adresse IP et la page vue de chaque visite du site. Aucun cookie, aucun outil de mesure d'audience. Le fichier se télécharge depuis GitHub, qui voit aussi ton adresse.",
    d4_titre="Tu peux tout vérifier", d4_texte="Le code de XendMe est public sur GitHub : n'importe qui peut lire ce qu'il fait. Le compteur de téléchargements vient de GitHub, il ne dit rien sur toi.",
    h2_faq="Questions fréquentes",
    aide_sur="Avant de télécharger", aide_titre="Ouvrir XendMe en 4 clics", aide_fermer="Fermer",
    aide_precedent="Précédent", aide_suivant="Suivant", aide_fin="J'ai compris, télécharger",
    a1_titre="Ouvre le fichier téléchargé", a1_texte="Une fois téléchargé, clique sur xendme-windows-amd64.exe en haut à droite du navigateur, ou dans ton dossier Téléchargements.",
    a1_rare="n'est pas couramment téléchargé", a1_supprimer="Supprimer", a1_conserver="Conserver", a1_signaler="Signaler comme sûr",
    a1_astuce="Si Edge affiche « n'est pas couramment téléchargé », clique sur les trois points puis sur « Conserver ». Le fichier est sûr : il est simplement récent et gratuit.",
    a2_titre="Clique sur « Informations complémentaires »", a2_texte="Windows affiche un écran bleu parce que XendMe n'est pas signé par un éditeur payant. Ne clique pas sur « Ne pas exécuter » : clique sur le petit lien.",
    ss_titre="Windows a protégé votre ordinateur", ss_texte="Microsoft Defender SmartScreen a empêché le démarrage d'une application non reconnue. L'exécution de cette application peut présenter un risque pour votre ordinateur.",
    ss_plus="Informations complémentaires", ss_non="Ne pas exécuter", ss_oui="Exécuter quand même", ss_app="Application :", ss_editeur="Éditeur : Éditeur inconnu",
    a3_titre="Clique sur « Exécuter quand même »", a3_texte="Un nouveau bouton apparaît en bas. Windows ne te le redemandera plus pour ce fichier.",
    a4_titre="Autorise XendMe sur ton réseau", a4_texte="Au premier lancement, Windows demande si XendMe peut utiliser le réseau. Laisse « Réseaux privés » coché et clique sur « Autoriser ».",
    pf_titre="Le Pare-feu Windows Defender a bloqué certaines fonctionnalités de cette application", pf_texte="Autoriser XendMe à communiquer sur ces réseaux :",
    pf_prive="Réseaux privés, tels qu'un réseau domestique ou professionnel", pf_public="Réseaux publics, tels que ceux des aéroports et des cafés",
    pf_autoriser="Autoriser", pf_annuler="Annuler",
    a4_astuce="C'est tout. La fenêtre de XendMe s'ouvre avec un QR code : scanne-le avec ton téléphone.",
    pied_texte="Tes vidéos et tes fichiers du téléphone au PC, et l'inverse, en qualité d'origine.", pied_sections="Liens", pied_atouts="Points forts",
    pied_licence="Licence Apache 2.0", pied_versions="Versions", pied_guide="Guide du premier envoi", pied_contact="Contact",
    pied_copyright="© 2026 Roger Gnanih.", pied_vie_privee="Ce site n'utilise ni cookie ni mesure d'audience. Mise en page d'après le modèle gratuit d'inkyy.com.",
)

EN = dict(
    lang="en", chemin="/en/", img_pc="app-pc-en.webp", img_tel="app-tel-en.webp", et="and",
    titre_page="XendMe: your videos and files from phone to PC, in original quality",
    description="Send videos, photos and any file from your iPhone or Android to your Windows or Linux PC over Wi-Fi, in original quality. No account, no phone app, free and open source.",
    nav_label="Main menu", nav_comment="How it works", nav_telecharger="Download", nav_questions="Questions", nav_donnees="Your data",
    h1_a="From phone to PC,", h1_b="nothing lost",
    chapo="XendMe sends videos, photos and any file from your iPhone or Android to your PC in original quality, over your Wi-Fi. No account, nothing to install on the phone.",
    cta_windows="Download for Windows",
    precision="Free and open source. Windows 10 and 11, Ubuntu and Debian.", compteur_un="{n} download, counted by GitHub", compteur_plusieurs="{n} downloads, counted by GitHub",
    alt_pc="The XendMe window on the PC: phone connected, a video and a PDF received, marked identical to the original.",
    alt_tel="The XendMe page on the iPhone: a video and a PDF sent, received on the PC and identical to the original.",
    h2_garanties="What XendMe keeps intact",
    garanties_intro="WhatsApp and Telegram compress your videos. AirDrop stops at Apple devices. XendMe sends the file exactly as it left your phone.",
    b1_titre="Original quality, proven", b1_texte="No recompression. The PC compares the received file's fingerprint with the phone's and shows “identical to the original”.",
    b2_titre="Wi-Fi drops? It resumes", b2_texte="The video goes in pieces, each one checked. If the connection drops, the transfer picks up where it left off.",
    b3_titre="Any file, both ways", b3_texte="Videos, photos, PDFs, archives, music: drop a file into the PC window and it shows up on the phone with a Download button.",
    b4_titre="No account", b4_texte="No sign-up, no email, no app on the phone. Scan a QR code and go.",
    b5_titre="Nothing leaves your home", b5_texte="Files go straight from the phone to the PC over your Wi-Fi. No server in between, no telemetry.",
    b6_titre="Free and open source", b6_texte="No subscription, no ads. The code is public under the Apache 2.0 license.",
    h2_comment="Three steps, that's it",
    e1_titre="Start XendMe on the PC.", e1_texte="Its window opens with a QR code.",
    e2_titre="Scan it with your phone,", e2_texte="on the same Wi-Fi. The upload page opens in the browser.",
    e3_titre="Pick your files.", e3_texte="They land in the PC's Videos folder, with their name and date.",
    h2_appareils="Works with what you already have",
    appel_sur="Free, forever",
    h2_fin="Send your next video in original quality",
    h2_dl="Download XendMe", dl_intro="One file, nothing else to install. Nothing to install on the phone either.",
    win_smartscreen="Windows shows “Windows protected your PC” because XendMe is not signed by a paid publisher: click “More info”, then “Run anyway”. On first launch, allow XendMe on private networks.",
    linux_install="On Linux:", fin_github="View the code on GitHub",
    h2_donnees="Your data stays with you",
    donnees_intro="Nobody but you sees your files, not even us. Here is exactly what goes where.",
    d1_titre="Your files never touch a server", d1_texte="They go straight from the phone to the PC over your Wi-Fi. Neither we nor anyone else can see them: they never leave your network.",
    d2_titre="The app asks the internet one thing only", d2_texte="Since version 1.3, at startup, XendMe asks our website whether a new version exists: a single request, no account, no analytics, and you can turn it off at the bottom of the window. Our server then sees your IP address, as for a visit to the site. Otherwise nothing leaves: XendMe even works without an internet connection.",
    d3_titre="The website does keep a visit log", d3_texte="Like any website, our server records the IP address and page of each visit to this site. No cookies, no analytics tools. The app downloads from GitHub, which also sees your address.",
    d4_titre="You can check everything", d4_texte="XendMe's code is public on GitHub: anyone can read what it does. The download counter comes from GitHub and says nothing about you.",
    h2_faq="Frequently asked questions",
    aide_sur="Before you download", aide_titre="Open XendMe in 4 clicks", aide_fermer="Close",
    aide_precedent="Back", aide_suivant="Next", aide_fin="Got it, download",
    a1_titre="Open the downloaded file", a1_texte="Once downloaded, click xendme-windows-amd64.exe at the top right of your browser, or in your Downloads folder.",
    a1_rare="isn't commonly downloaded", a1_supprimer="Delete", a1_conserver="Keep", a1_signaler="Report this file as safe",
    a1_astuce="If Edge says “isn't commonly downloaded”, click the three dots, then “Keep”. The file is safe: it is just new and free.",
    a2_titre="Click “More info”", a2_texte="Windows shows a blue screen because XendMe is not signed by a paid publisher. Don't click “Don't run”: click the small link.",
    ss_titre="Windows protected your PC", ss_texte="Microsoft Defender SmartScreen prevented an unrecognized app from starting. Running this app might put your PC at risk.",
    ss_plus="More info", ss_non="Don't run", ss_oui="Run anyway", ss_app="App:", ss_editeur="Publisher: Unknown publisher",
    a3_titre="Click “Run anyway”", a3_texte="A new button appears at the bottom. Windows won't ask again for this file.",
    a4_titre="Allow XendMe on your network", a4_texte="On first launch, Windows asks whether XendMe may use the network. Keep “Private networks” checked and click “Allow”.",
    pf_titre="Windows Defender Firewall has blocked some features of this app", pf_texte="Allow XendMe to communicate on these networks:",
    pf_prive="Private networks, such as my home or work network", pf_public="Public networks, such as those in airports and coffee shops",
    pf_autoriser="Allow", pf_annuler="Cancel",
    a4_astuce="That's it. The XendMe window opens with a QR code: scan it with your phone.",
    pied_texte="Your videos and files from phone to PC, and back, in original quality.", pied_sections="Links", pied_atouts="Highlights",
    pied_licence="Apache 2.0 license", pied_versions="Releases", pied_guide="First transfer guide (French)", pied_contact="Contact",
    pied_copyright="© 2026 Roger Gnanih.", pied_vie_privee="This site uses no cookies and no analytics. Layout based on the free template by inkyy.com.",
)

# Empreinte de la feuille de style dans son adresse : un navigateur qui garde l'ancienne en cache
# télécharge la nouvelle dès qu'elle change.
VERSION_CSS = hashlib.sha256((ICI / "style.css").read_bytes()).hexdigest()[:10]
VERSION_JS = hashlib.sha256((ICI / "aide.js").read_bytes()).hexdigest()[:10]
VERSION_COMPTEUR = hashlib.sha256((ICI / "compteur.js").read_bytes()).hexdigest()[:10]

COMMUN = {f"i_{n}": icone(n) for n in ("qualite", "reprise", "sens", "compte", "maison", "code")}
COMMUN.update({f"i_{n}": icone(n, 30) for n in ("telephone", "portable", "tablette")})

for textes, paires, sortie in ((FR, FAQ_FR, ICI / "index.html"), (EN, FAQ_EN, ICI / "en" / "index.html")):
    brut = dict(textes)
    if textes["lang"] == "fr":
        brut = {k: (fr_typo(v) if k not in ("chemin", "lang", "img_pc", "img_tel") else v) for k, v in brut.items()}
        paires = [(fr_typo(q), fr_typo(r)) for q, r in paires]
    brut["faq_a"], brut["faq_b"] = faq(paires)
    valeurs = dict(brut, depot=DEPOT, dl=DL, version_css=VERSION_CSS, version_js=VERSION_JS, version_compteur=VERSION_COMPTEUR, logo1=logo(1), logo2=logo(2), logo3=logo(3), **COMMUN)
    # « Wi-Fi » ne doit jamais être coupé en fin de ligne : trait d'union insécable.
    valeurs = {k: (v.replace("Wi-Fi", "Wi‑Fi") if isinstance(v, str) else v) for k, v in valeurs.items()}
    sortie.parent.mkdir(exist_ok=True)
    sortie.write_text(MODELE.substitute(valeurs), encoding="utf-8", newline="\n")
    print("écrit", sortie)
