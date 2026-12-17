# Mehrere Domains auf einem Server betreiben

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · **Deutsch** · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

← [Zurück zum SitePilot-README](../../docs/i18n/README.de.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> Dieses Beispiel richtet Caddy manuell auf einem neuen Server ein. Ist SitePilot bereits installiert, legen Sie Websites über die Oberfläche oder das Terminal an, damit nicht zwei Caddy-Dienste die Ports 80/443 beanspruchen.

Das Beispiel ist für selbst verwaltete Websites gedacht. Es setzt Ubuntu oder Debian, systemd, eine feste öffentliche IPv4-Adresse und Caddy als direkten Empfänger öffentlicher Anfragen voraus. Belegt aaPanel, 1Panel, Nginx oder Apache bereits 80/443, ergänzen Sie die Domains dort. Die Installationsschritte gelten für einen neuen Server.

## 1. Domains und DNS planen

| Domain | DNS-Zone und Host | Verhalten |
|---|---|---|
| example.com | example.com · `@` | Hauptwebsite aus dem statischen Verzeichnis ausliefern |
| www.example.com | example.com · `www` | Mit 308 dauerhaft zur Hauptwebsite weiterleiten, Pfad und Parameter behalten |
| example.org | example.org · `@` | Zweite eigenständige Website ausliefern |
| api.example.com | example.com · `api` | An den lokalen Port 3001 weiterleiten |

Richten Sie bei Ihrem DNS-Anbieter für jeden Namen einen A-Eintrag mit derselben echten öffentlichen IPv4-Adresse ein. Manche Oberflächen nutzen für die Zonenwurzel ein leeres Hostfeld. AAAA nur für erreichbares IPv6 hinzufügen. Notieren Sie vor einer Migration alte Werte und TTL. Schalten Sie erst um, wenn die neue Website bereitsteht. Testen Sie zunächst mit direkter DNS-Auflösung.

Erlauben Sie öffentliche Zugriffe auf TCP 80 und 443 in der Cloud-Sicherheitsgruppe und der lokalen Firewall. Bewahren Sie den SSH-Zugang und beschränken Sie die Quellen. Binden Sie das Backend an `127.0.0.1:3001`. Halten Sie Datenbanken und Verwaltungszugänge privat. Unter Docker verwenden Sie auf dem Host `127.0.0.1:3001:8080`, falls die Anwendung im Container auf `0.0.0.0:8080` lauscht.

## 2. Dateien vorbereiten

Installieren Sie Caddy 2 mit systemd-Dienst nach der [offiziellen Caddy-Anleitung](https://caddyserver.com/docs/install#debian-ubuntu-raspbian). Entpacken Sie das Beispiel auf dem Server oder wechseln Sie im Repository nach `examples`. Führen Sie die Befehle dort aus, wo `Caddyfile` und `sites` liegen. Prüfen Sie zuerst die Ports.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

Ersetzen Sie in `sites` Beispieldomains, Weiterleitungsziele und Verzeichnisse. Sie können die Dateien ebenfalls umbenennen. Entfernen Sie ohne Backend die API-Konfiguration und bei Bedarf den ungenutzten www-Block. Für identische Inhalte bei unveränderter Adresszeile schreiben Sie die Namen durch Komma und Leerzeichen getrennt an den Anfang eines Blocks. Entfernen Sie doppelte Definitionen. Testen Sie vor der dauerhaften Weiterleitung mit 308 zunächst 302, damit kein falsches Ziel lange im Cache bleibt.

Ändern Sie auch die Domains der Befehle. Laden Sie in jedes Verzeichnis `public` nur die öffentlichen Build-Ergebnisse wie den Inhalt von `dist`. Legen Sie `index.html` direkt darin ab. Lassen Sie `.env`, Quelltext-Repositories, Sicherungen und nach außen führende Symlinks weg. Das Caddy-Konto muss nur die Verzeichnisse durchqueren und Dateien lesen können.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# Nach dem Hochladen prüfen
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Für clientseitiges Routing mit Vue oder React fügen Sie im passenden Block vor `file_server` die Zeile `try_files {path} /index.html` ein. Behalten Sie für einfache statische Websites normale 404-Antworten bei. API und Hauptwebsite haben unterschiedliche Ursprünge. Erlauben Sie bei Browseraufrufen im Backend gezielt den Ursprung der Hauptwebsite.

## 3. Erstes Laden

Die Hauptkonfiguration importiert `sites/*.caddy` über einen relativen Pfad. Verwenden Sie diese Befehle nur bei einer Neuinstallation. Sie sichern die Standardkonfiguration und laden erst nach erfolgreicher Prüfung neu. Bei vorhandenem Caddy ergänzen Sie die Zeile `import`, erhalten die bisherigen Blöcke und prüfen auf doppelte Domains.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy beantragt und erneuert Zertifikate geeigneter Domains und leitet HTTP auf HTTPS um. Dafür sind korrektes DNS, Erreichbarkeit und beschreibbarer dauerhafter Speicher nötig. Die Prüfung bestätigt lediglich, dass die Konfiguration geladen werden kann. Bei einem Fehler stellen Sie vor dem Neuladen die Sicherung wieder her oder korrigieren Sie die Dateien. Vermeiden Sie einen Neustart mit ungültiger Konfiguration.

## 4. Von außen testen

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

Prüfen Sie die HTTP-Weiterleitung auf HTTPS, das www-Ziel `https://example.com/a?q=9`, beide Startseiten und die API-Antwort. Ersetzen Sie `/health` durch einen vorhandenen Endpunkt. Bei 502 zuerst `curl -i http://127.0.0.1:3001/health` auf dem Server ausführen. Bei 403 die Verzeichnisrechte prüfen. Bei Zertifikatsproblemen A, AAAA, Ports und Dienstprotokolle prüfen.

## 5. Laufender Betrieb

- Ergänzen Sie für neue Websites DNS, Verzeichnis oder eigenen Anwendungsport und eine `.caddy`-Datei. Sichern Sie Originale vor Änderungen außerhalb von `sites`. Prüfen und laden Sie wie in Abschnitt 3 neu und testen Sie bestehende und neue Websites. Bei reinen Dateiänderungen ist kein Neuladen nötig.
- Zur Rückkehr stellen Sie die Konfiguration wieder her oder nehmen die neue Datei heraus. Prüfen und laden Sie erneut. Bewahren Sie die vorherige Webversion separat auf. Beim Abschalten erst DNS entfernen, Ablauf der Caches abwarten und dann die Website entfernen.
- Lesen Sie die Protokolle mit `sudo journalctl -u caddy -f` und unterscheiden Sie Websites am angefragten Host. Halten Sie Geheimnisse aus URLs heraus. Überwachen Sie HTTPS, Statuscodes und Schlüsselwörter je Domain sowie Festplatte und Arbeitsspeicher.
- Verwenden Sie je dynamischer Website ein eigenes Konto oder einen Container sowie eigene Datenbankzugänge und Ressourcengrenzen. Getrennte statische Verzeichnisse helfen bei der Verwaltung. Der gemeinsame Prozess kann weiterhin mehrere Websites lesen. Trennen Sie einander nicht vertrauende Kunden durch eigene VMs.
- Sichern Sie täglich verschlüsselt auf einem anderen Rechner `/etc/caddy`, Website-Dateien, Uploads, konsistente Datenbankexporte und das Caddy-Datenverzeichnis. Der offizielle systemd-Standardpfad `/var/lib/caddy/.local/share/caddy` enthält private Schlüssel. Üben Sie regelmäßig die Wiederherstellung. Ein Serverausfall betrifft alle Websites.

Siehe [Automatisches HTTPS](https://caddyserver.com/docs/automatic-https) · [Dienstverwaltung](https://caddyserver.com/docs/running) · [Konfiguration importieren](https://caddyserver.com/docs/caddyfile/directives/import) · [Statische Dateien](https://caddyserver.com/docs/caddyfile/directives/file_server) · [Reverse-Proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
