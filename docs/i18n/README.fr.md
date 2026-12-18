# SitePilot · Gérer plusieurs domaines sous Ubuntu

[简体中文](../../README.md) · [English](README.en.md) · [Español](README.es.md) · **Français** · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

**Hébergez plusieurs sites sur un serveur Ubuntu avec une seule IPv4 publique.** Saisissez un domaine dans votre navigateur, puis envoyez un fichier HTML ou ZIP ou choisissez une application locale. SitePilot génère, valide et charge la configuration de Caddy. Le panneau écoute uniquement sur la boucle locale. Accédez-y à distance par tunnel SSH ou utilisez le menu numéroté du terminal.

**1.4.1 · Version d’essai** · [Essayer le panneau hors ligne](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [Télécharger le calculateur](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [Paquets et manuel hors ligne](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [Historique des modifications](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

Sur GitHub, cliquez sur **Download raw file** puis ouvrez le fichier HTML dans le navigateur. La démo mesure vos fichiers et simule les ressources, les sites et les contrôles. Elle ne se connecte à aucun serveur et n’envoie aucun fichier. Rechargez pour réinitialiser. Les vraies sauvegardes nécessitent une connexion au panneau Ubuntu. Aucun lanceur Windows requis. Le manuel téléchargé et les captures sont en chinois. Le panneau et le terminal proposent dix langues.

**Au quotidien.** Consultez le poids du site, des pages et la capacité après publication. **Mettre à jour** permet de remplacer la page d’accueil ou une seule autre page en conservant le reste. Dans **Maintenance**, suivez processeur, mémoire, disque, débits, consultations, trafic et journaux. Vous pouvez contrôler les sites, sauvegarder deux versions, revenir en arrière, activer ou désactiver un site et recharger les routes après validation.

## Quelle configuration de serveur choisir ?

**Comptez les sites indépendants, puis estimez le poids des pages et le trafic.** Si `example.com` et `www.example.com` utilisent les mêmes fichiers, comptez le stockage une fois et additionnez les consultations des deux noms. `/about` et `/posts/1` sont des chemins au sein du site.

Ces **valeurs de départ** concernent des sites statiques peu fréquentés. Chaque ligne prend le haut de la fourchette, 100 pages vues par jour et par site, sur 30 jours. La pointe cumule toutes les pages chargées par seconde. Les prévisions de disque et de débit incluent 30% de marge.

| Sites | CPU / RAM | Une version décompressée par site | Transfert par page | Pointe globale | Disque prévu | Sortie sur 30 jours | Débit montant conseillé |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 page/s | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 pages/s | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 pages/s | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 pages/s | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **Petite installation.** Une image cloud Ubuntu minimale et quelques sites légers peuvent tenir dans 1 GiB. Pour une nouvelle installation et de la marge pour les mises à jour et tâches de fond, préférez 2 GiB ou plus et vérifiez les [prérequis Ubuntu](https://ubuntu.com/server/docs/reference/installation/system-requirements/). Les budgets CPU et RAM ne garantissent ni débit ni temps de réponse.
- **Proxy inverse.** Au budget de la façade web, ajoutez les pointes CPU et mémoire des applications, caches et bases de données, ainsi que leur stockage persistant. Comptez une fois une application commune à dix domaines et séparément dix applications distinctes. Avec 2 GiB pour les applications et 2 GiB pour la façade, partez sur 4 GiB.
- **Limites.** Jusqu’à 200 sites, y compris désactivés, 1 à 20 domaines par site, 32 MiB par envoi et 100 MiB décompressés pour un ZIP de 3000 entrées au plus. Les images et vidéos se compressent peu. Pour un gros site, envisagez un proxy inverse ou du stockage objet externe.
- **Essais.** Deux machines virtuelles Ubuntu distinctes ont servi à vérifier le contenu de 200 sites statiques et de 200 routes vers une application. La création du site 201 a été refusée sur les deux. Un site a aussi reçu 20 noms. Voir les [mesures et données brutes](../benchmarks.md). Le cas de 4000 domaines avec certificats publics simultanés reste à tester.

## Taille des fichiers et capacité restante avant publication

1. **Ouvrez le panneau.** Le résumé indique le nombre de sites statiques supplémentaires, l’échantillon, la ressource limitante, le disque libre, la mémoire disponible et les cœurs CPU. Il utilise la taille moyenne des versions statiques actuelles ou un exemple à 10 MiB en leur absence.
2. **Choisissez un HTML ou un ZIP.** L’aperçu bleu interroge le panneau authentifié et estime combien de sites de même taille pourraient encore tenir après publication. Le fichier reste local. Une mise à jour réutilise la place du site. Dépliez **Taille des pages** pour les tailles HTML en octets. L’aperçu lit le répertoire du ZIP. Le serveur contrôle et mesure les fichiers lors de la publication.
3. **Après publication**, cliquez sur la taille bleue du site pour comparer les deux versions, les pages HTML et leur poids avec ressources locales reconnues. Consultez **Détail de la capacité** pour comparer les limites. L’estimation se renouvelle chaque minute si la page est visible, au retour sur l’onglet et après une opération. Utilisez **Actualiser** pour la mettre à jour à la demande.

![Aperçu local de deux pages et estimation du nombre de sites supplémentaires](../size-upload.png)

**Ressource partagée.** Sur un site de 2 MiB, deux pages HTML de 2 KiB et 1 KiB utilisent la même image de 1 MiB. Prévoyez cette image pour le chargement de chaque page. Le disque n’en contient qu’une copie. La somme du poids des pages surestimerait l’espace occupé.

![Taille du HTML et total avec ressources locales reconnues](../size-pages.png)

L’analyse identifie les références locales courantes aux images, scripts, feuilles de style et polices, sans doublons par page. Elle n’exécute aucun script et n’interroge aucune URL externe. Elle traite au maximum 2 MiB par HTML ou CSS et 8 MiB par consultation détaillée. Le nombre de références et le parcours sont bornés. Une alerte signale les sous-estimations possibles. La taille du HTML reste exacte. Ressources externes, requêtes dynamiques, cache, compression et vidéo modifient le trafic réel.

### Calcul du nombre de sites supplémentaires

Le panneau retient la plus petite estimation. Sur notre VM Ubuntu, quatre sites de 1, 10, 50 et 99 MiB pesaient en moyenne 40 MiB. Avec environ 5.86 GiB libres, il restait de quoi héberger **60 sites statiques semblables**. Après sélection d’un site de 99 MiB, l’aperçu indiquait **23 sites supplémentaires de cette taille après publication**. Voir [mesures et captures](../benchmarks.md).

| Contrainte | Règle pour un trafic modéré |
|---|---|
| Places | 200 moins les sites existants, proxies et sites désactivés inclus. Les alias partagent une place |
| CPU | En dessous de 1 cœur, multipliez les cœurs par 50 et arrondissez à l’entier inférieur. De 1 à moins de 2 cœurs, prévoyez 50 sites. Dès 2 cœurs, 200 sites. Déduisez les sites existants |
| Mémoire | Les paliers 1, 2 et 4 GiB correspondent à 10, 100 et 200 sites, avec environ 10% de tolérance pour le système. Sous le premier palier, différez l’ajout. Après déduction des sites existants, vérifiez la mémoire disponible. Réservez 15% du total, au moins 256 MiB, et prévoyez 4 MiB par nouveau site statique |
| Disque | Gardez 15% de la capacité totale, au moins 512 MiB, et 64 MiB temporaires. L’espace libre tient déjà compte des fichiers présents. Ajoutez le complément des secondes versions, une mise à jour du plus gros site et deux versions par nouveau site, répertoires inclus. Arrondissez au bloc supérieur |
| Inœuds | Si leur nombre est disponible, réservez 5%, puis comptez fichiers et répertoires des secondes versions, d’une mise à jour complète et des deux versions de chaque nouveau site |

Ubuntu fournit les [blocs libres et inœuds](https://man7.org/linux/man-pages/man2/statfs.2.html) du système de fichiers des sites, la [mémoire système](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html) et les ressources CPU accessibles au processus. Les limites parentes visibles de [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html) sont prises en compte. Aucune estimation si des données essentielles manquent. Après mise à niveau, les anciens sites sont mesurés automatiquement sans nouvel envoi.

![Places supplémentaires selon chaque ressource](../size-server.png)

**Si l’estimation vaut 0**, identifiez la limite avant de libérer de l’espace, d’augmenter les ressources ou de réduire la charge. Cet avis n’arrête aucun site. Le plafond est de 200 sites. Prévoyez séparément pointes de trafic, certificats, bases et applications. Le calculateur aide à choisir une offre.

### Dimensionnement à partir de vos pages

Cliquez sur **Capacité** ou téléchargez le calculateur indépendant. Créez un groupe par type de site. Chargez des pages types en observant l’onglet Réseau du navigateur. Incluez HTML, images, polices, scripts et réponses API. Pondérez la première visite et les suivantes selon leur fréquence. Avec un CDN, consultez les transferts depuis l’origine. Calculez séparément diffusion continue, téléchargements et connexions persistantes.

| Estimation | Calcul |
|---|---|
| Sortie sur 30 jours (GiB) | Additionnez `sites × vues quotidiennes par site × MiB par page` pour chaque groupe, puis multipliez par 30 ÷ 1024 |
| Débit montant (Mbps) | Additionnez `pointe en pages/s par groupe × MiB par page` et multipliez par 8.388608 × 1.3. Les pointes sont supposées simultanées |
| Deux versions statiques (MiB) | Additionnez `sites × MiB décompressés par version` et multipliez par 2. La première publication occupe une seule version |
| Disque prévu (GiB) | Arrondissez à l’entier supérieur `(système et autres fichiers en GiB + (deux versions en MiB + plus gros site en MiB + 64 MiB) ÷ 1024) × 1.3` |

Adaptez les 20 GiB de l’exemple au système, aux journaux, aux sauvegardes et aux fichiers conservés de sites supprimés. La publication écrit dans un nouveau répertoire et ne nettoie la version la plus ancienne qu’après réussite. D’où la place pour une mise à jour du site le plus lourd et 64 MiB temporaires. Surveillez blocs et inœuds avec de petits fichiers. 1 MiB = 1,048,576 octets, 1 GiB = 1024 MiB. Les Mbps sont décimaux.

**Pour 10 sites**, 100 vues quotidiennes par site de 2 MiB donnent environ 58.59 GiB sur 30 jours. Avec une pointe globale de 3 pages/s, prévoyez 65.43 Mbps en émission. À 0.25 MiB par vue, les mêmes visites nécessitent environ 7.32 GiB/mois et 8.18 Mbps.

![Calculateur avec plusieurs groupes de tailles différentes](../capacity.png)

## Fonctionnalités

![SitePilot sur Ubuntu via un tunnel SSH](../dashboard.png)

| Usage | Rôle de SitePilot | À préparer |
|---|---|---|
| Site statique | Décompresse, distribue par domaine, conserve la version précédente et gère le repli SPA | HTML public ou ZIP du site compilé |
| Proxy inverse | Détecte les ports autorisés et configure le proxy après confirmation | Application HTTP en service |
| HTTPS public | Caddy obtient et renouvelle les certificats admissibles et redirige HTTP | DNS correct et accès public |
| Maintenance | Contrôles, mises à jour, sauvegarde des deux versions, restauration, activation, rechargement et estimation | Jeton d’administration. SSH et sudo pour changer de jeton ou gérer le système |
| Suivi et journaux | Échantillonnage toutes les 3 secondes, regroupement des alias, requêtes, vues, erreurs et volumes HTTP entrants et sortants | Aucun script de suivi. Indiquez les débits souscrits pour les pourcentages |
| Gestion distante | Interface et terminal partagent l’API locale sur `127.0.0.1:9180` | Compte SSH et redirection locale autorisée |

Un seul administrateur est prévu. Le jeton donne accès à tous les sites qui partagent un compte de service. Le logiciel ne fournit ni isolation entre clients, ni enregistrement de domaine, hébergement DNS, base de données, supervision des applications, répartition en grappe ou haute disponibilité. Vous gardez la main sur le pare-feu, les enregistrements DNS et les migrations.

Choisissez le thème clair ou sombre de style macOS ou suivez le système. Le globe en haut à droite de la connexion ou dans la barre latérale permet de changer de langue. Le navigateur mémorise ce choix. Sur mobile, les outils sont regroupés en icônes.

![Thème sombre](../dark.png)

## Comment une IPv4 unique dessert plusieurs sites

Prenons deux sites statiques et une application. Les quatre enregistrements A partagent une IPv4 publique. Remplacez l’adresse documentaire `203.0.113.10` par l’adresse publique joignable de votre serveur.

| Zone DNS | Hôte | Valeur A | Domaine dans SitePilot | Destination |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | Accueil statique A |
| example.com | www | 203.0.113.10 | www.example.com | Alias de A |
| example.org | @ | 203.0.113.10 | example.org | Site indépendant B |
| example.com | api | 203.0.113.10 | api.example.com | Transfert vers `127.0.0.1:3001` |

~~~text
Navigateur du visiteur
    │  ① DNS renvoie la même IPv4
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② Sélection du certificat par SNI
                                   │  ③ Routage selon le nom demandé
                                   ├── example.com / www.example.com  →  Site A
                                   ├── example.org                    →  Site B
                                   └── api.example.com                →  Application locale sur 3001

Navigateur d’administration → poste local 127.0.0.1:19180
    │  tunnel SSH chiffré
    ▼
serveur 127.0.0.1:9180 → SitePilot ── validation et rechargement ──▶ Caddy
~~~

1. **DNS trouve l’adresse.** Plusieurs [enregistrements A](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) peuvent pointer vers une IPv4. Saisissez uniquement l’IP dans le champ A. L’URL et le protocole déterminent le chemin et le port.
2. **HTTPS choisit le certificat.** Pendant la négociation TLS, le navigateur indique généralement le nom via [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3). Caddy choisit un certificat couvrant ce nom et le client le vérifie.
3. **HTTP indique le site.** Pour `https://example.org/posts/1`, HTTP/1.1 envoie généralement `Host: example.org`. HTTP/2 et HTTP/3 peuvent utiliser [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2). [Caddy sélectionne le site par nom](https://caddyserver.com/docs/caddyfile/concepts) puis cherche la ressource dans B. Une requête à l’IP seule peut ne correspondre à aucun site.
4. **Le proxy appelle l’application.** Pour `api.example.com/orders?id=7`, Caddy interroge `http://127.0.0.1:3001/orders?id=7` en interne et renvoie la réponse. Le domaine reste affiché et l’application peut écouter uniquement sur la boucle locale. Voir [reverse_proxy de Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).
5. **La gestion passe par une voie distincte.** Les sites continuent à fonctionner après fermeture du tunnel. Le tunnel d’administration ne rend pas un serveur accessible au public à lui seul.

### Que se passe-t-il lors de la publication ?

Les deux interfaces envoient les changements à l’API locale. Elle vérifie le jeton, la révision, l’unicité des domaines et les limites, prépare un répertoire et produit un Caddyfile provisoire. Elle exécute `caddy validate` puis `caddy reload` via un socket Unix local. En cas de succès elle remplace la configuration et conserve les anciens fichiers. Sinon elle tente de rétablir la configuration et indique l’erreur. Toute modification périmée est refusée. Actualisez et vérifiez avant de réessayer.

L’exemple illustre le routage. SitePilot gère les vrais répertoires par identifiant de site et de version.

~~~caddyfile
example.com, www.example.com {
    root * /var/lib/sitepilot/www/SITE_A/VERSION_A
    file_server
}
example.org {
    root * /var/lib/sitepilot/www/SITE_B/VERSION_B
    file_server
}
api.example.com {
    reverse_proxy 127.0.0.1:3001
}
~~~

## Installation lorsque vous décidez de déployer

Pour découvrir l’interface, téléchargez et ouvrez [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html). Les étapes suivantes activent des services systemd. Sauvegardez les sites existants et planifiez l’utilisation des ports.

### 1. Vérifier l’architecture et les ports sous Ubuntu

Ubuntu Server 24.04 LTS avec systemd et les droits sudo est recommandé. Des paquets sont disponibles pour amd64 et arm64. Les mesures de capacité proviennent d’amd64. Exécutez les commandes dans l’ordre.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

La première doit afficher `amd64` ou `arm64`, la seconde `systemd`. Si les ports sont libres, la troisième affiche uniquement l’en-tête. Identifiez tout service Nginx, Apache ou autre utilisant 80, 443 ou 9180 avant d’intervenir. SitePilot exploite son propre service Caddy sans reprendre les configurations existantes.

### Installation depuis le dépôt APT (recommandée)

Exécutez ces commandes sous Ubuntu. Si curl manque, lancez d’abord `sudo apt update && sudo apt install ca-certificates curl`. Les commandes vérifient le fichier source et limitent la clé à ce dépôt. APT choisit et vérifie le paquet adapté à votre architecture. Arrêtez-vous en cas d’erreur de somme de contrôle ou de signature.

Pour télécharger le deb dans le répertoire courant sans l’installer, remplacez `sudo apt install sitepilot` et les lignes suivantes du bloc par `apt download sitepilot`.

~~~bash
src=$(mktemp) &&
curl -fsSL https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/sitepilot.sources -o "$src" &&
echo "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918  $src" | sha256sum -c - &&
sudo install -m 0644 "$src" /etc/apt/sources.list.d/sitepilot.sources &&
rm -f "$src" &&
sudo apt update &&
sudo apt install sitepilot &&
sitepilot doctor &&
sudo sitepilot menu
~~~

Après la vérification, passez à l’étape 4 et conservez le premier jeton. Un seul ajout du dépôt suffit. Si le serveur ne peut pas accéder à GitHub, suivez les étapes 2 et 3.

### 2. Télécharger et copier le paquet

Ouvrez [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1), choisissez un fichier et cliquez sur **Download raw file**.

| Fichier | Usage |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Serveurs Intel ou AMD x86-64 |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | Serveurs ARM 64 bits |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | Vérification SHA-256 des téléchargements |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | Documentation et exemples hors ligne en dix langues |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | Manuel hors ligne en chinois avec sommaire, commandes et captures |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | Simulation dans le navigateur sans accès au jeton du serveur |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | Calculateur autonome de ressources et de débit |

Ouvrez PowerShell ou un terminal **dans le dossier des téléchargements de votre ordinateur**. Remplacez `USER`, `SERVER` et `22` par l’utilisateur SSH, l’adresse et le port. Sur ARM changez `amd64` en `arm64`. Si les fichiers sont déjà sur le serveur, ignorez la copie. Au premier accès vérifiez l’empreinte SSH auprès du fournisseur.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` utilise `-P` en majuscule pour le port et `ssh` utilise `-p` en minuscule. L’envoi doit atteindre 100%. Une fois connecté, continuez dans le terminal Ubuntu.

### 3. Vérifier et installer avec APT

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

Vérifiez la présence du nom de fichier et de `OK`. Si le fichier ou la ligne de contrôle manque, ou si le contrôle échoue, revérifiez la version et la source du téléchargement. Après vérification de l’intégrité, poursuivez.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

Le mot de passe sudo reste invisible. Vérifiez les changements proposés par APT avant de confirmer. Conservez `./` pour installer le deb local avec ses dépendances. Si elles sont déjà présentes, la mise à jour de l’index est facultative. Le service fonctionne sans Docker, Python, Node.js ni bureau et n’ajoute aucun dépôt APT tiers. Le script facultatif `setup.sh` du dépôt effectue des contrôles dans son dossier.

Attendez **4 contrôles réussis** pour systemd, Caddy, le service de gestion et l’authentification. Caddy peut laisser 80/443 libres tant qu’aucun site n’existe. Vérifiez séparément DNS public, certificats et applications.

### 4. Première connexion et renouvellement du jeton

- Le programme d’installation appelle `sitepilot keygen` pour obtenir **48 caractères hexadécimaux** grâce à la source aléatoire sécurisée du système. Le premier accès interactif à `sudo sitepilot menu` affiche le jeton et rappelle de le conserver. Enregistrez-le immédiatement dans un gestionnaire de mots de passe. Il est absent des journaux d’installation.
- Choisissez **11** ou lancez `sudo sitepilot token` pour l’afficher. Ne le partagez pas et gardez-le hors de Git, des liens et des captures. Le terminal interactif affiche un rappel. La redirection explicite de `token` donne la valeur brute.
- Choisissez **12** ou lancez `sudo sitepilot reset-token` et confirmez par `RESET` en majuscules. Toute autre réponse annule. SitePilot génère un jeton et redémarre la gestion. Après réussite, les anciens jetons expirent et les navigateurs se reconnectent à la prochaine requête API. Caddy continue de fonctionner.
- Utilisez **13** pour SSH, **14** pour la langue, **15** pour la capacité, **16–18** pour mettre à jour une page, exporter ou recharger, **19–20** pour les mesures et les accès, **0** pour quitter. `sudo sitepilot` ouvre aussi le menu.

## Accéder au panneau depuis votre ordinateur par SSH

**Ouvrez un second terminal sur votre ordinateur** et remplacez l’utilisateur, l’adresse et le port. Lancez le tunnel en local, hors de la session distante.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. Authentifiez-vous et laissez la fenêtre ouverte. L’absence de sortie après connexion est habituelle.
2. Ouvrez [http://127.0.0.1:19180/](http://127.0.0.1:19180/) sur votre ordinateur. Collez le jeton, puis cliquez sur **Se connecter**. Lorsque **Caddy connecté** apparaît, vous pouvez créer un site.
3. Cliquez sur **Se déconnecter** en fin de session, puis appuyez sur `Ctrl+C` dans le terminal du tunnel. Si 19180 est occupé, utilisez par exemple 19181 dans le premier port de la commande et dans le navigateur. Laissez 9180 sur le serveur.

La [redirection locale OpenSSH](https://man.openbsd.org/ssh.1#L) écoute sur le port 19180 de la boucle locale. Votre navigateur utilise HTTP localement, SSH chiffre la liaison entre les machines et le serveur contacte sa propre adresse 127.0.0.1:9180. Gardez le panneau et l’interface d’administration Caddy hors d’Internet. Un navigateur sur le même Ubuntu peut utiliser le [port local 9180](http://127.0.0.1:9180/).

![Connexion et choix de langue](../login.png)

## De la première page au proxy automatique

### 1. Essayer sans acheter de domaine

Dans la liste vide cliquez sur **Essayer un exemple**. Conservez `hello.test`, les fichiers statiques et HTTP seul. Cliquez sur **Enregistrer**. Lancez la commande sous Ubuntu et cherchez `SitePilot OK`.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

Au besoin, installez curl avec `sudo apt install curl`. Le suffixe `.test` sert aux essais et requiert généralement une résolution locale. Même sans DNS public, quiconque atteint le port 80 avec le bon en-tête Host peut accéder au site. Réservez-le aux fichiers publics.

![Formulaire de liaison de plusieurs noms](../editor.png)

![Page d’accueil de démonstration vérifiée sur Ubuntu](../check.png)

### 2. Publier vos propres pages

1. Un fichier `.html` ou `.htm` devient `index.html`. Pour plusieurs fichiers, créez un ZIP du site compilé avec la page d’accueil à la racine ou dans un unique dossier parent. Excluez les secrets, les sources du serveur, `.env`, `.git` et `__MACOSX`.
2. Choisissez **Fichiers** et saisissez un domaine ou une URL racine comme `blog.test` ou `https://example.org/`. Omettez chemin, paramètres et port. Les nouveaux noms sans protocole utilisent HTTPS, sauf `.test` en HTTP. La mention explicite `http://` demande un accès non chiffré.
3. Déposez le fichier, contrôlez le poids et la capacité et cliquez sur **Publier**. Pour un domaine existant, le bouton devient **Mettre à jour**. Vérifiez la portée. Tous les alias partagent les fichiers. Lors d’une modification, laissez le champ vide pour les conserver.
4. Pour servir plusieurs domaines, utilisez **Création avancée** ou **Modifier** et séparez les noms par des espaces ou virgules, par exemple `example.com, www.example.com`. Laissez le repli SPA désactivé pour du HTML simple. Activez-le pour actualiser les sous-chemins gérés côté navigateur par Vue ou React.
5. Choisissez **Vérifier**. Pour un site statique, le serveur demande localement le domaine et compare la longueur et le SHA-256 de la page d’accueil. Vérifiez aussi images, scripts et certificat depuis une autre machine avec le nom réel.

![Envoi des fichiers](../quick.png)

![Vérification locale du site statique](../verified.png)

### 3. Configurer automatiquement le proxy inverse

Démarrez l’application HTTP Node.js, Python, Go ou autre sur le même serveur. Pour un conteneur, publiez son port sur la boucle locale de l’hôte. Vérifiez-le avec ces commandes.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

Choisissez **Application** et saisissez `api.example.com`. Le panneau interroge les ports autorisés par HTTP HEAD. Une seule réponse est sélectionnée automatiquement. Pour plusieurs, choisissez la bonne. Si aucune application ne répond, démarrez-la et cliquez sur **Détecter**. Choisissez **Créer le proxy** et confirmez la destination. La publication rapide la revérifie avant enregistrement.

**Une réponse HTTP indique seulement qu’un service a répondu.** Les autres chemins peuvent fonctionner malgré un 404 ou 405 à la racine. Assurez-vous que la publication est autorisée. Évitez les consoles privées et API internes sans authentification. La vérification du proxy porte sur `HEAD /`. Testez aussi les chemins métier. Le formulaire avancé permet de choisir manuellement un port autorisé.

Les ports initiaux sont `3000 3001 8000 8080`. Dans `/etc/sitepilot/ports`, séparez les ports par des espaces ou retours à la ligne. Plage autorisée de 1024 à 65535 sauf 2019 et 9180. Exécutez `sudo systemctl restart sitepilot` et actualisez le panneau. Désactivez le site avant de retirer son port de la liste. Le retrait seul laisse les proxies existants actifs.

![Sélection d’un service local détecté](../proxy.png)

![Vérification du proxy](../proxy-check.png)

### 4. Passer au nom réel et à HTTPS

Créez les enregistrements A chez votre fournisseur. On utilise souvent `@` pour la racine, `www` ou `api` pour les sous-domaines. Ajoutez AAAA uniquement si IPv6 fonctionne. Vérifiez IP publique, NAT, groupe de sécurité, pare-feu et TCP 80 et 443. Conservez l’accès SSH. Les domaines publics n’utilisent ni 19180, ni 9180, ni les ports internes des applications.

Choisissez HTTPS et laissez le temps à la résolution DNS et à la délivrance du certificat. [HTTPS automatique de Caddy](https://caddyserver.com/docs/automatic-https) obtient et renouvelle les certificats si les conditions sont réunies. Testez depuis une autre machine. Sous PowerShell, utilisez `curl.exe` si nécessaire.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

Contrôlez la résolution, la redirection HTTP et le contenu HTTPS. Avec un CDN, l’IP peut être celle du nœud. Testez l’origine séparément. Respectez les alertes de certificat. **Actif** indique uniquement la prise en compte de la route.

### 5. Accès sur téléphone

Établissez le même tunnel avec un client SSH mobile acceptant les redirections locales, puis ouvrez l’adresse locale sur ce téléphone. Le 127.0.0.1 de votre ordinateur reste propre à celui-ci. L’icône du terminal affiche l’aide SSH, le graphique ouvre le calculateur et le globe change la langue.

![Gestion des sites sur mobile](../mobile.png)

## Mises à jour, sauvegardes et retour en arrière

Repérez le domaine dans **Liste des sites** puis cliquez sur **Mettre à jour**. Vous pouvez aussi passer par **Maintenance** ou saisir le nom principal ou un alias dans la zone de publication. Laissez les DNS en place. Sauvegardez avant de remplacer plusieurs fichiers.

### S’exercer avec l’exemple

Dans le chapitre des mises à jour du manuel hors ligne, enregistrez les deux fichiers intégrés `garden-v1.zip` et `news-v2.html`. Vous pouvez consulter les [sources de l’exemple](../../examples/update). Gardez le ZIP d’installation du serveur à part.

1. Ouvrez la démo depuis le manuel, saisissez `garden.test` et choisissez **garden-v1.zip**. Dépliez l’aperçu et vérifiez les deux pages et trois fichiers avant de cliquer sur **Publier**.
2. Repérez `garden.test`, cliquez sur **Mettre à jour** et choisissez **news-v2.html**. Dans **Contenu à mettre à jour**, sélectionnez `news/index.html` et confirmez. L’accueil et la feuille de style commune restent intacts.
3. Dans **Maintenance** consultez l’historique et cliquez sur **Rétablir**. La démo simule l’état sans exécuter les pages envoyées. Sur Ubuntu, le visiteur à l’adresse `/news/` voit l’annonce passer du samedi au dimanche puis revenir au samedi. Configurez la résolution locale de `.test` côté visiteur.

![L’actualisation de l’article affiche l’annonce du dimanche sous Ubuntu](../garden-preview.png)

### Choisir les fichiers à modifier

| Objectif | Fichier | Confirmation |
|---|---|---|
| Remplacer l’accueil | Nouveau HTML | Avec plusieurs fichiers, le choix par défaut est **Remplacer uniquement index.html et conserver le reste**. Un fichier unique remplace directement l’accueil |
| Modifier un article | HTML de nom quelconque | Dans **Contenu à mettre à jour**, sélectionnez `docs/index.html` ou la page existante. Contrôlez l’URL, par exemple `/docs/` |
| Changer les images, styles ou scripts ou ajouter des pages | ZIP du site complet | Le ZIP remplace le site. Les fichiers manquants seront absents de la nouvelle version |
| Passer de plusieurs fichiers à un seul | Un HTML | Choisissez explicitement **Remplacer tout le site et retirer les autres fichiers** |
| Modifier uniquement domaines ou protocole | Aucun fichier | Cliquez sur **Modifier** et enregistrez. Les fichiers restent en place |

![Modification de docs/index.html seule](../page-update.png)

1. Contrôlez URL, page cible, nouvelle taille totale et alias. Cliquez sur **Mettre à jour** et lisez le récapitulatif avant de confirmer. Une annulation préserve le site.
2. Le panneau adresse le domaine à Caddy en local et compare la page d’accueil ou la page choisie à l’envoi. Après vérification, actualisez l’URL réelle et contrôlez images, styles, cache du CDN et certificat HTTPS depuis l’extérieur.
3. En cas de problème, utilisez **Rétablir** dans **Maintenance**, confirmez puis vérifiez le nom principal et les alias. Les deux versions statiques sont échangées sans toucher aux domaines et au protocole. Seules deux versions sont conservées. Une publication ultérieure peut supprimer les plus anciennes.
4. Pour rétablir une copie ZIP, cliquez sur **Mettre à jour** dans le site d’origine, envoyez le ZIP complet, confirmez et contrôlez. Les mêmes limites d’envoi s’appliquent. **N’envoyez jamais une sauvegarde de tout le serveur comme ZIP de site.**

### Maintenance

![Contrôle de deux domaines, sauvegardes et opérations récentes](../operations.png)

- **État.** Le panneau indique l’état de son API, la connexion à l’administration Caddy et la cohérence de la configuration enregistrée. Examinez tout écart via SSH et testez également l’accès public.
- **Tout vérifier** parcourt domaines et alias actifs, jusqu’à 4 en parallèle. Le suivi indique la progression et les échecs et permet d’arrêter le contrôle. Il compare l’accueil statique ou vérifie `HEAD /` pour un proxy. Un serveur indisponible peut produire un 502.
- **Sauvegarder l’actuelle** et **Sauvegarder la précédente** téléchargent les fichiers statiques choisis en ZIP sans jeton, configuration, certificats, bases ni application. La seconde option nécessite une version précédente. Conservez des copies externes avec vos sauvegardes du serveur complet.
- **Valider et recharger** demande confirmation et recharge les routes en place sans toucher aux fichiers ni arrêter le serveur. **Suspendre** suspend tous les noms du site en conservant fichiers et place. **Activer** rétablit l’accès.
- **Activité récente** affiche les 50 dernières modifications et rechargements depuis le panneau et le terminal, avec heure, action, domaine principal, résultat et révision. Les connexions refusées, aperçus, téléchargements et annulations sont exclus. Utilisez SSH pour les journaux système, mises à niveau, changements de jeton et redémarrages.

## Suivi en temps réel, trafic et journaux

Après connexion, ouvrez **Maintenance**. Les graphiques de la dernière minute apparaissent au-dessus des trois onglets. La démo simule ressources, trafic et journaux localement. La mention **Serveur simulé** reste visible en pause.

![Ressources, utilisation du lien et classement de quatre sites pendant le transfert de 20 MiB sur Ubuntu](../monitor-transfer.png)

Lors de cet essai isolé, le chargement du HTML et de la ressource de `size4.test` a ajouté 1 vue, 2 requêtes et 20 MiB de corps sortant. Les trois autres sites sont restés inchangés. Les débits de référence étaient de 100 Mbps en envoi et 200 Mbps en réception.

### Lire la charge du serveur

| Indicateur | Source | Interprétation |
|---|---|---|
| CPU | Différence de temps cumulé de tous les cœurs entre deux lectures de `/proc/stat`, hors inactivité et attente d’E/S | 0–100% du serveur. Un seul cœur saturé sur deux correspond à environ 50% |
| **Mémoire** | `MemTotal − MemAvailable`, mémoire utilisée et totale | La mémoire disponible reflète les caches récupérables. La capacité tient aussi compte des quotas |
| **Disque des sites** | `statfs` sur le système de fichiers de `/var/lib/sitepilot/www`. Blocs utilisés égaux au total moins les libres | Inclut tout le contenu de la partition. La capacité se base sur l’espace accessible au compte de service après réserves |
| **Bande passante** | Vert continu ↑ envoi, bleu pointillé ↓ réception. Différence d’octets divisée par la durée réelle | B/s, KiB/s ou MiB/s, SSH et autres flux du serveur inclus. Priorité aux interfaces liées à un périphérique. À défaut, toutes les interfaces sauf la boucle locale |

1. Un échantillon toutes les 3 secondes, jusqu’à 21 points. CPU et débits demandent deux relevés valides. `—` indique une donnée manquante. L’heure est locale au navigateur. Le SVG est tracé sur place, sans analyse externe.
2. Dépliez **Débit maximal et utilisation**. Pour 100 Mbps en envoi et 200 Mbps en réception, entrez `100` et `200`. Ces valeurs sont effacées au rechargement ou à la déconnexion. Laissez vide pour les débits seuls.
3. Le pourcentage vaut `octets/s × 8 ÷ (limite en Mbps × 1,000,000) × 100%`. À 10 MiB/s, environ 83.89 Mbps, on utilise 83.9% de 100 Mbps. Le débit virtuel peut différer de l’abonnement. Interfaces multiples, trafic privé ou pointes peuvent donner plus de 100%.
4. Utilisez **Suspendre** pour lire tranquillement. Modifier les filtres relance une consultation. Masquer l’onglet ou fermer la fenêtre suspend les requêtes du navigateur. La collecte continue sur le serveur. Les cycles indépendants peuvent ajouter quelques secondes de délai. Vérifiez les alertes et l’heure de mise à jour en cas de déconnexion.

Consultez le [système de fichiers proc de Linux](https://docs.kernel.org/filesystems/proc.html) et les [statistiques des interfaces réseau](https://docs.kernel.org/networking/statistics.html).

### Repérer les sites les plus fréquentés ou les plus lourds

Dans **Trafic** choisissez l’heure en cours, aujourd’hui ou les 7 derniers jours. Triez par vues, requêtes, erreurs, trafic entrant ou sortant décroissant. Les heures et jours suivent **UTC**. La semaine couvre aujourd’hui et les 6 jours précédents. Le début réel est affiché. Les visites non recueillies avant la mise à niveau ne peuvent être reconstituées. Les alias partagent l’identifiant du site. Mises à jour et retours en arrière gardent les compteurs. La suppression retire le site des totaux. Une recréation attribue un nouvel identifiant.

- **Vues** compte les GET HTML ou XHTML réussis en 2xx, robots inclus. On ne mesure pas les visiteurs uniques. La navigation interne d’une SPA, les 304 ou le cache du navigateur ou du CDN peuvent ne générer aucune vue.
- **Requêtes** regroupe pages, images, CSS, API, HEAD et échecs terminés. Une page et 5 images récupérées à l’origine donnent 1 vue et 6 requêtes. **Erreurs** regroupe 4xx et 5xx. Les noms sans site, les redirections HTTPS automatiques avant routage et les sondes internes sont exclus.
- **Volumes.** Caddy mesure les octets des corps de requête lus et de réponse envoyés. En-têtes, TLS, retransmissions, tunnel, échanges internes et autres applications sont exclus du site. Les débits indiquent la charge globale. Classez les sites par volume sortant pour trouver les plus lourds. La facturation suit les règles du fournisseur.

![Statistiques des sites statiques et des proxies sur Ubuntu via SSH](../monitor-traffic.png)

### Diagnostiquer les accès anormaux

![Journaux réels filtrés par site, état et chemin](../monitor-logs.png)

1. Dans **Sites** ou **Trafic**, cliquez sur **Accès** près du site pour le présélectionner. L’onglet supérieur permet aussi d’afficher tous les sites.
2. Choisissez `4xx` et recherchez `/missing` pour retrouver les fichiers manquants. Vérifiez le ZIP et la casse des liens. Pour `5xx`, repérez le domaine, l’heure et le chemin. Un `502` sur le proxy nécessite de vérifier processus, port et chemins publics autorisés.
3. Chaque ligne donne heure locale du navigateur, état HTTP, méthode, chemin demandé, domaine servi, sous-réseau source, durée et taille des corps dans les deux sens. **Effacer les filtres** réaffiche tous les sites de la période. Recherchez un alias par son nom.
4. Les filtres portent sur les **100 derniers accès disponibles par site** et renvoient au plus 100 lignes cumulées. Les compteurs de période indépendants peuvent être supérieurs. Les longs chemins sont abrégés à l’écran. Évitez les secrets et données personnelles dans les chemins.

### Collecte et conservation

Les [journaux Caddy](https://caddyserver.com/docs/caddyfile/directives/log) et [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) consignent l’identifiant du site et les champs de requête. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) ignore les sondes locales munies du marqueur interne. Cela fonctionne aussi en proxy et sans JavaScript intégré au site. Les en-têtes de requête et de réponse et les paramètres de requête sont omis. Le pair direct est limité au réseau /24 en IPv4 et /48 en IPv6. Un CDN peut apparaître comme source.

Le service lit les fichiers privés de façon incrémentale. Il sauvegarde agrégats et positions environ toutes les 30 secondes et lors d’un arrêt normal. Rotation à 8 MiB ou 24 heures, au plus 3 archives et une limite de 168 heures. Un trafic important réduit la durée. Au redémarrage, les fichiers disponibles permettent de reconstruire les entrées récentes et de compter les accès en attente. Arrêt prolongé, disque plein, corruption ou suppression avant lecture peuvent produire des lacunes. Vérifiez le disque et les deux services si les statistiques tardent ou semblent incomplètes. Ces compteurs temporaires ne conviennent pas à une facturation ou à un audit exhaustif.

## Menu numéroté et commandes

Sur Ubuntu, exécutez `sudo sitepilot` ou `sudo sitepilot menu`. Entrez un numéro et appuyez sur Entrée. Les chemins d’envoi désignent des **fichiers sur le serveur**. Pour les fichiers de votre ordinateur, utilisez le navigateur.

| N° | Action | Commande sur Ubuntu |
|---|---|---|
| 1 | Lister les sites, leurs domaines et la révision de la configuration | `sudo sitepilot list` |
| 2 | Créer un site ou remplacer tout son contenu. Pour une seule page, voir 16 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | Configurer un proxy inverse | `sudo sitepilot proxy api.test 3001` |
| 4 | Rechercher des applications sur les ports autorisés | `sudo sitepilot apps` |
| 5 | Vérifier la page d’accueil et le DNS. La commande accepte aussi un chemin de page | `sudo sitepilot verify blog.test` |
| 6 | Activer un site désactivé | `sudo sitepilot enable blog.test` |
| 7 | Désactiver tous les domaines du site | `sudo sitepilot disable blog.test` |
| 8 | Permuter la version actuelle et la précédente | `sudo sitepilot rollback blog.test` |
| 9 | Dissocier tous les noms en conservant les fichiers sur le disque | `sudo sitepilot remove blog.test` |
| 10 | Vérifier les services | `sitepilot doctor` |
| 11 | Afficher le jeton actif | `sudo sitepilot token` |
| 12 | Générer un nouveau jeton après confirmation | `sudo sitepilot reset-token` |
| 13 | Afficher les instructions de redirection SSH locale | `sitepilot tunnel` |
| 14 | Enregistrer la langue de la ligne de commande | `sudo sitepilot --lang en menu` pour l’anglais pendant cette session |
| 15 | Ressources, taille des sites, pages et capacité restante | `sudo sitepilot capacity` |
| 16 | Remplacer uniquement une page HTML existante | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | Exporter une version. Remplacer `previous` par `current` pour la version en ligne | `sudo sitepilot backup blog.test previous` |
| 18 | Confirmer, valider et recharger toutes les routes enregistrées | `sudo sitepilot reload` |
| 19 | Indicateurs du serveur et trafic du jour | `sudo sitepilot monitor` avec, au choix, `hour`, `day` ou `week` |
| 20 | Accès récents par domaine principal ou alias. Appuyer sur Entrée pour tout voir | `sudo sitepilot logs blog.test` omettre le domaine pour tous les sites |
| 0 | Quitter sans arrêter les sites | `sitepilot --help` pour l’aide sur les commandes |

L’option 19 affiche un relevé instantané. Lancez `sudo watch -n 3 sitepilot monitor day` sur Ubuntu pour suivre les mesures en continu. Arrêtez avec Ctrl+C. L’option 20 affiche jusqu’à 100 accès récents sur les 7 derniers jours. Les heures du terminal sont en UTC.

**Mettre à jour une page.** Dans l’option 16, sélectionnez par son numéro un fichier HTML existant, saisissez le chemin du nouveau fichier HTML sur Ubuntu, vérifiez les changements et tapez `y`. Tous les alias sont mis à jour ensemble. Les sites actifs sont vérifiés après la publication. Relancez le contrôle avec `sudo sitepilot verify blog.test docs/index.html`. La commande `publish` remplace toujours le site entier.

L’option 17 crée dans le répertoire courant du serveur un ZIP au suffixe aléatoire avec les permissions 0600. Choisissez un répertoire privé hors de la racine web. Avant d’afficher le nom du fichier, l’outil contrôle la taille des fichiers, l’intégrité du ZIP et la présence d’une page d’accueil non vide.

**Exercice dans le terminal.** Créez deux pages dans un répertoire temporaire sur un serveur de test. `mktemp` évite d’écraser des fichiers existants. Les deux domaines de test doivent être libres.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

Les deux requêtes atteignent 127.0.0.1 et doivent renvoyer respectivement A et B. Vérifiez les domaines et tapez `y` pour confirmer une mise à jour, un proxy, une activation, une désactivation ou un retour en arrière. La suppression exige le nom principal complet. Sans port de proxy, l’outil recherche les applications et propose un choix si plusieurs répondent. Il conserve les alias et le routage en place. Utilisez le panneau pour ajouter plusieurs alias, modifier les protocoles ou définir le comportement de repli d’une SPA.

![Conseils SSH et ligne de commande](../commands.png)

### Dix langues

Le navigateur mémorise votre choix local. Le menu 14 enregistre la langue du terminal sur le serveur dans `/etc/sitepilot/language`. L’ordre de priorité est `--lang`, `SITEPILOT_LANG`, la préférence enregistrée, puis le chinois. Les commandes, `y` et `RESET` restent identiques. L’arabe se lit de droite à gauche, les commandes, domaines et ports de gauche à droite. Les traductions couvrent le panneau, les messages de vérification et la ligne de commande. APT, le système et les outils externes utilisent leurs propres réglages.

| Code | Langue | Code | Langue |
|---|---|---|---|
| zh | 简体中文 | en | English |
| es | Español | fr | Français |
| de | Deutsch | pt | Português |
| ru | Русский | ja | 日本語 |
| ko | 한국어 | ar | العربية |

~~~bash
sitepilot --lang en --help
sudo sitepilot --lang ja menu
sitepilot --lang es tunnel
~~~

## Maintenance, mises à niveau et dépannage

### Données et permissions

| Emplacement | Utilisation |
|---|---|
| `sitepilot.service` | Processus d’administration sous le compte restreint `sitepilot`, à l’écoute uniquement sur `127.0.0.1:9180` |
| `sitepilot-edge.service` | Service Caddy indépendant avec les ports des sites et le socket d’administration `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | Jeton réservé à root, mode 0600. Le service lit une copie via LoadCredential de systemd |
| `/etc/sitepilot/ports` | Ports HTTP locaux autorisés pour la publication |
| `/var/lib/sitepilot/Caddyfile` | État des sites, révisions et routes générées. Évitez les modifications manuelles et les restaurations partielles |
| `/var/lib/sitepilot/operations.json` | Les 50 dernières actions, mode 0600. Le fichier peut être absent avant la première action |
| `/var/lib/sitepilot/access/access.log` | Journal d’accès privé de Caddy hors des racines web. Fichier 0600, répertoire 0700 |
| `/var/lib/sitepilot/traffic.json` | Compteurs et positions de lecture sur 7 jours civils UTC, mode 0600. Aucun chemin de requête individuel |
| `/var/lib/sitepilot/www/` | Fichiers statiques classés par identifiant de site et par version |
| `/var/lib/sitepilot/data/` | Certificats, clés et données d’exécution de Caddy. Protégez les sauvegardes contenant ces données sensibles |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | Exécutable d’administration et Caddy 2.11.9 fourni |

Le navigateur place le jeton dans le sessionStorage de l’onglet. Déconnectez-vous sur un appareil partagé. Publiez uniquement du contenu public. Excluez les jetons, clés privées et sauvegardes des ZIP des sites et de Git. La suppression d’un site conserve le DNS, les certificats et les fichiers. Contrôlez l’espace occupé après plusieurs suppressions. Une panne du serveur touche tous les sites. Conservez des sauvegardes hors du serveur et entraînez-vous à les restaurer.

### Contrôles courants

~~~bash
sitepilot doctor
sudo sitepilot list
sudo sitepilot capacity
sudo sitepilot monitor week
sudo sitepilot logs
sudo systemctl status sitepilot sitepilot-edge --no-pager
sudo journalctl -u sitepilot -n 40 --no-pager
sudo journalctl -u sitepilot-edge -n 60 --no-pager
sudo du -sh /var/lib/sitepilot/www /var/lib/sitepilot/data
df -h /var/lib/sitepilot
df -i /var/lib/sitepilot
~~~

| Symptôme | Points à vérifier |
|---|---|
| Fenêtre SSH silencieuse | `-N` n’exécute aucune commande distante. Gardez la fenêtre ouverte et accédez au port local 19180. Si le port est occupé, choisissez-en un autre |
| Échec de connexion ou erreur 403 | Vérifiez le tunnel, `http://127.0.0.1:19180/` et les autorisations de redirection SSH. Exécutez `sitepilot doctor` sur le serveur |
| Erreur 401 à la connexion | L’option 11 affiche le jeton. Vérifiez les espaces. En cas de fuite, régénérez-le via 12 et reconnectez tous les navigateurs |
| Passerelle des sites déconnectée | Vérifiez les ports 80/443 et les journaux de `sitepilot-edge`. Résolvez les conflits avant de rétablir le service |
| Aucune visite | Vérifiez que les requêtes arrivent sur ce serveur. Consultez les requêtes des 7 derniers jours sous **Trafic**. Les sondes sont exclues. Images et appels d’API ne comptent pas comme pages vues |
| Journaux vides ou en retard | Retirez les filtres et attendez deux actualisations. Vérifiez l’accès de Caddy en écriture à `/var/lib/sitepilot/access`, le disque, l’horloge et les journaux des deux services |
| Débit réseau absent | Attendez deux mesures. Vérifiez les interfaces actives hors boucle locale avec `ip -s link`. Définissez les limites des deux sens pour les pourcentages |
| Résultat DNS incorrect | Comparez les enregistrements A/AAAA, le TTL, les caches et les réglages du CDN avec une résolution externe |
| Accueil en erreur 404 ou ressources absentes | Vérifiez le domaine, la structure de l’archive, la casse et les chemins de compilation. Réservez `curl -H` aux tests HTTP locaux |
| Certificat en attente | Vérifiez l’IP publique, la redirection, l’horloge et les journaux ACME. Évitez de multiplier les demandes de certificat |
| Proxy en erreur 502 ou application non détectée | Testez `127.0.0.1:PORT` en local, puis vérifiez l’adresse d’écoute, la liste des ports autorisés et le chemin réel de l’application |
| Échec de l’envoi | Vérifiez les tailles avant et après décompression, le nombre de fichiers, l’accueil, les chemins cachés, les liens symboliques et l’espace libre. Envoyez le site compilé |
| Ancien contenu après mise à jour | Vérifiez le périmètre, le chemin, le domaine et les résultats locaux, puis les caches du navigateur, du service worker et du CDN |
| Capacité absente ou nulle | En cas d’absence, actualisez et vérifiez l’accès aux répertoires, les compteurs et la configuration. Si elle vaut zéro, ouvrez **Détail de la capacité** et contrôlez `df -h` et `df -i` |
| Échec du téléchargement d’une sauvegarde | Vérifiez la disponibilité de la version, les droits de lecture, l’espace temporaire et le stockage de destination. Exportez une version à la fois |
| Données modifiées | Un autre onglet ou le terminal a enregistré des changements. Actualisez et vérifiez avant de renvoyer |

Si les services sont désactivés et les ports libres, exécutez `sudo systemctl enable --now sitepilot-edge sitepilot` puis `sitepilot doctor`.

### Sauvegarde, restauration et mise à niveau

Suspendez les publications. Sur Ubuntu, créez une archive réservée à root, vérifiez sa somme de contrôle, chiffrez-la et placez-en une copie ailleurs. Elle contient le jeton, les clés et les chemins d’accès. La journalisation peut continuer pendant une sauvegarde à chaud. Pour obtenir un instantané cohérent, arrêtez les deux services durant une plage de maintenance, puis redémarrez-les et vérifiez leur état.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **Mise à niveau · APT** Avec le dépôt activé, faites une sauvegarde puis exécutez `sudo apt update && sudo apt install --only-upgrade sitepilot`. Pour un deb local, ajoutez d’abord le dépôt ou continuez les téléchargements manuels.
- **Mise à niveau · .deb** Sauvegardez les données et vérifiez le nouveau deb comme indiqué plus haut. Exécutez `sudo apt install ./sitepilot_1.4.1_amd64.deb` pour l’architecture concernée. Planifiez les redémarrages des services, puis exécutez `sitepilot doctor`, `sudo sitepilot list` et `sudo sitepilot verify example.com` et effectuez un contrôle externe.
- **De 1.3.0 à 1.4.0.** L’installation ajoute la journalisation uniquement aux routes identiques à l’ancienne configuration générée. Sites, alias, versions, jeton, contenu et modifications manuelles sont préservés. Actualisez le navigateur, contrôlez la cohérence sous **Maintenance**, ouvrez l’URL publique et consultez les journaux quelques secondes plus tard.
- **Restauration.** Privilégiez une instance Ubuntu vierge et isolée, équipée d’une version compatible. Arrêtez les deux services, examinez l’archive et restaurez ensemble `etc/sitepilot` et `var/lib/sitepilot` depuis une sauvegarde fiable. Sauvez les données actuelles avant tout écrasement. Vérifiez que root possède le jeton en mode 0600 et que sitepilot possède les répertoires des sites. Démarrez Caddy puis le panneau. Vérifiez chaque site et renouvelez le jeton.
- **Désinstallation.** `sudo apt remove sitepilot` arrête les sites hébergés et conserve les données et le jeton. `sudo apt purge sitepilot` retire aussi le jeton, la langue du terminal et les réglages de ports. Les sites et les certificats restent dans `/var/lib/sitepilot`. Une réinstallation relit les routes conservées. Vérifiez quels sites remettre en ligne.

## Développement et tests

La branche principale contient les sources et les captures d’écran. `packages/v1.4.1` contient les fichiers distribuables. Le service Go utilise la bibliothèque standard et [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 pour les références HTML locales. Les ressources web et les langues sont intégrées. La compilation nécessite Go 1.26+, Python 3 et un accès réseau. Le script vérifie le SHA-256 de l’archive Caddy pour chaque architecture. Cette version a été compilée avec Go 1.27.5. Les paquets incluent les licences des tiers.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

Installez les dépendances Python dans un environnement virtuel sur une machine de développement. `build.py` produit les deux deb. `guide.py` génère le guide, l’aperçu, le calculateur et les sommes de contrôle. Les tests du navigateur cherchent `python` dans le PATH. Définissez `CHROME_PATH` pour utiliser Chrome déjà installé.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**Lecteur hors ligne facultatif.** À la racine du dépôt, lancez `python3 -m pip install markdown-it-py beautifulsoup4` puis `python3 docs/reader/build.py`. Ouvrez `dist/SitePilot-README.html` dans le navigateur pour lire les deux guides en dix langues avec les captures intégrées. Les téléchargements de paquets et les liens externes exigent une connexion. Une fois le navigateur configuré, testez le lecteur avec `python tests/readme_browser.py`.

| Source | Rôle |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | API locale, accès concurrents, état des sites et configuration |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | Contrôle des fichiers, détection des applications et vérification des sites |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | Taille des versions, analyse des ressources, capacité, ressources Linux et quotas |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | Remplacement de pages, historique, contrôle de configuration et sauvegardes |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | Échantillonnage, requêtes authentifiées, graphiques et filtres de journaux |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Journaux Caddy, compteurs, redémarrages, rotation et rapports du terminal |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | Commandes, opérations, menus, renouvellement du jeton et langues |
| [web](../../web), [locales](../../locales) | Panneau, calculateur et dix langues |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | Unités systemd, installation et compilation pour deux architectures |
| [Tests](../../tests), [mesures](../benchmarks.md) | Installation sur Ubuntu, mises à niveau, navigateurs, terminal, routage et capacité |

**Utilisez uniquement des machines virtuelles jetables.** `tests/ubuntu.py` modifie les sites et redémarre des services. `tests/cli_ubuntu.py` et `tests/rotate_live.py` renouvellent le jeton. `tests/upgrade.py` installe des mises à niveau. `tests/capacity.py` crée de nombreux sites. `tests/monitor_guest.py` et `tests/rotation_guest.py` produisent un trafic contrôlé et redémarrent le panneau. `tests/tunnel.py` peut publier des sites et effectuer des tests. Définissez `SITEPILOT_DISPOSABLE=yes` uniquement dans un environnement vide et jetable. N’exécutez jamais ces tests en production.

L’[exemple de configuration manuelle](../../examples/i18n/README.fr.md) illustre le routage de Caddy. Évitez de lancer un second Caddy sur les mêmes ports sur un serveur SitePilot.
