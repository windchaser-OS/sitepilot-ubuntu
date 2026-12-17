# Héberger plusieurs domaines sur un serveur

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · **Français** · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

← [Retour au README de SitePilot](../../docs/i18n/README.fr.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> Cet exemple configure manuellement Caddy sur un serveur neuf. Si SitePilot est déjà installé, ajoutez les sites depuis le panneau ou le terminal pour éviter que deux services Caddy se disputent les ports 80/443.

Cet exemple concerne des sites que vous gérez vous-même. Il suppose Ubuntu ou Debian, systemd, une IPv4 publique fixe et Caddy recevant directement les requêtes publiques. Si aaPanel, 1Panel, Nginx ou Apache occupe déjà 80/443, ajoutez les domaines à cette entrée. Les étapes d’installation concernent un serveur neuf.

## 1. Planifier les domaines et le DNS

| Domaine | Zone DNS et hôte | Traitement |
|---|---|---|
| example.com | example.com · `@` | Servir le site principal depuis son répertoire statique |
| www.example.com | example.com · `www` | Redirection permanente 308 vers le site principal, avec chemin et paramètres |
| example.org | example.org · `@` | Servir un deuxième site indépendant |
| api.example.com | example.com · `api` | Transmettre au port local 3001 |

Ajoutez un enregistrement A pour chaque nom chez votre fournisseur DNS, tous avec la même IPv4 publique réelle. Certains panneaux utilisent un hôte vide pour la racine. Ajoutez AAAA uniquement pour une IPv6 joignable. Avant une migration, notez les anciennes valeurs et le TTL. Basculez une fois le nouveau site prêt. Commencez avec une résolution DNS directe.

Autorisez les ports TCP publics 80 et 443 dans le groupe de sécurité et le pare-feu du serveur. Préservez l’accès SSH et limitez ses sources. Faites écouter le backend sur `127.0.0.1:3001`. Gardez les bases de données et interfaces d’administration privées. Avec Docker, publiez `127.0.0.1:3001:8080` sur l’hôte si l’application écoute sur `0.0.0.0:8080` dans le conteneur.

## 2. Préparer les fichiers

Suivez le [guide officiel d’installation de Caddy](https://caddyserver.com/docs/install#debian-ubuntu-raspbian) pour installer Caddy 2 avec son service systemd. Extrayez l’exemple sur le serveur ou placez-vous dans le répertoire `examples` du dépôt. Exécutez les commandes à côté de `Caddyfile` et de `sites`. Vérifiez d’abord les ports occupés.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

Remplacez les domaines, cibles de redirection et répertoires d’exemple dans `sites`. Vous pouvez aussi renommer les fichiers. Retirez la configuration de l’API sans backend et le bloc www s’il est inutile. Pour afficher le même contenu sans changer l’adresse, placez les noms séparés par une virgule et une espace en tête d’un seul bloc. Supprimez les doublons. Testez avec 302 avant de passer à 308 pour éviter de mémoriser une mauvaise cible.

Remplacez aussi les domaines dans les commandes. Dans chaque répertoire `public`, envoyez uniquement le résultat public de la compilation, par exemple le contenu de `dist`. Placez `index.html` directement dedans. Excluez `.env`, les dépôts sources, les sauvegardes et les liens symboliques sortants. Le compte Caddy doit seulement pouvoir traverser les répertoires et lire les fichiers.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# Vérification après envoi
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Pour le routage côté client avec Vue ou React, ajoutez `try_files {path} /index.html` avant `file_server` dans le bloc voulu. Conservez les réponses 404 habituelles pour le HTML simple. L’API et le site principal ont des origines distinctes. Pour les appels du navigateur, autorisez l’origine précise du site dans le backend selon les besoins.

## 3. Premier chargement

Le fichier principal importe `sites/*.caddy` par chemin relatif. Réservez ces commandes à une installation neuve. Elles sauvegardent la configuration par défaut et ne rechargent qu’après validation. Avec un Caddy existant, intégrez la ligne `import`, préservez les blocs en place et vérifiez les doublons de domaines.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy demande et renouvelle les certificats des domaines éligibles et redirige HTTP vers HTTPS. L’émission dépend du DNS, de la connectivité et d’un stockage persistant accessible en écriture. Une validation réussie confirme seulement que la configuration peut être chargée. En cas d’échec, restaurez la sauvegarde ou corrigez les fichiers avant de recharger. Évitez de redémarrer avec une configuration invalide.

## 4. Vérifier depuis l’extérieur

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

Contrôlez la redirection HTTP vers HTTPS, la cible www `https://example.com/a?q=9`, les deux accueils et le résultat de l’API. Remplacez `/health` par un chemin existant. Pour 502, lancez d’abord `curl -i http://127.0.0.1:3001/health` sur le serveur. Pour 403, vérifiez les droits. Pour les certificats, contrôlez A, AAAA, ports et journaux du service.

## 5. Gestion quotidienne

- Pour un site, ajoutez le DNS, un répertoire ou un port dédié et un fichier `.caddy`. Avant toute modification, sauvegardez les originaux hors de `sites`, validez et rechargez selon la section 3, puis testez anciens et nouveaux sites. Modifier seulement les fichiers web ne nécessite aucun rechargement.
- Pour revenir en arrière, restaurez la configuration ou retirez le fichier ajouté, validez et rechargez. Conservez séparément la version précédente du site. Pour fermer un site, retirez le DNS, attendez l’expiration des caches puis retirez le site.
- Consultez `sudo journalctl -u caddy -f` et distinguez les sites par le nom d’hôte demandé. Gardez les secrets hors des URL. Surveillez HTTPS, codes et mots-clés de chaque domaine, ainsi que le disque et la mémoire.
- Prévoyez pour chaque site dynamique un compte système ou un conteneur, des identifiants de base de données et des quotas distincts. Les répertoires séparés facilitent la gestion mais le processus partagé lit plusieurs sites. Utilisez des VM séparées pour les clients sans confiance mutuelle.
- Sauvegardez chaque jour hors du serveur, sous forme chiffrée, `/etc/caddy`, les fichiers des sites, les envois, des exports cohérents des bases et le répertoire des données Caddy. Le chemin officiel par défaut sous systemd `/var/lib/caddy/.local/share/caddy` contient des clés privées. Testez régulièrement la restauration. Une panne affecte tous les sites.

Voir [HTTPS automatique](https://caddyserver.com/docs/automatic-https) · [Gestion du service](https://caddyserver.com/docs/running) · [Import de configuration](https://caddyserver.com/docs/caddyfile/directives/import) · [Fichiers statiques](https://caddyserver.com/docs/caddyfile/directives/file_server) · [Proxy inverse](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
