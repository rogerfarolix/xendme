"""Construit site/index.html (français) et site/en/index.html (anglais) depuis un seul modèle.
Usage : python site/construire.py"""
from pathlib import Path
from string import Template

ICI = Path(__file__).parent
DEPOT = "https://github.com/rogerfarolix/xendme"
DL = DEPOT + "/releases/latest/download/"
NBSP = " "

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
<meta name="theme-color" content="#f5f1ea">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="preload" href="/fonts/inter-latin.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="/style.css">
<script type="application/ld+json">{"@context":"https://schema.org","@type":"SoftwareApplication","name":"XendMe","operatingSystem":"Windows, Linux","applicationCategory":"UtilitiesApplication","offers":{"@type":"Offer","price":"0","priceCurrency":"EUR"},"license":"https://www.apache.org/licenses/LICENSE-2.0","url":"https://xendme.nealix.org/"}</script>
</head>
<body>
<header class="menu">
  <nav aria-label="${nav_label}">
    <a class="logo" href="${chemin}"><img src="/favicon.svg" alt="" width="26" height="26">XendMe</a>
    <a class="lien-menu" href="#comment">${nav_comment}</a>
    <a class="lien-menu" href="#telecharger">${nav_telecharger}</a>
    <a class="lien-menu" href="#questions">${nav_questions}</a>
    <a class="bouton plein petit" href="${depot}">GitHub</a>
  </nav>
</header>

<main>
  <section class="accueil cadre">
    <h1>${h1_a}<span>${h1_b}</span></h1>
    <p class="chapo">${chapo}</p>
    <div class="actions">
      <a class="bouton plein grand" href="${dl}xendme-windows-amd64.exe">${cta_windows}</a>
      <a class="bouton leger grand" href="#telecharger">${cta_linux}</a>
    </div>
    <p class="precision">${precision}</p>
    <div class="scene">
      <div class="fenetre"><div class="barre-fenetre"><i></i><i></i><i></i></div>
        <img src="/img/${img_pc}" width="1280" height="860" alt="${alt_pc}"></div>
      <div class="telephone"><img src="/img/telephone.webp" width="786" height="1318" alt="${alt_tel}"></div>
    </div>
  </section>

  <section class="cadre">
    <div class="constat"><p class="grand">${constat}</p></div>
  </section>

  <section class="cadre" id="garanties">
    <div class="entete-section"><h2>${h2_garanties}</h2></div>
    <div class="blocs">
      <article class="bloc">
        <h3>${b1_titre}</h3><p>${b1_texte}</p>
        <div class="visuel terminal" role="img" aria-label="${b1_alt}"><span class="gris">${b1_cmd}</span>
8cacc7a8794dd8ad…6e716717b6  IMG_5000.MOV
8cacc7a8794dd8ad…6e716717b6  ${b1_recu}
<span class="ok">${b1_ok}</span></div>
      </article>
      <article class="bloc">
        <h3>${b2_titre}</h3><p>${b2_texte}</p>
        <div class="visuel capture-coupure"><img src="/img/coupure.webp" width="746" height="286" alt="${b2_alt}"></div>
      </article>
      <article class="bloc">
        <h3>${b3_titre}</h3><p>${b3_texte}</p>
        <div class="visuel sens" aria-hidden="true"><span class="appareil">${b3_tel}</span>
          <svg viewBox="0 0 54 32" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M4 10h42l-7-7M50 22H8l7 7"/></svg>
          <span class="appareil">PC</span></div>
      </article>
      <article class="bloc">
        <h3>${b4_titre}</h3><p>${b4_texte}</p>
        <ul class="liste-coches">${b4_liste}</ul>
      </article>
    </div>
  </section>

  <section class="cadre" id="comment">
    <div class="entete-section"><h2>${h2_comment}</h2><p>${comment_intro}</p></div>
    <div class="etapes">
      <div class="etape"><h3>${e1_titre}</h3><p>${e1_texte}</p></div>
      <div class="etape"><h3>${e2_titre}</h3><p>${e2_texte}</p></div>
      <div class="etape"><h3>${e3_titre}</h3><p>${e3_texte}</p></div>
    </div>
  </section>

  <section class="cadre" id="prix">
    <div class="entete-section"><h2>${h2_prix}</h2></div>
    <div class="prix">
      <div class="montant">0${devise}<small>${prix_sous}</small></div>
      <ul class="liste-coches">${prix_liste}</ul>
    </div>
  </section>

  <section class="cadre" id="telecharger">
    <div class="entete-section"><h2>${h2_dl}</h2><p>${dl_intro}</p></div>
    <div class="telecharger">
      <div class="systeme">
        <h3>Windows 10 ${et} 11</h3>
        <p class="note">${win_texte}</p>
        <div class="boutons"><a class="bouton plein" href="${dl}xendme-windows-amd64.exe">${win_bouton}</a></div>
        <p class="note">${win_smartscreen}</p>
      </div>
      <div class="systeme">
        <h3>Ubuntu, Debian</h3>
        <p class="note">${linux_texte}</p>
        <div class="boutons">
          <a class="bouton plein" href="${dl}xendme-linux-amd64.deb">${linux_bouton} (x86-64)</a>
          <a class="bouton leger" href="${dl}xendme-linux-arm64.deb">ARM64</a>
        </div>
        <p class="note">${linux_install} <code>sudo apt install ./xendme-linux-amd64.deb</code></p>
      </div>
    </div>
  </section>

  <section class="cadre" id="questions">
    <div class="entete-section"><h2>${h2_faq}</h2></div>
    <div class="questions">${faq}</div>
  </section>

  <section class="cadre fin">
    <h2>${h2_fin}</h2>
    <div class="actions"><a class="bouton plein grand" href="${dl}xendme-windows-amd64.exe">${cta_windows}</a>
      <a class="bouton leger grand" href="${depot}">${fin_github}</a></div>
    <p>${fin_texte}</p>
  </section>
</main>

<footer>
  <div class="cadre">
    <div class="colonnes">
      <div><a class="logo" href="${chemin}"><img src="/favicon.svg" alt="" width="26" height="26">XendMe</a>
        <p class="doux pied-texte">${pied_texte}</p></div>
      <div><h4>${pied_produit}</h4><ul><li><a href="#comment">${nav_comment}</a></li><li><a href="#telecharger">${nav_telecharger}</a></li><li><a href="#questions">${nav_questions}</a></li></ul></div>
      <div><h4>${pied_projet}</h4><ul><li><a href="${depot}">GitHub</a></li><li><a href="${depot}/blob/main/LICENSE">${pied_licence}</a></li><li><a href="${depot}/releases">${pied_versions}</a></li><li><a href="${depot}/blob/main/docs/PREMIER_ENVOI.md">${pied_guide}</a></li></ul></div>
      <div><h4>${pied_langue}</h4><ul><li><a href="/" data-langue="fr" hreflang="fr">Français</a></li><li><a href="/en/" data-langue="en" hreflang="en">English</a></li><li><a href="https://roger.nealix.org">${pied_contact}</a></li></ul></div>
    </div>
    <div class="bas"><span>${pied_copyright}</span><span>${pied_vie_privee}</span></div>
  </div>
</footer>
<script src="/langue.js"></script>
</body>
</html>
""")


def puces(items):
    return "".join(f"<li>{i}</li>" for i in items)


def faq(paires):
    return "".join(f"<details><summary>{q}</summary><p>{r}</p></details>" for q, r in paires)


def fr_typo(s):
    """Espaces insécables du français avant : ; ! ? et dans les guillemets."""
    for signe in (" :", " ;", " !", " ?", " »"):
        s = s.replace(signe, NBSP + signe[1:])
    return s.replace("« ", "«" + NBSP)


FR = dict(
    lang="fr", chemin="/", img_pc="pc.webp", devise=" €", et="et",
    titre_page="XendMe : tes vidéos du téléphone au PC, en qualité d'origine",
    description="Envoie tes vidéos et tes photos de l'iPhone ou d'Android vers ton PC Windows ou Linux par le Wi-Fi, en qualité d'origine. Sans compte, sans app sur le téléphone, gratuit et open source.",
    nav_label="Menu principal", nav_comment="Comment ça marche", nav_telecharger="Télécharger", nav_questions="Questions",
    h1_a="Du téléphone au PC.", h1_b="Sans rien abîmer.",
    chapo="XendMe envoie tes vidéos de ton iPhone ou de ton Android vers ton PC, en qualité d'origine, par ton Wi-Fi. Pas de compte, pas d'application à installer sur le téléphone.",
    cta_windows="Télécharger pour Windows", cta_linux="Linux et autres options",
    precision="Gratuit et open source. Windows 10 et 11, Ubuntu et Debian. iPhone et Android.",
    alt_pc="La fenêtre de XendMe sur le PC : un QR code à scanner, les vidéos reçues et le dossier où elles arrivent.",
    alt_tel="La page de XendMe sur le téléphone : un gros bouton Choisir des vidéos et la liste des envois.",
    constat="WhatsApp et Telegram compressent tes vidéos. AirDrop s'arrête aux appareils Apple. <span>XendMe envoie le fichier tel qu'il est sorti de ton téléphone, du premier au dernier octet.</span>",
    h2_garanties="Ce que XendMe garde intact",
    b1_titre="La qualité d'origine, prouvée", b1_texte="Aucune recompression : la vidéo 4K que tu as filmée arrive en 4K, avec son nom et sa date. On l'a vérifié sur des fichiers de 2 Go, empreinte à l'appui.",
    b1_alt="Deux empreintes SHA-256 identiques, celle du fichier d'origine et celle du fichier reçu.", b1_cmd="$ sha256sum IMG_5000.MOV reçu/IMG_5000.MOV", b1_recu="reçu/IMG_5000.MOV", b1_ok="identiques : fichier intact",
    b2_titre="Le Wi-Fi coupe ? Ça reprend", b2_texte="La vidéo part par morceaux, et chaque morceau est vérifié à l'arrivée. Si la connexion saute, l'envoi repart tout seul là où il s'était arrêté.",
    b2_alt="Le téléphone affiche Connexion perdue, reprise automatique, avec la barre de progression arrêtée à un tiers.",
    b3_titre="Dans les deux sens", b3_texte="Tu as fini ton montage ? Glisse la vidéo dans la fenêtre du PC : elle apparaît sur le téléphone avec un bouton Télécharger.", b3_tel="Téléphone",
    b4_titre="Rien ne sort de chez toi", b4_texte="Les fichiers vont directement du téléphone au PC, sur ton réseau.",
    b4_liste=puces(["Aucun compte, aucun e-mail", "Aucun serveur entre les deux, aucune télémétrie", "Un lien secret qui expire quand tu fermes XendMe", "Seulement des vidéos et des photos, jamais exécutées"]),
    h2_comment="Comment ça marche", comment_intro="Deux minutes la première fois, dix secondes ensuite.",
    e1_titre="Lance XendMe sur le PC", e1_texte="Double-clique sur le fichier téléchargé. Une page s'ouvre avec un QR code.",
    e2_titre="Scanne avec ton téléphone", e2_texte="L'appareil photo suffit, sur le même Wi-Fi que le PC. La page d'envoi s'ouvre dans le navigateur.",
    e3_titre="Choisis tes vidéos", e3_texte="Elles arrivent dans le dossier Vidéos du PC, avec une barre de progression pour chacune.",
    h2_prix="Combien ça coûte", prix_sous="pour toujours",
    prix_liste=puces(["Logiciel complet, sans version payante", "Pas d'abonnement, pas de publicité", "Code ouvert sous licence Apache 2.0"]),
    h2_dl="Télécharger XendMe", dl_intro="Un seul fichier, rien d'autre à installer. Sur le téléphone, rien à installer non plus.",
    win_texte="Double-clique sur xendme-windows-amd64.exe : la fenêtre de XendMe s'ouvre dans ton navigateur.", win_bouton="Télécharger (.exe)",
    win_smartscreen="Windows affiche « Windows a protégé votre ordinateur » parce que XendMe n'est pas signé par un éditeur payant : clique sur « Informations complémentaires » puis « Exécuter quand même ». Au premier lancement, autorise XendMe sur les réseaux privés.",
    linux_texte="Paquet .deb avec une entrée dans le menu des applications.", linux_bouton="Télécharger (.deb)", linux_install="Puis :",
    h2_faq="Questions et réponses",
    faq=faq([
        ("C'est vraiment gratuit ?", "Oui. XendMe est open source (licence Apache 2.0) et ne coûte rien : pas d'abonnement, pas de version payante, pas de publicité."),
        ("Mes vidéos passent-elles par Internet ?", "Non. Elles vont directement du téléphone au PC, par ton Wi-Fi. Aucun serveur ne les voit passer, et XendMe ne collecte aucune donnée."),
        ("Faut-il installer une application sur le téléphone ?", "Non. Le QR code ouvre une page dans le navigateur du téléphone (Safari sur iPhone, Chrome sur Android). C'est tout."),
        ("L'iPhone garde-t-il la qualité de mes vidéos ?", "Oui, si tu passes par « Choisir un fichier ». Depuis la Photothèque, iOS compresse les vidéos avant de les donner à la page (environ 2,5 fois moins de données) ; par l'app Fichiers, la vidéo arrive telle que filmée, en HEVC. XendMe te guide et te prévient si une vidéo a été compressée par iOS."),
        ("Et si le Wi-Fi coupe pendant l'envoi ?", "L'envoi reprend tout seul là où il s'était arrêté, sans tout renvoyer. Garde juste l'écran du téléphone allumé."),
        ("Il faut être sur le même Wi-Fi ?", "Oui, le téléphone et le PC doivent être sur le même réseau. Utilise XendMe sur un Wi-Fi de confiance (maison, bureau) : sur un Wi-Fi public, un voisin de réseau pourrait voir les fichiers."),
        ("Pourquoi Windows affiche un avertissement ?", "Parce que XendMe n'est pas signé par un certificat payant. Clique sur « Informations complémentaires » puis « Exécuter quand même ». Le code est public sur GitHub : tu peux vérifier ce qu'il fait."),
        ("Et sur Mac ?", "Pas encore. XendMe existe pour Windows et Linux ; une version Mac viendra si elle est demandée."),
    ]),
    h2_fin="Envoie ta prochaine vidéo en qualité d'origine", fin_github="Voir le code sur GitHub",
    fin_texte="Gratuit et open source. Une étoile sur GitHub aide d'autres créateurs à le trouver.",
    pied_texte="Tes vidéos du téléphone au PC, et l'inverse, en qualité d'origine.", pied_produit="Produit", pied_projet="Projet",
    pied_licence="Licence Apache 2.0", pied_versions="Versions", pied_guide="Guide du premier envoi", pied_langue="Langue", pied_contact="Contact",
    pied_copyright="© 2026 Roger Gnanih. XendMe est open source.", pied_vie_privee="Ce site n'utilise ni cookie ni mesure d'audience.",
)

EN = dict(
    lang="en", chemin="/en/", img_pc="pc-en.webp", devise="", et="and",
    titre_page="XendMe: your videos from phone to PC, in original quality",
    description="Send videos and photos from your iPhone or Android to your Windows or Linux PC over Wi-Fi, in original quality. No account, no phone app, free and open source.",
    nav_label="Main menu", nav_comment="How it works", nav_telecharger="Download", nav_questions="Questions",
    h1_a="From phone to PC.", h1_b="Nothing lost.",
    chapo="XendMe sends videos from your iPhone or Android to your PC in original quality, over your Wi-Fi. No account, no app to install on the phone.",
    cta_windows="Download for Windows", cta_linux="Linux and other options",
    precision="Free and open source. Windows 10 and 11, Ubuntu and Debian. iPhone and Android.",
    alt_pc="The XendMe window on the PC: a QR code to scan, received videos and the folder they go to.",
    alt_tel="The XendMe page on the phone: a large Choose videos button and the list of transfers.",
    constat="WhatsApp and Telegram compress your videos. AirDrop stops at Apple devices. <span>XendMe sends the file exactly as it left your phone, down to the last byte.</span>",
    h2_garanties="What XendMe keeps intact",
    b1_titre="Original quality, proven", b1_texte="No recompression: the 4K video you shot arrives in 4K, with its name and date. Checked on 2 GB files, fingerprints included.",
    b1_alt="Two identical SHA-256 fingerprints, one for the original file and one for the received file.", b1_cmd="$ sha256sum IMG_5000.MOV received/IMG_5000.MOV", b1_recu="received/IMG_5000.MOV", b1_ok="identical: file intact",
    b2_titre="Wi-Fi drops? It resumes", b2_texte="The video is sent in pieces, and each piece is checked on arrival. If the connection drops, the transfer picks up where it left off.",
    b2_alt="The phone shows Connection lost, resuming automatically, with the progress bar stopped at one third.",
    b3_titre="Both ways", b3_texte="Finished editing? Drop the video into the PC window: it shows up on the phone with a Download button.", b3_tel="Phone",
    b4_titre="Nothing leaves your home", b4_texte="Files go straight from the phone to the PC, on your network.",
    b4_liste=puces(["No account, no email", "No server in between, no telemetry", "A secret link that expires when you close XendMe", "Videos and photos only, never executed"]),
    h2_comment="How it works", comment_intro="Two minutes the first time, ten seconds after that.",
    e1_titre="Start XendMe on the PC", e1_texte="Double-click the downloaded file. A page opens with a QR code.",
    e2_titre="Scan with your phone", e2_texte="The camera is enough, on the same Wi-Fi as the PC. The upload page opens in the browser.",
    e3_titre="Pick your videos", e3_texte="They arrive in the PC's Videos folder, with a progress bar for each one.",
    h2_prix="What it costs", prix_sous="$0, forever",
    prix_liste=puces(["Full software, no paid tier", "No subscription, no ads", "Open source under the Apache 2.0 license"]),
    h2_dl="Download XendMe", dl_intro="One file, nothing else to install. Nothing to install on the phone either.",
    win_texte="Double-click xendme-windows-amd64.exe: the XendMe window opens in your browser.", win_bouton="Download (.exe)",
    win_smartscreen="Windows shows “Windows protected your PC” because XendMe is not signed by a paid publisher: click “More info”, then “Run anyway”. On first launch, allow XendMe on private networks.",
    linux_texte=".deb package with an entry in the applications menu.", linux_bouton="Download (.deb)", linux_install="Then:",
    h2_faq="Questions and answers",
    faq=faq([
        ("Is it really free?", "Yes. XendMe is open source (Apache 2.0 license) and costs nothing: no subscription, no paid tier, no ads."),
        ("Do my videos go through the internet?", "No. They go straight from the phone to the PC over your Wi-Fi. No server sees them, and XendMe collects no data."),
        ("Do I need to install an app on the phone?", "No. The QR code opens a page in the phone's browser (Safari on iPhone, Chrome on Android). That's it."),
        ("Does the iPhone keep my video quality?", "Yes, if you use “Choose File”. From the Photo Library, iOS compresses videos before handing them to the page (about 2.5 times less data); through the Files app, the video arrives exactly as filmed, in HEVC. XendMe guides you and warns you if iOS compressed a video."),
        ("What if the Wi-Fi drops during a transfer?", "The transfer picks up where it left off, without starting over. Just keep the phone screen on."),
        ("Do both devices need the same Wi-Fi?", "Yes, the phone and the PC must be on the same network. Use XendMe on a trusted Wi-Fi (home, office): on public Wi-Fi, someone on the same network could see the files."),
        ("Why does Windows show a warning?", "Because XendMe is not signed with a paid certificate. Click “More info”, then “Run anyway”. The code is public on GitHub, so you can check what it does."),
        ("What about Mac?", "Not yet. XendMe is available for Windows and Linux; a Mac version will come if people ask for it."),
    ]),
    h2_fin="Send your next video in original quality", fin_github="View the code on GitHub",
    fin_texte="Free and open source. A star on GitHub helps other creators find it.",
    pied_texte="Your videos from phone to PC, and back, in original quality.", pied_produit="Product", pied_projet="Project",
    pied_licence="Apache 2.0 license", pied_versions="Releases", pied_guide="First transfer guide (French)", pied_langue="Language", pied_contact="Contact",
    pied_copyright="© 2026 Roger Gnanih. XendMe is open source.", pied_vie_privee="This site uses no cookies and no analytics.",
)

for textes, sortie in ((FR, ICI / "index.html"), (EN, ICI / "en" / "index.html")):
    valeurs = dict(textes, depot=DEPOT, dl=DL)
    if textes["lang"] == "fr":
        valeurs = {k: (fr_typo(v) if isinstance(v, str) and k not in ("depot", "dl", "chemin", "lang", "img_pc") else v) for k, v in valeurs.items()}
    # « Wi-Fi » ne doit jamais être coupé en fin de ligne : trait d'union insécable.
    valeurs = {k: (v.replace("Wi-Fi", "Wi\u2011Fi") if isinstance(v, str) else v) for k, v in valeurs.items()}
    sortie.parent.mkdir(exist_ok=True)
    sortie.write_text(MODELE.substitute(valeurs), encoding="utf-8", newline="\n")
    print("écrit", sortie)
