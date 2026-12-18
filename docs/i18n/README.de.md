# SitePilot · Mehrere Domains auf Ubuntu verwalten

[简体中文](../../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · **Deutsch** · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

**Mehrere Websites auf einem Ubuntu-Server mit einer einzigen öffentlichen IPv4-Adresse betreiben.** Geben Sie im Browser eine Domain ein, laden Sie eine HTML-Datei oder ein ZIP-Archiv hoch oder wählen Sie eine lokale Anwendung. SitePilot erstellt, prüft und lädt die Caddy-Konfiguration. Das Verwaltungsfenster lauscht nur an der Loopback-Adresse. Für den Fernzugriff nutzen Sie einen SSH-Tunnel oder das nummerierte Terminalmenü.

**1.4.1 · Vorschau** · [Oberfläche offline ausprobieren](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [Kapazitätsrechner herunterladen](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [Pakete und Offline-Handbuch](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [Commit-Verlauf](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

Wählen Sie auf der GitHub-Dateiseite **Download raw file** und öffnen Sie die HTML-Datei im Browser. Die Offline-Demo liest die Größe der ausgewählten Dateien und simuliert Serverressourcen, Websites und Prüfungen. Die Dateien bleiben auf Ihrem Gerät. Laden Sie die Seite neu, um die Demo zurückzusetzen. Für echte Sicherungen melden Sie sich am Ubuntu-Server an. Ein Windows-Startprogramm ist nicht erforderlich. Die Bildschirmfotos und das mitgelieferte Handbuch sind auf Chinesisch. Die Sprache von Oberfläche und Befehlszeile lässt sich ändern.

**Im Alltag.** Prüfen Sie vor der Veröffentlichung die Größe der Website und einzelner Seiten sowie die verbleibende Kapazität. Mit **Aktualisieren** ersetzen Sie die Startseite oder eine andere Seite und behalten alle übrigen Dateien. Unter **Wartung** sehen Sie CPU, Arbeitsspeicher, Festplatte, Datenraten, Seitenaufrufe, Transfervolumen und Zugriffsprotokolle. Sie können Websites prüfen, beide Versionen herunterladen, die letzte Änderung zurücknehmen, Websites aktivieren oder deaktivieren und Routen prüfen und neu laden.

## Welche Serverausstattung ist sinnvoll?

**Zählen Sie eigenständige Websites und schätzen Sie dann Seitengröße und Datenverkehr.** Liefern `example.com` und `www.example.com` dieselben Dateien aus, zählen Sie den Speicher einmal und den Verkehr beider Namen. `/about` und `/posts/1` sind Pfade innerhalb einer Website.

Diese **Richtwerte** gelten für wenig genutzte statische Websites mit 100 Aufrufen pro Website und Tag sowie 30 Tagen im Monat. Die Rechnung verwendet jeweils die höchste angegebene Anzahl an Websites. Der Spitzenwert umfasst alle Seitenabrufe pro Sekunde. Die Empfehlungen für Speicherplatz und Bandbreite enthalten 30 % Reserve.

| Websites | CPU / RAM | Je eine entpackte Version | Daten pro Seitenaufruf | Gesamtspitze | Plattenplatz | Ausgehend in 30 Tagen | Upload empfohlen |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 Seite/s | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 Seiten/s | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 Seiten/s | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 Seiten/s | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **Kleine Installationen.** Für ein minimales Ubuntu-Cloud-Image mit wenigen einfachen Websites kann 1 GiB reichen. Für eine Neuinstallation mit Platz für Updates und Hintergrunddienste empfehlen wir mindestens 2 GiB. Prüfen Sie die [Ubuntu-Systemanforderungen](https://ubuntu.com/server/docs/reference/installation/system-requirements/). Die Werte für CPU und RAM dienen der Planung. Durchsatz und Antwortzeiten hängen von der Last ab.
- **Reverse-Proxys.** Addieren Sie zum Frontend der Tabelle den Spitzenbedarf der Anwendungen, Caches und Datenbanken an CPU, Arbeitsspeicher und dauerhaftem Speicher. Eine Anwendung für zehn Domains zählt einmal, zehn eigenständige Anwendungen zählen einzeln. Benötigen die Anwendungen 2 GiB und das Frontend 2 GiB, planen Sie 4 GiB ein.
- **Grenzen.** Bis zu 200 Websites einschließlich deaktivierter Einträge, 1–20 Domains je Website, 32 MiB je Upload, entpackt höchstens 100 MiB und 3000 ZIP-Einträge. Bilder und Videos lassen sich oft kaum komprimieren. Für große Websites kommen ein Reverse-Proxy oder externer Objektspeicher infrage.
- **Tests.** Auf getrennten Ubuntu-VMs wurden 200 statische Websites und 200 Proxy-Routen zu einer Anwendung auf korrekte Inhalte geprüft. Beide Systeme lehnten die 201. Website ab. In einem weiteren Test waren 20 Domains an eine Website gebunden. Siehe [Messungen und Rohdaten](../benchmarks.md). 4000 Domains mit aktiven öffentlichen Zertifikaten wurden nicht getestet.

## Upload-Größe und freie Kapazität prüfen

1. **Oberfläche öffnen.** Die Übersicht zeigt die geschätzte Anzahl weiterer statischer Websites, die Referenzgröße, den begrenzenden Faktor, freien Plattenplatz, verfügbaren Arbeitsspeicher und CPU-Kerne. Grundlage ist die mittlere Größe der aktuellen statischen Versionen. Gibt es noch keine, dienen 10 MiB als Beispiel.
2. **HTML oder ZIP wählen.** Die blaue Vorschau schätzt anhand aktueller Daten der angemeldeten Sitzung, wie viele weitere Websites dieser Größe nach der Veröffentlichung Platz hätten. Die Datei bleibt vorerst lokal. Updates belegen keinen zusätzlichen Platz in der Liste. Klappen Sie **Seitengrößen** auf, um die Größe jeder HTML-Datei in Byte zu sehen. Die ZIP-Vorschau nutzt die Verzeichniseinträge. Beim Veröffentlichen prüft der Server die Dateien und misst die tatsächliche Größe.
3. **Nach der Veröffentlichung** klicken Sie in der Liste auf die blaue Größenangabe. Sie sehen beide Versionen, HTML-Größen und Seitensummen einschließlich erkannter lokaler Ressourcen. Unter **Kapazitätsdetails** vergleichen Sie die Grenzen. Die Anzeige aktualisiert sich bei sichtbarem Tab etwa jede Minute, bei der Rückkehr zum Tab und nach Aktionen. **Liste aktualisieren** aktualisiert sie sofort.

![Lokale Vorschau einer Website mit zwei Seiten und Schätzung der verbleibenden Kapazität](../size-upload.png)

**Gemeinsam genutzte Dateien.** Eine 2 MiB große Testwebsite enthält zwei HTML-Seiten mit nur 2 KiB und 1 KiB. Beide verweisen auf dasselbe Bild von 1 MiB. Rechnen Sie bei beiden Seiten mit der möglichen Übertragung. Der Server speichert das Bild nur einmal. Die Summe beider Seitengrößen würde deshalb den Speicherbedarf überschätzen.

![HTML-Größe und Gesamtgröße inklusive erkannter lokaler Ressourcen](../size-pages.png)

SitePilot verfolgt lokale Verweise auf übliche Bilder, Skripte, Stylesheets und Schriften je Seite einmal. Skripte werden nicht ausgeführt, externe URLs nicht abgerufen. Die Analyse verarbeitet bis zu 2 MiB je HTML- oder CSS-Datei und 8 MiB je Detailabfrage. Anzahl und Verfolgung der Verweise sind begrenzt. Ein Hinweis kennzeichnet mögliche Unterschätzungen. Die reine HTML-Größe bleibt messbar. Externe Ressourcen, dynamische Anfragen, Caches, Komprimierung und Videowiedergabe beeinflussen den tatsächlichen Datenverkehr.

### Wie die Zahl weiterer Websites berechnet wird

Ausschlaggebend ist der kleinste Schätzwert aller Grenzen. Auf unserer Ubuntu-VM hatten vier Websites mit 1, 10, 50 und 99 MiB eine mittlere Größe von 40 MiB. Bei etwa 5.86 GiB freiem Plattenplatz ergab das **60 weitere vergleichbare statische Websites**. Nach Auswahl einer Website mit 99 MiB zeigte die Vorschau **nach der Veröffentlichung noch 23 weitere dieser Größe**. Siehe [Testdaten und Bildschirmfotos](../benchmarks.md).

| Ressource | Regel für geringe Zugriffszahlen |
|---|---|
| Website-Plätze | 200 abzüglich aller vorhandenen Websites einschließlich deaktivierter und weitergeleiteter Websites. Aliasse teilen sich einen Platz |
| CPU | Unter 1 Kern die Kernzahl mit 50 multiplizieren und abrunden. Von 1 bis unter 2 Kernen gelten 50 Websites, ab 2 Kernen 200. Vorhandene Websites abziehen |
| RAM | Für 1, 2 und 4 GiB gelten 10, 100 und 200 Websites mit etwa 10 % Toleranz für Systemreserven. Unter der ersten Stufe vorerst keine weiteren Websites anlegen. Vorhandene Websites abziehen und verfügbaren RAM prüfen. Den größeren Betrag aus 15 % des gesamten RAM und 256 MiB zurückhalten. Je neuer statischer Website 4 MiB ansetzen |
| Festplatte | Den größeren Wert aus 15 % der Gesamtkapazität und 512 MiB sowie weitere 64 MiB für temporäre Dateien reservieren. Vorhandene Dateien sind beim freien Platz bereits berücksichtigt. Zweitversionen bestehender Websites und ein Update der größten Website einplanen. Pro neuer Website zwei Versionen einschließlich Verzeichnissen ansetzen. Dateien und Verzeichnisse auf ganze Dateisystemblöcke aufrunden |
| Inodes | Sofern verfügbar, 5 % reservieren, dann Dateien und Verzeichnisse für Zweitversionen, ein vollständiges Update und je zwei Versionen neuer Websites einplanen |

Unter Ubuntu liest SitePilot [verfügbare Blöcke und Inodes](https://man7.org/linux/man-pages/man2/statfs.2.html) des Website-Dateisystems, den [Systemspeicher](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html) und die für den Prozess verfügbare CPU-Leistung aus. Sichtbare übergeordnete Grenzen von [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html) fließen ein. Fehlen wesentliche Daten, entfällt die Schätzung. Nach einem Upgrade werden vorhandene Websites automatisch vermessen.

![Kapazität nach Ressourcen vergleichen](../size-server.png)

**Bei einer Schätzung von null** prüfen Sie den Engpass, bevor Sie Speicher freigeben, Ressourcen erweitern oder die Last senken. Die Empfehlung schaltet keine Websites ab. Die Softwaregrenze liegt bei 200 Websites. Prüfen Sie Lastspitzen, Zertifikate, Datenbanken und Anwendungen gesondert. Nutzen Sie vor dem Serverkauf den folgenden Rechner.

### Server anhand eigener Seiten dimensionieren

Öffnen Sie **Kapazität** oder laden Sie den separaten Rechner herunter. Bilden Sie für jeden Website-Typ eine Gruppe. Laden Sie typische Seiten bei geöffnetem Netzwerk-Tab der Browser-Entwicklertools. Berücksichtigen Sie HTML, Bilder, Schriften, Skripte und API-Antworten. Messen Sie Erst- und Folgeaufrufe getrennt und gewichten Sie diese nach dem erwarteten Anteil. Mit CDN verwenden Sie die Berichte zum Ursprungsserver. Planen Sie Streams, Downloads und dauerhafte Verbindungen separat.

| Schätzung | Berechnung |
|---|---|
| Ausgehend in 30 Tagen (GiB) | `Websites × tägliche Aufrufe pro Website × MiB pro Seite` über alle Gruppen summieren, dann mit 30 ÷ 1024 multiplizieren |
| Upload-Empfehlung (Mbps) | `Spitzenwert der Gruppe in Seiten/s × MiB pro Seite` summieren, dann mit 8.388608 × 1.3 multiplizieren. Geht von gleichzeitigen Spitzen aus |
| Zwei statische Versionen (MiB) | `Websites × entpackte MiB pro Version` summieren, dann mit 2 multiplizieren. Die erste Veröffentlichung belegt eine Version |
| Plattenplatz (GiB) | `(System und sonstige Dateien in GiB + (zwei Versionen in MiB + größte Website in MiB + 64 MiB) ÷ 1024) × 1.3` aufrunden |

Passen Sie die beispielhaften 20 GiB für System, Protokolle, Sicherungen und verbliebene Dateien gelöschter Websites an. Bei der Veröffentlichung entsteht ein neues Verzeichnis. Die älteste Version wird erst nach Erfolg entfernt. Für das größte Update und 64 MiB temporäre Daten muss daher Platz bleiben. Bei vielen kleinen Dateien auch Blöcke und Inodes prüfen. 1 MiB = 1.048.576 Byte, 1 GiB = 1024 MiB. Mbps ist dezimal.

**Für 10 Websites** mit je 100 täglichen Aufrufen und 2 MiB je Aufruf fallen in 30 Tagen rund 58.59 GiB an. Bei einem gemeinsamen Spitzenwert von 3 Seiten/s empfehlen sich 65.43 Mbps Upload. Bei 0.25 MiB je Aufruf sinkt der Bedarf bei gleicher Nutzung auf etwa 7.32 GiB im Monat und 8.18 Mbps.

![Gruppen unterschiedlich großer Websites im Rechner](../capacity.png)

## Funktionen

![SitePilot auf Ubuntu über einen SSH-Tunnel](../dashboard.png)

| Einsatz | Aufgabe von SitePilot | Voraussetzung |
|---|---|---|
| Statische Websites | Entpackt Dateien, ordnet Domains zu, behält die vorige Version und unterstützt SPA-Fallback | Öffentliches HTML oder ZIP mit fertigen Dateien |
| Reverse-Proxy | Erkennt erlaubte lokale Ports und erstellt nach Bestätigung Proxy-Regeln | Laufende HTTP-Anwendung |
| Öffentliches HTTPS | Caddy beantragt und erneuert für geeignete Domains Zertifikate und leitet HTTP um | Korrektes DNS und erreichbare Ports |
| Betrieb | Prüfungen, Seiten- und Website-Updates, Downloads beider Versionen, Rückkehr zur Vorversion, Aktivieren, Deaktivieren, Neuladen und Kapazitätsschätzung | Administrationstoken. SSH und sudo für Tokenwechsel und Systemwartung |
| Überwachung und Protokolle | Misst alle 3 Sekunden. Fasst Aliasse zusammen und zählt Anfragen, Aufrufe, Fehler und HTTP-Nutzdaten in beide Richtungen | Kein Tracking-Skript erforderlich. Für Prozentwerte die Bandbreiten des Anbieters eingeben |
| Fernverwaltung | Oberfläche und Befehlszeile nutzen dieselbe lokale API auf `127.0.0.1:9180` | SSH-Konto und Server mit erlaubter lokaler Weiterleitung |

Für einen einzelnen Administrator ausgelegt. Wer das Token hat, kann alle Websites verwalten. Alle Websites nutzen ein gemeinsames Dienstkonto. Mandantentrennung, Domainregistrierung, DNS-Hosting, Datenbanken, Anwendungsüberwachung, verteilte Lastverteilung und Hochverfügbarkeit sind nicht enthalten. Cloud-Firewall, DNS-Einträge und die Migration vorhandener Webdienste bleiben in Ihrer Hand.

Wählen Sie eine helle oder dunkle Ansicht im macOS-Stil oder die Systemeinstellung. Über den Globus rechts oben am Anmeldebildschirm oder in der Seitenleiste wechseln Sie die Sprache. Der Browser merkt sich die Auswahl. Auf dem Smartphone werden Werkzeuge als Symbole angezeigt.

![Dunkle Ansicht](../dark.png)

## Wie eine IPv4-Adresse verschiedene Websites bedient

Angenommen, Sie haben zwei statische Websites und eine Anwendung. Alle vier A-Einträge nutzen dieselbe öffentliche IPv4-Adresse. Ersetzen Sie die Beispieladresse `203.0.113.10` durch die erreichbare öffentliche IP Ihres Servers.

| DNS-Zone | Host | Wert des A-Eintrags | Domain in SitePilot | Ziel |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | Statische Website A |
| example.com | www | 203.0.113.10 | www.example.com | Alias von Website A |
| example.org | @ | 203.0.113.10 | example.org | Eigene Website B |
| example.com | api | 203.0.113.10 | api.example.com | Weiterleitung an `127.0.0.1:3001` |

~~~text
Browser des Besuchers
    │  ① DNS liefert für alle Namen dieselbe IPv4-Adresse
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② TLS wählt das Zertifikat per SNI
                                   │  ③ Zuordnung anhand des Hostnamens
                                   ├── example.com / www.example.com  →  Website A
                                   ├── example.org                    →  Website B
                                   └── api.example.com                →  Lokale Anwendung auf Port 3001

Admin-Browser → lokal 127.0.0.1:19180
    │  verschlüsselter SSH-Tunnel
    ▼
Server 127.0.0.1:9180 → SitePilot ── prüfen und neu laden ──▶ Caddy
~~~

1. **DNS ermittelt die Adresse.** Mehrere [A-Einträge im DNS](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) können auf dieselbe IPv4-Adresse verweisen. In den A-Eintrag gehört nur die IP-Adresse. URL und Protokoll bestimmen Pfad und Port.
2. **HTTPS wählt ein Zertifikat.** Beim TLS-Handshake nennt der Browser gewöhnlich per [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3) den Hostnamen. Caddy wählt ein passendes Zertifikat und der Client prüft es.
3. **HTTP bestimmt die Website.** Für `https://example.org/posts/1` sendet HTTP/1.1 meist `Host: example.org`. HTTP/2 und HTTP/3 können [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2) verwenden. [Caddy gleicht den Hostnamen ab](https://caddyserver.com/docs/caddyfile/concepts) und sucht die Ressource unter Website B. Ein direkter IP-Aufruf passt möglicherweise zu keiner Website.
4. **Der Proxy erreicht die Anwendung.** Bei `api.example.com/orders?id=7` ruft Caddy intern `http://127.0.0.1:3001/orders?id=7` auf und liefert die Antwort zurück. Die öffentliche Domain bleibt in der Adresszeile. Das Backend kann ausschließlich an der Loopback-Adresse lauschen. Siehe [Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).
5. **Die Verwaltung läuft gesondert.** Das Schließen des SSH-Tunnels lässt veröffentlichte Websites weiterlaufen. Allein der Verwaltungstunnel macht den Server nicht öffentlich erreichbar.

### Was bei der Veröffentlichung passiert

Beide Clients senden Änderungen an die lokale API. Diese prüft Token, Konfigurationsstand, Eindeutigkeit der Domains und Dateigrenzen. Sie legt Dateien in einem neuen Verzeichnis ab, erstellt ein vorläufiges Caddyfile und führt `caddy validate` und danach `caddy reload` über einen lokalen Unix-Socket aus. Bei Erfolg ersetzt sie die Konfiguration und behält die bisherigen Dateien. Bei einem Fehler versucht sie, den vorigen Stand wiederherzustellen, und zeigt eine Meldung an. Veraltete Änderungen werden abgewiesen. Aktualisieren, prüfen und erneut absenden.

Dieses Beispiel zeigt die Zuordnung. SitePilot verwaltet die tatsächlichen Verzeichnisse über Website- und Versionskennungen.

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

## Installation für den Serverbetrieb

Zum Ausprobieren ohne Installation laden Sie [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) herunter und öffnen die Datei. Die folgenden Schritte aktivieren systemd-Dienste. Sichern Sie zuerst vorhandene Websites und planen Sie die Portbelegung.

### 1. Architektur und Ports auf Ubuntu prüfen

Empfohlen wird Ubuntu Server 24.04 LTS mit systemd und sudo-Rechten. Pakete stehen für amd64 und arm64 bereit. Die Kapazitätsmessungen stammen von amd64. Führen Sie die Befehle der Reihe nach aus.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

Erwarten Sie `amd64` oder `arm64` und dann `systemd`. Sind alle drei Ports frei, zeigt der letzte Befehl nur die Kopfzeile an. Prüfen Sie vor Änderungen, ob Nginx, Apache oder andere Prozesse 80, 443 oder 9180 belegen. SitePilot nutzt einen eigenen Caddy-Dienst und übernimmt keine vorhandene Konfiguration.

### Über das APT-Repository installieren (empfohlen)

Führen Sie die Befehle unter Ubuntu aus. Fehlt curl, installieren Sie es zuerst mit `sudo apt update && sudo apt install ca-certificates curl`. Die Befehle prüfen die Quelldatei und beschränken den Schlüssel auf dieses Repository. APT wählt und prüft das Paket für Ihre Architektur. Brechen Sie bei einem Prüfsummen- oder Signaturfehler ab.

Für einen reinen Download ins aktuelle Verzeichnis ersetzen Sie `sudo apt install sitepilot` und alle folgenden Zeilen in diesem Block durch `apt download sitepilot`.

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

Nach erfolgreicher Prüfung gehen Sie zu Schritt 4 und speichern das erste Token. Das Repository muss nur einmal eingerichtet werden. Ist GitHub vom Server aus nicht erreichbar, folgen Sie den Schritten 2 und 3.

### 2. Paket herunterladen und kopieren

Öffnen Sie [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1), wählen Sie die Datei und klicken Sie auf **Download raw file**.

| Datei | Verwendung |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Server mit Intel- oder AMD-Prozessor (x86-64) |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | 64-Bit-ARM-Server |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | SHA-256-Prüfsummen der Downloads |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | Offline-Anleitungen und Beispiele in zehn Sprachen |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | Chinesisches Offline-Handbuch mit Inhaltsverzeichnis, Befehlen und Bildschirmfotos |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | Lokale Browser-Demo ohne Servertoken |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | Separater Rechner für Ressourcen und Bandbreite |

Öffnen Sie PowerShell oder ein Terminal **im Downloadordner Ihres Computers**. Ersetzen Sie `USER`, `SERVER` und `22` durch SSH-Benutzername, Serveradresse und Port. Für ARM ersetzen Sie `amd64` durch `arm64`. Befinden sich die Dateien bereits auf dem Server, entfällt das Kopieren. Vergleichen Sie beim ersten Verbindungsaufbau den SSH-Host-Fingerabdruck mit den Angaben des Anbieters.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

Bei `scp` steht ein großes `-P` vor dem Port, bei `ssh` ein kleines `-p`. Nach der Übertragung sollten Sie 100 % sehen. Arbeiten Sie nach der Anmeldung im Ubuntu-Terminal weiter.

### 3. Paket prüfen und mit APT installieren

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

Angezeigt werden sollten der Dateiname und `OK`. Fehlt die Datei oder der Prüfsummeneintrag oder schlägt die Prüfung fehl, klären Sie zuerst Version und Downloadquelle. Führen Sie nach erfolgreicher Prüfung diese Befehle aus.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

Bei der Eingabe des sudo-Passworts bleibt das Terminal leer. Prüfen Sie vor der Bestätigung die vorgeschlagenen APT-Änderungen. Behalten Sie `./` bei, damit APT das lokale deb installiert und Abhängigkeiten auflöst. Sind diese verfügbar, können Sie die Aktualisierung des Paketindex überspringen. Der Betrieb erfordert weder Docker, Python, Node.js noch einen Desktop. Die Installation fügt keine fremde APT-Quelle hinzu. Das optionale Skript `setup.sh` im Quellbaum prüft Pakete in seinem Verzeichnis.

**Vier Prüfungen sollten erfolgreich sein** für systemd, Caddy, Verwaltungsdienst und Anmeldung an der Oberfläche. Solange es keine Websites gibt, kann Caddy 80/443 frei lassen. Prüfen Sie öffentliches DNS, Zertifikate und Anwendungen gesondert.

### 4. Erstanmeldung und Tokenwechsel

- Bei der Installation erzeugt `sitepilot keygen` aus der sicheren Zufallsquelle des Systems **48 Hexadezimalzeichen**. Beim ersten interaktiven Aufruf von `sudo sitepilot menu` sehen Sie das Token mit einem Hinweis zum Speichern. Legen Sie es sofort in einem Passwortmanager ab. Installationsprotokolle enthalten es nicht.
- Mit **11** oder `sudo sitepilot token` zeigen Sie das aktuelle Token an. Halten Sie es aus Nachrichten, Git, Links und Bildschirmfotos heraus. Interaktive Terminals erinnern ans Speichern. Die Ausgabeumleitung des ausdrücklichen Befehls `token` schreibt den reinen Wert.
- Wählen Sie **12** oder führen Sie `sudo sitepilot reset-token` aus. Bestätigen Sie mit `RESET` in Großbuchstaben. Jede andere Eingabe bricht ab. SitePilot erzeugt ein neues Token und startet den Verwaltungsdienst neu. Nach Erfolg verlieren alte Tokens ihre Gültigkeit. Browser verlangen bei der nächsten API-Anfrage eine neue Anmeldung. Caddy läuft weiter.
- **13** zeigt SSH-Hilfe, **14** speichert die Terminalsprache, **15** zeigt Kapazität und Größen, **16–18** dienen Seitenupdates, Sicherungsexport und Neuladen, **19–20** zeigen Messwerte und Zugriffe. **0** beendet das Menü. `sudo sitepilot` öffnet es ebenfalls.

## Über SSH vom eigenen Computer auf die Oberfläche zugreifen

**Öffnen Sie auf Ihrem Computer ein weiteres Terminal** und setzen Sie Ihren SSH-Benutzernamen, Host und Port ein. Führen Sie die Weiterleitung lokal außerhalb der SSH-Sitzung zum Server aus.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. Melden Sie sich an und lassen Sie das Fenster offen. Nach der Anmeldung ist eine leere Ausgabe normal.
2. Öffnen Sie [http://127.0.0.1:19180/](http://127.0.0.1:19180/) auf Ihrem Computer, fügen Sie das gespeicherte Token ein und wählen Sie **Anmelden**. Sobald Sie **Caddy verbunden** sehen, können Sie Websites anlegen.
3. Wählen Sie zum Schluss **Abmelden** und drücken Sie im Tunnelfenster `Ctrl+C`. Ist 19180 lokal belegt, verwenden Sie im Befehl und Browser einen anderen freien Port wie 19181. Der Serverport bleibt 9180.

Die [lokale Weiterleitung von OpenSSH](https://man.openbsd.org/ssh.1#L) bindet 19180 an die Loopback-Adresse Ihres Computers. Der lokale Browser nutzt HTTP. SSH verschlüsselt die Verbindung zwischen beiden Geräten. Der Server verbindet sich mit seiner eigenen Adresse 127.0.0.1:9180. Halten Sie Oberfläche und Caddy-Adminschnittstelle vom öffentlichen Internet fern. Ein Browser auf demselben Ubuntu-Rechner kann [Port 9180 vor Ort](http://127.0.0.1:9180/) direkt nutzen.

![Anmeldung und Sprachauswahl](../login.png)

## Von der ersten Seite zur automatischen Proxy-Konfiguration

### 1. Website ohne eigene Domain ausprobieren

Wählen Sie in der leeren Liste **Beispiel testen**. Behalten Sie `hello.test`, statische Dateien und reines HTTP bei und wählen Sie **Speichern**. Führen Sie auf Ubuntu den folgenden Befehl aus und achten Sie auf `SitePilot OK`.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

Installieren Sie curl bei Bedarf mit `sudo apt install curl`. `.test` ist für Tests reserviert. Browser brauchen meist eine lokale Namenszuordnung. Wer Port 80 erreicht und den passenden Host angibt, kann die Website auch ohne öffentlichen DNS-Eintrag sehen. Verwenden Sie nur öffentliche Inhalte.

![Editor mit mehreren Domains](../editor.png)

![Ubuntu liefert die erwartete Beispiel-Startseite](../check.png)

### 2. Eigene Dateien veröffentlichen

1. Wählen Sie für eine einzelne Seite `.html` oder `.htm`. Daraus wird `index.html`. Packen Sie bei größeren Websites die fertigen Dateien in ein ZIP mit der Startseite im Stammverzeichnis oder in einem einzigen gemeinsamen Oberordner. Lassen Sie Geheimnisse, Backend-Quelltext, `.env`, `.git` und `__MACOSX` weg.
2. Wählen Sie **Hochladen** und geben Sie eine Domain oder eine Stamm-URL wie `blog.test` oder `https://example.org/` ein. Lassen Sie Unterpfade, Abfrageparameter und Ports weg. Neue Domains ohne Schema verwenden standardmäßig HTTPS, außer `.test` mit HTTP. Ein ausdrückliches `http://` wählt unverschlüsselte Übertragung.
3. Ziehen Sie die Datei hinein und prüfen Sie Seitengröße und Kapazität. Wählen Sie **Veröffentlichen**. Bei einer vorhandenen Website erscheint **Aktualisieren**. Prüfen Sie den Umfang. Aliasse teilen dieselben Inhalte. Ein leeres Dateifeld beim Bearbeiten erhält die aktuellen Dateien.
4. Unter **Erweitert** oder **Ändern** können Sie mehrere Domainnamen ohne Schema durch Leerzeichen oder Kommas trennen, etwa `example.com, www.example.com`. Lassen Sie den SPA-Fallback bei einfachem HTML ausgeschaltet. Aktivieren Sie ihn für clientseitiges Routing in Vue oder React, damit auch tiefe Pfade beim Neuladen funktionieren.
5. Wählen Sie **Prüfen**. Bei einer statischen Website ruft der Server die Domain lokal auf und vergleicht Länge und SHA-256 der Startseite. Prüfen Sie Bilder, Skripte und Zertifikate separat von außen über die echte Domain.

![Upload-Ansicht](../quick.png)

![Lokale Prüfung einer statischen Website](../verified.png)

### 3. Reverse-Proxy automatisch konfigurieren

Starten Sie die HTTP-Anwendung auf diesem Server, etwa mit Node.js, Python oder Go. Veröffentlichen Sie bei Containern den Port an der Loopback-Adresse des Hosts. Prüfen Sie ihn mit beiden Befehlen.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

Wählen Sie **App verbinden** und geben Sie `api.example.com` ein. Die Oberfläche sendet HTTP-HEAD-Anfragen an zugelassene lokale Ports. Bei einem Treffer wählt sie diesen automatisch aus. Bei mehreren treffen Sie die Wahl. Antwortet keiner, starten Sie die Anwendung und wählen Sie **Suchen**. Wählen Sie **Proxy setzen** und bestätigen Sie das Ziel. Die Schnellveröffentlichung prüft es vor dem Speichern erneut.

**Eine HTTP-Antwort belegt nur, dass ein Dienst reagiert.** Auch bei 404 oder 405 auf dem Stammpfad können andere Endpunkte funktionieren. Prüfen Sie, ob die Anwendung öffentlich zugänglich sein darf. Halten Sie private Konsolen und ungeschützte interne APIs geschlossen. Die Proxy-Prüfung ruft `HEAD /` am Frontend ab. Testen Sie auch echte Anwendungspfade. Im erweiterten Formular wählen Sie bei Bedarf direkt einen zugelassenen Port.

Vorgabe ist `3000 3001 8000 8080`. Trennen Sie die Ports in `/etc/sitepilot/ports` durch Leerzeichen oder Zeilenumbrüche. Zulässig sind 1024–65535 mit Ausnahme von 2019 und 9180. Führen Sie `sudo systemctl restart sitepilot` aus und aktualisieren Sie die Oberfläche. Deaktivieren Sie die Website, bevor Sie einen Port entfernen. Allein das Entfernen lässt vorhandene Proxys weiterlaufen.

![Erkannten lokalen Dienst auswählen](../proxy.png)

![Proxy-Frontend prüfen](../proxy-check.png)

### 4. Eigene Domain und HTTPS verwenden

Legen Sie A-Einträge beim DNS-Anbieter an. Die Hauptdomain verwendet meist `@`, Subdomains verwenden `www` oder `api`. Setzen Sie AAAA nur bei funktionierendem IPv6. Prüfen Sie öffentliche Adresse, NAT, Cloud-Sicherheitsgruppe, Firewall und TCP 80/443. Halten Sie Ihren SSH-Port erreichbar. Für öffentliche Websites müssen 19180, 9180 und interne Anwendungsports nicht öffentlich erreichbar sein.

Wählen Sie HTTPS und geben Sie DNS und Zertifikatsausstellung Zeit. [Automatisches HTTPS von Caddy](https://caddyserver.com/docs/automatic-https) beschafft und erneuert Zertifikate bei erfüllten Voraussetzungen. Prüfen Sie von einem anderen Gerät aus. Unter Windows PowerShell verwenden Sie bei Bedarf `curl.exe`.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

Prüfen Sie DNS, HTTP-Weiterleitung und die tatsächliche HTTPS-Antwort. Bei einem CDN kann eine Edge-IP erscheinen. Testen Sie zur Fehlersuche den Ursprungsserver separat. Beachten Sie Zertifikatswarnungen. **Aktiv** bestätigt nur die aktive Route.

### 5. Smartphone verwenden

Richten Sie denselben Tunnel in einem mobilen SSH-Client mit lokaler Weiterleitung ein und öffnen Sie die lokale URL auf dem Smartphone. Die Adresse 127.0.0.1 Ihres Computers gehört nur zu diesem Gerät. Auf schmalen Bildschirmen zeigt das Terminalsymbol die SSH-Hilfe, das Diagramm öffnet den Rechner und der Globus die Sprachwahl.

![Website-Verwaltung auf einem schmalen Bildschirm](../mobile.png)

## Updates, Sicherungen und Rückkehr zur Vorversion

Suchen Sie die Domain unter **Websites** und wählen Sie **Aktualisieren**. Sie können auch unter **Wartung** beginnen oder im Eingabefeld den Hauptnamen oder einen Alias eingeben. DNS bleibt unverändert. Sichern Sie zuerst Ihre Daten, besonders vor dem Ersetzen mehrerer Dateien.

### Mit dem Beispiel üben

Speichern Sie im Update-Kapitel des Offline-Handbuchs `garden-v1.zip` und `news-v2.html`. Beide Dateien sind eingebettet. Auch der [Quelltext des Beispiels](../../examples/update) ist verfügbar. Bewahren Sie das ZIP für die Serverinstallation getrennt von den Website-Dateien auf.

1. Öffnen Sie aus dem Handbuch die Offline-Demo. Geben Sie `garden.test` ein, wählen Sie **garden-v1.zip** und klappen Sie die Größenvorschau auf. Prüfen Sie, ob zwei Seiten und drei Dateien erscheinen, und wählen Sie **Veröffentlichen**.
2. Suchen Sie `garden.test`, wählen Sie **Aktualisieren** und dann **news-v2.html**. Wählen Sie unter **Umfang des Updates** die Seite `news/index.html` und bestätigen Sie. Startseite und gemeinsames Stylesheet bleiben erhalten.
3. Prüfen Sie den Vorgang unter **Wartung** und wählen Sie **Zurück**. Die Offline-Demo simuliert den Zustand der Websites, ohne hochgeladene Seiten auszuführen. Auf Ubuntu wechselt unter `/news/` die Ankündigung von Samstag auf Sonntag und nach dem Zurücksetzen wieder auf Samstag. Richten Sie auf dem Gerät des Besuchers die lokale Namensauflösung für `.test` ein.

![Nach dem Aktualisieren des Artikels auf Ubuntu erscheint der Hinweis für Sonntag](../garden-preview.png)

### Umfang des Updates wählen

| Ziel | Auswahl | In der Oberfläche prüfen |
|---|---|---|
| Startseite ersetzen | Neues HTML | Bei mehreren Dateien ist **Nur index.html ersetzen und andere Dateien behalten** voreingestellt. Bei einer einzigen Datei wird die Startseite direkt ersetzt |
| Einen Artikel ändern | Neues HTML mit beliebigem Dateinamen | Unter **Umfang des Updates** die Seite `docs/index.html` oder eine andere vorhandene Seite wählen. URL prüfen, etwa `/docs/` |
| Bilder, Stile oder Skripte ändern oder Seiten hinzufügen | ZIP der vollständigen Website | Das ZIP ersetzt die ganze Website. Nicht enthaltene Dateien entfallen in der neuen Version |
| Website mit mehreren Dateien in eine einzelne Seite umwandeln | Eine HTML-Datei | Ausdrücklich **Ganze Website ersetzen und andere Dateien entfernen** wählen |
| Nur Domains oder Protokoll ändern | Keine Datei | **Ändern** wählen und Einstellungen speichern. Die Dateien bleiben unverändert |

![docs/index.html ersetzen und alle übrigen Dateien behalten](../page-update.png)

1. Prüfen Sie Adresse, Zielseite, neue Gesamtgröße und Aliasse. Wählen Sie **Aktualisieren**, lesen Sie die Rückfrage und bestätigen Sie. Beim Abbrechen bleibt die bisherige Website erhalten.
2. Die Oberfläche ruft die Website lokal über Caddy per Domain auf und vergleicht die Startseite oder ausgewählte Seite mit dem Upload. Laden Sie danach die öffentliche URL neu und prüfen Sie Bilder, Stile, den etwaigen CDN-Cache und das HTTPS-Zertifikat von außen.
3. Bei Problemen wählen und bestätigen Sie **Zurück** unter **Wartung**. Prüfen Sie Hauptnamen und Aliasse erneut. Dabei werden aktuelle und vorige statische Version vertauscht. Domains und Protokoll bleiben erhalten. Gespeichert werden zwei Versionen. Weitere Veröffentlichungen können ältere Dateien entfernen.
4. Zur Wiederherstellung eines heruntergeladenen ZIP wählen Sie bei der ursprünglichen Website **Aktualisieren**, laden das vollständige Archiv hoch, bestätigen und prüfen das Ergebnis. Es gelten dieselben Upload-Grenzen. **Laden Sie niemals eine Serversicherung als Website-ZIP hoch.**

### Wartung

![Live-Prüfung zweier Domains, Sicherungen und letzte Aktionen](../operations.png)

- **Zustandsprüfungen** zeigen die Erreichbarkeit der Verwaltungs-API, die Verbindung zur Caddy-Administration und die Konsistenz der gespeicherten Konfiguration. Untersuchen Sie Abweichungen per SSH. Prüfen Sie den öffentlichen Zugriff separat.
- **Alle Websites prüfen** prüft alle aktiven Domains und Aliasse, bis zu vier gleichzeitig. Die Anzeige zeigt Fortschritt und Fehler. Sie können abbrechen. Statische Websites werden anhand der Startseite geprüft. Proxy-Prüfungen verwenden `HEAD /` und melden etwa 502 bei ausgefallenem Backend.
- **Aktuelle sichern** und **Vorige sichern** laden die gewählten statischen Dateien als ZIP herunter. Tokens, Konfiguration, Zertifikate, Datenbanken und Backends sind ausgeschlossen. Die Schaltfläche der Vorversion erscheint nur, wenn diese existiert. Bewahren Sie Langzeitkopien mit vollständigen Systemsicherungen außerhalb des Servers auf.
- **Prüfen und neu laden** fordert eine Bestätigung an und lädt die gespeicherten Routen im laufenden Betrieb neu. Die Dateien bleiben erhalten. **Stoppen** pausiert alle Namen einer Website und behält Dateien und Listenplatz bei. **Starten** stellt den Dienst wieder her.
- **Letzte Aktionen** zeigt die letzten 50 Änderungen und Neuladevorgänge beider Clients mit Uhrzeit, Aktion, Hauptdomain, Ergebnis und Revision. Abgelehnte Anmeldungen, Vorschauen, Downloads und Abbrüche fehlen. Nutzen Sie SSH für ausführliche Dienstprotokolle, Upgrades, Tokenwechsel und Neustarts.

## Live-Überwachung, Datenverkehr und Zugriffsprotokolle

Melden Sie sich an und öffnen Sie **Wartung**. Alle drei Register zeigen die letzte Minute der Serveraktivität. Die Offline-Demo simuliert Ressourcen, Verkehr und Protokolle lokal. Der Hinweis **Simulierter Server** bleibt auch bei pausierter Anzeige sichtbar.

![Ressourcendiagramme, Bandbreitenauslastung und Rangliste von vier Websites bei einer Übertragung von 20 MiB auf Ubuntu](../monitor-transfer.png)

Im isolierten Test ergab der Abruf der HTML-Datei und der Ressource von `size4.test` einen weiteren Seitenaufruf, zwei Anfragen und 20 MiB ausgehende Nutzdaten. Die anderen drei Websites blieben unverändert. Als Vergleich dienten 100 Mbps Upload und 200 Mbps Download.

### Serverlast verstehen

| Messwert | Quelle | Bedeutung |
|---|---|---|
| CPU | Zwei Messungen von `/proc/stat`. Änderung der Gesamtzeit aller Kerne abzüglich Leerlauf und E/A-Wartezeit | 0–100 % für den gesamten Rechner. Ein ausgelasteter Kern von zweien entspricht etwa 50 % |
| **Arbeitsspeicher** | `MemTotal − MemAvailable` mit belegten und gesamten Byte | Der verfügbare Speicher berücksichtigt freigebbare Linux-Caches. Die Kapazitätsschätzung beachtet auch Dienstkontingente |
| **Website-Speicher** | `statfs` im Dateisystem von `/var/lib/sitepilot/www`. Belegte Blöcke sind alle Blöcke abzüglich der freien | Enthält die gesamte Partition. Die Schätzung verwendet den für das Dienstkonto nach Reserven verfügbaren Platz |
| **Bandbreite** | Grüne durchgezogene Linie ↑ gesendet, blaue gestrichelte Linie ↓ empfangen. Änderung der Bytezähler geteilt durch die verstrichene Zeit | Automatisch B/s, KiB/s oder MiB/s. Enthält SSH und sonstigen Verkehr des Hosts. Bevorzugt Schnittstellen mit zugeordnetem Gerät, sonst Summe aller Schnittstellen außer Loopback |

1. Der Server misst alle 3 Sekunden und hält bis zu 21 Punkte vor. Für CPU und Netzwerk sind zwei gültige Messungen nötig. `—` zeigt fehlende Daten. Die Uhrzeit entspricht der Ortszeit des Browsers. Lokale SVG-Diagramme kommen ohne externe Analyse aus.
2. Öffnen Sie **Grenzwerte und Auslastung**. Für 100 Mbps Upload und 200 Mbps Download geben Sie `100` und `200` ein. Die Werte gelten für diese Seite und verschwinden beim Neuladen oder Abmelden. Lassen Sie die Felder für reine Datenraten leer.
3. Die Auslastung ergibt sich aus `Byte/s × 8 ÷ (Grenze in Mbps × 1.000.000) × 100 %`. 10 MiB/s entsprechen etwa 83.89 Mbps oder 83.9 % von 100 Mbps. Virtuelle Verbindungen können andere Geschwindigkeiten als der Tarif melden. Mehrere Adapter, interner Verkehr oder kurze Spitzen können Werte über 100 % erzeugen.
4. Mit **Pausieren** halten Sie die Anzeige an. Filteränderungen laden weiterhin Daten. Beim Ausblenden des Tabs oder Schließen des Fensters ruhen Abfragen, während der Server weiter misst. Messung und Abfrage laufen getrennt. Abgeschlossene Anfragen erscheinen eventuell einige Sekunden später. Bei einer Unterbrechung prüfen Sie Warnungen und den Zeitpunkt der letzten Aktualisierung.

Einzelheiten zu den Zählern finden Sie im [Linux-Dateisystem proc](https://docs.kernel.org/filesystems/proc.html) und in der [Statistik der Netzwerkschnittstellen](https://docs.kernel.org/networking/statistics.html).

### Stark genutzte Websites und große Übertragungen finden

Wählen Sie unter **Statistik** die laufende Stunde, heute oder die letzten 7 Tage. Sortieren Sie absteigend nach Aufrufen, Anfragen, Fehlern, empfangenen oder gesendeten Byte. Stunden- und Tagesgrenzen richten sich nach **UTC**. Sieben Tage umfassen heute und die sechs vorigen Tage. Die Oberfläche zeigt den tatsächlichen Erfassungsbeginn. Frühere fehlende Daten lassen sich nicht nachtragen. Aliasse teilen eine Website-ID. Updates und Rückkehr zur Vorversion behalten die Zähler. Entfernte Websites entfallen in den Summen. Neu angelegte Websites erhalten eine neue ID.

- **Aufrufe** umfasst erfolgreiche GET-Anfragen mit 2xx und HTML oder XHTML, auch von Bots. Der Wert zählt keine eindeutigen Besucher. SPA-Navigation, 304-Antworten sowie Browser- und CDN-Cachetreffer können ohne zusätzlichen Aufruf bleiben.
- **Anfragen** zählt abgeschlossene Seitenabrufe, Bilder, CSS, API-Aufrufe, HEAD-Anfragen und Fehlschläge. Eine Seite mit fünf erfolgreich vom Ursprungsserver geladenen Bildern ergibt einen Aufruf und sechs Anfragen. **Fehler** enthält 4xx und 5xx. Unbekannte Hosts, automatische HTTPS-Umleitungen vor der Zuordnung und integrierte Prüfungen bleiben unberücksichtigt.
- **Datenvolumen** umfasst die von Caddy gelesenen HTTP-Anfragerümpfe und die gesendeten Antwortrümpfe in Byte. Die Summen je Website schließen Header, TLS, erneute Übertragungen, Verwaltungstunnel, interne Backend-Aufrufe und andere Anwendungen aus. Die Host-Datenrate zeigt die Gesamtlast, die Rangfolge ausgehender Daten zeigt intensive Websites. Die Abrechnung richtet sich nach dem Anbieter.

![Statische und weitergeleitete Websites auf Ubuntu über SSH](../monitor-traffic.png)

### Ungewöhnliche Anfragen untersuchen

![Aktuelle Zugriffe nach Website, HTTP-Status und Pfad gefiltert](../monitor-logs.png)

1. Wählen Sie unter **Websites** oder **Statistik** neben einer Website **Zugriffsprotokoll**, um sie vorab auszuwählen. Im oberen Register sehen Sie auch alle Websites.
2. Wählen Sie `4xx` und suchen Sie nach `/missing`, um fehlende Dateien zu finden. Prüfen Sie Archiv und Groß-/Kleinschreibung. Ermitteln Sie bei `5xx` Domain, Zeitpunkt und Pfad. Bei `502` am Proxy prüfen Sie Backend-Prozess, Port und die vorgesehenen öffentlichen Pfade.
3. Die Zeilen zeigen lokale Browserzeit, Status, Methode, ursprünglichen Pfad, zugeordnete Domain, Quellnetz, Dauer und Nutzdaten in beide Richtungen. **Filter löschen** zeigt wieder alle Websites des Zeitraums. Suchen Sie gezielt nach dem Namen eines Alias.
4. Filter durchsuchen die jüngsten **100 verfügbaren Einträge pro Website** und liefern insgesamt höchstens 100. Die unabhängigen Zähler des Zeitraums können wesentlich höher sein. Lange Pfade werden gekürzt. Halten Sie Geheimnisse und personenbezogene Daten aus Pfaden heraus.

### Protokollquellen und Aufbewahrung

[Caddy-Zugriffsprotokolle](https://caddyserver.com/docs/caddyfile/directives/log) und [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) erfassen Website-IDs und Anfragefelder. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) schließt lokale Prüfungen mit der integrierten Prüfkennung aus. Auch für Proxy-Websites ist kein Clientskript nötig. Die Protokolle lassen Anfrage- und Antwortheader und Abfrageparameter weg. Die Adresse der direkten Gegenstelle wird bei IPv4 auf /24 und bei IPv6 auf /48 gekürzt. Ein CDN kann als Quellnetz erscheinen.

Der Dienst liest private Dateien fortlaufend. Er speichert Summen und Lesepositionen etwa alle 30 Sekunden und beim regulären Beenden. Die Rohprotokolle rotieren bei 8 MiB oder nach 24 Stunden. Maximal drei Archive bleiben bis zu 168 Stunden erhalten. Starker Verkehr kann die Dauer verkürzen. Beim Neustart rekonstruiert der Dienst die jüngsten Einträge aus vorhandenen Dateien und zählt ungelesene Zugriffe nach. Lange Ausfälle, volle Datenträger, beschädigte Dateien oder vorzeitige Rotation können Lücken verursachen. Prüfen Sie bei verzögerten oder fehlenden Werten die Festplatte und beide Dienste. Die Kurzzeitstatistik eignet sich weder für vollständige Audits noch zur Abrechnung.

## Nummeriertes Menü und Befehlsübersicht

Führen Sie unter Ubuntu `sudo sitepilot` oder `sudo sitepilot menu` aus. Geben Sie die Nummer ein und drücken Sie die Eingabetaste. Upload-Pfade beziehen sich auf **Dateien auf dem Server**. Für Dateien auf Ihrem Computer verwenden Sie den Browser.

| Nr. | Aktion | Befehl unter Ubuntu |
|---|---|---|
| 1 | Websites, Domains und Konfigurationsstand auflisten | `sudo sitepilot list` |
| 2 | Website anlegen oder vollständig ersetzen. Für eine einzelne Seite siehe 16 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | Reverse-Proxy einrichten | `sudo sitepilot proxy api.test 3001` |
| 4 | Anwendungen auf zugelassenen Ports suchen | `sudo sitepilot apps` |
| 5 | Startseite und DNS prüfen. Im Terminal optional mit Seitenpfad | `sudo sitepilot verify blog.test` |
| 6 | Deaktivierte Website aktivieren | `sudo sitepilot enable blog.test` |
| 7 | Alle Domains einer Website deaktivieren | `sudo sitepilot disable blog.test` |
| 8 | Aktuelle und vorige Version vertauschen | `sudo sitepilot rollback blog.test` |
| 9 | Alle Namen lösen und Dateien auf dem Server behalten | `sudo sitepilot remove blog.test` |
| 10 | Dienste prüfen | `sitepilot doctor` |
| 11 | Aktuelles Token anzeigen | `sudo sitepilot token` |
| 12 | Nach Bestätigung ein neues Token erzeugen | `sudo sitepilot reset-token` |
| 13 | Anleitung für lokale SSH-Weiterleitung anzeigen | `sitepilot tunnel` |
| 14 | Terminalsprache speichern | `sudo sitepilot --lang en menu` für Englisch in dieser Sitzung |
| 15 | Ressourcen, Website-Größen, Seiten und verbleibende Kapazität | `sudo sitepilot capacity` |
| 16 | Nur eine vorhandene HTML-Seite ersetzen | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | Eine Version exportieren. Für den aktuellen Stand `previous` durch `current` ersetzen | `sudo sitepilot backup blog.test previous` |
| 18 | Alle gespeicherten Routen bestätigen, prüfen und neu laden | `sudo sitepilot reload` |
| 19 | Servermesswerte und heutiger Datenverkehr | `sudo sitepilot monitor` wahlweise mit `hour`, `day` oder `week` |
| 20 | Letzte Zugriffe nach Hauptdomain oder Alias. Eingabetaste für alle | `sudo sitepilot logs blog.test` Domain für alle Websites weglassen |
| 0 | Beenden, ohne Websites anzuhalten | `sitepilot --help` für die Befehlshilfe |

Option 19 zeigt eine Momentaufnahme. Starten Sie auf Ubuntu `sudo watch -n 3 sitepilot monitor day` für die laufende Anzeige. Beenden Sie sie mit Strg+C. Option 20 zeigt bis zu 100 der jüngsten Einträge der letzten 7 Tage. Das Terminal verwendet UTC.

**Einzelseite aktualisieren.** Wählen Sie mit Option 16 eine vorhandene HTML-Datei anhand ihrer Nummer. Geben Sie den Ubuntu-Pfad der neuen HTML-Datei ein, prüfen Sie die Änderungen und tippen Sie `y`. Alle Aliasse ändern sich gemeinsam. Aktive Websites werden nach der Veröffentlichung geprüft. Wiederholen Sie die Prüfung mit `sudo sitepilot verify blog.test docs/index.html`. `publish` ersetzt weiterhin die gesamte Website.

Option 17 erstellt im aktuellen Serververzeichnis ein ZIP mit zufälligem Namenszusatz und Modus 0600. Wählen Sie ein privates Verzeichnis außerhalb des Web-Stammverzeichnisses. Vor der Ausgabe des Dateinamens prüft das Programm Dateilängen, ZIP-Integrität und eine nicht leere Startseite.

**Terminalübung.** Legen Sie zwei Seiten in einem temporären Verzeichnis auf einem Testserver an. `mktemp` verhindert das Überschreiben vorhandener Dateien. Beide Testdomains müssen frei sein.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

Beide Anfragen erreichen 127.0.0.1 und sollten A bzw. B liefern. Prüfen Sie die Domains und bestätigen Sie Updates, Proxys, Aktivieren, Deaktivieren oder Rückkehr zur Vorversion mit `y`. Zum Entfernen ist der vollständige Hauptname erforderlich. Fehlt der Proxy-Port, sucht das Programm nach Anwendungen und lässt Sie bei mehreren Treffern wählen. Vorhandene Aliasse und Routen bleiben erhalten. Nutzen Sie die Oberfläche für mehrere Aliasse, Protokollwechsel oder SPA-Fallback.

![Hinweise zu SSH und Befehlszeile](../commands.png)

### Zehn Sprachen

Der Browser speichert die Auswahl lokal. Menüpunkt 14 speichert die Terminalsprache des Servers in `/etc/sitepilot/language`. Die Reihenfolge ist `--lang`, `SITEPILOT_LANG`, gespeicherte Auswahl, dann Chinesisch. Befehlsnamen, `y` und `RESET` bleiben gleich. Arabisch wird von rechts nach links angezeigt, Befehle, Domains und Ports von links nach rechts. Die Sprachpakete umfassen Oberfläche, Prüfmeldungen und Terminal. APT, Betriebssystem und externe Werkzeuge nutzen eigene Einstellungen.

| Code | Sprache | Code | Sprache |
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

## Wartung, Upgrades und Fehlerbehebung

### Daten und Berechtigungen

| Ort | Zweck |
|---|---|
| `sitepilot.service` | Verwaltungsprozess unter dem eingeschränkten Konto `sitepilot`, nur an `127.0.0.1:9180` gebunden |
| `sitepilot-edge.service` | Eigener Caddy-Dienst mit Website-Ports und Admin-Socket `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | Token nur für root, Modus 0600. Der Dienst liest über systemd LoadCredential eine Kopie |
| `/etc/sitepilot/ports` | Lokale HTTP-Ports für die Veröffentlichung |
| `/var/lib/sitepilot/Caddyfile` | Website-Zustand, Revisionen und erzeugte Routen. Manuelle Eingriffe und teilweise Wiederherstellungen vermeiden |
| `/var/lib/sitepilot/operations.json` | Letzte 50 Aktionen, Modus 0600. Vor der ersten Aktion eventuell nicht vorhanden |
| `/var/lib/sitepilot/access/access.log` | Privates Caddy-Zugriffsprotokoll außerhalb aller Webverzeichnisse. Datei 0600, Verzeichnis 0700 |
| `/var/lib/sitepilot/traffic.json` | Zähler und Lesepositionen für sieben UTC-Kalendertage, Modus 0600. Keine einzelnen Anfragepfade |
| `/var/lib/sitepilot/www/` | Statische Dateien nach Website-ID und Version |
| `/var/lib/sitepilot/data/` | Zertifikate, Schlüssel und Caddy-Laufzeitdaten. Sicherungen als vertraulich behandeln |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | Verwaltungsprogramm und mitgeliefertes Caddy 2.11.9 |

Der Browser hält das Token im sessionStorage des Tabs. Melden Sie sich auf gemeinsam genutzten Geräten ab. Veröffentlichen Sie nur öffentliche Inhalte. Halten Sie Tokens, private Schlüssel und Sicherungen aus Website-ZIPs und Git heraus. Beim Entfernen einer Website bleiben DNS, Zertifikate und Dateien erhalten. Prüfen Sie nach mehreren Löschungen den Speicherverbrauch. Ein Serverausfall betrifft alle Websites. Sichern Sie Daten außerhalb des Servers und üben Sie die Wiederherstellung.

### Regelmäßige Prüfungen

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

| Symptom | Was zu prüfen ist |
|---|---|
| SSH-Fenster bleibt leer | `-N` führt keinen entfernten Befehl aus. Lassen Sie das Fenster offen und rufen Sie lokal Port 19180 auf. Bei einem Bindungsfehler einen anderen lokalen Port wählen |
| Verbindungsfehler oder 403 | Tunnel, `http://127.0.0.1:19180/` und SSH-Weiterleitungsrechte prüfen. Auf dem Server `sitepilot doctor` ausführen |
| Anmeldung meldet 401 | Option 11 zeigt das Token. Auf Leerzeichen achten. Bei Offenlegung über 12 erneuern und alle Browser neu anmelden |
| Verbindung zum Website-Gateway getrennt | 80/443 und Protokolle von `sitepilot-edge` prüfen. Konflikte vor der Wiederherstellung des Dienstes beheben |
| Keine Aufrufe | Prüfen, ob Anfragen diesen Server erreichen. Unter **Statistik** die letzten 7 Tage ansehen. Prüfungen sind ausgeschlossen. Bilder und API-Aufrufe zählen nicht als Seitenaufrufe |
| Protokolle leer oder verzögert | Filter zurücksetzen und zwei Aktualisierungen abwarten. Caddys Schreibzugriff auf `/var/lib/sitepilot/access`, Festplatte, Uhr und beide Dienstprotokolle prüfen |
| Netzwerkdatenrate fehlt | Zwei Messungen abwarten. Mit `ip -s link` aktive Schnittstellen außer Loopback prüfen. Für Prozentwerte beide Richtungsgrenzen eingeben |
| Falsche DNS-Antwort | A/AAAA-Einträge, TTL, Caches und CDN-Einstellungen mit externen Abfragen vergleichen |
| Startseite liefert 404 oder Ressourcen fehlen | Domain, Archivstruktur, Großschreibung und Build-Pfade prüfen. `curl -H` nur für lokale HTTP-Tests verwenden |
| Zertifikat steht aus | Öffentliche IP, Weiterleitung, Uhr und ACME-Protokolle prüfen. Wiederholte Ausstellungsversuche vermeiden |
| Proxy meldet 502 oder Anwendung fehlt | `127.0.0.1:PORT` lokal prüfen, danach Bindungsadresse, Portliste und tatsächlichen Anwendungspfad |
| Upload fehlgeschlagen | Komprimierte und entpackte Größe, Dateianzahl, Startseite, versteckte Pfade, symbolische Links und freien Platz prüfen. Fertige Website hochladen |
| Alter Inhalt nach Update | Umfang, Pfad, Domain und lokale Prüfergebnisse prüfen, dann Browser-, Service-Worker- und CDN-Caches |
| Kapazität fehlt oder ist null | Bei fehlendem Wert aktualisieren und Verzeichniszugriff, Systemzähler und Konfiguration prüfen. Bei null **Kapazitätsdetails** öffnen und `df -h` und `df -i` prüfen |
| Download der Sicherung fehlgeschlagen | Verfügbarkeit der Version, Leserechte, temporären Platz und Zielmedium prüfen. Jeweils eine Version exportieren |
| Daten geändert | Ein anderer Tab oder das Terminal hat Änderungen gespeichert. Vor dem erneuten Absenden aktualisieren und prüfen |

Sind die Dienste deaktiviert und die Ports frei, führen Sie zuerst `sudo systemctl enable --now sitepilot-edge sitepilot` und dann `sitepilot doctor` aus.

### Sicherung, Wiederherstellung und Upgrades

Pausieren Sie Veröffentlichungen. Erstellen Sie auf Ubuntu ein nur für root zugängliches Archiv. Prüfen Sie die Prüfsumme, verschlüsseln Sie es und lagern Sie eine Kopie aus. Es enthält das Token, Schlüssel und Zugriffspfade. Bei laufendem Betrieb können weitere Anfragen protokolliert werden. Für einen konsistenten Stand stoppen Sie beide Dienste in einem Wartungsfenster. Starten und prüfen Sie sie anschließend wieder.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **Upgrade · APT** Bei aktivem Repository erstellen Sie eine Sicherung und führen `sudo apt update && sudo apt install --only-upgrade sitepilot` aus. Bei lokaler deb-Installation richten Sie zuerst das Repository ein oder laden die Updates weiterhin manuell herunter.
- **Upgrade · .deb** Sichern Sie die Daten und prüfen Sie das neue deb wie oben. Führen Sie `sudo apt install ./sitepilot_1.4.1_amd64.deb` für die passende Architektur aus. Planen Sie die Dienstneustarts ein. Führen Sie danach `sitepilot doctor`, `sudo sitepilot list` und `sudo sitepilot verify example.com` aus und prüfen Sie von außen.
- **Von 1.3.0 auf 1.4.0.** Die Installation ergänzt die Protokollierung nur bei Routen, die exakt der früher erzeugten Konfiguration entsprechen. Websites, Aliasse, Versionen, Token, Inhalte und manuelle Änderungen bleiben erhalten. Laden Sie den Browser neu, prüfen Sie die Konsistenz unter **Wartung**, rufen Sie die öffentliche URL auf und kontrollieren Sie wenige Sekunden später die Protokolle.
- **Wiederherstellung.** Nutzen Sie möglichst ein leeres isoliertes Ubuntu mit kompatibler Version. Stoppen Sie beide Dienste, prüfen Sie das Archiv und stellen Sie `etc/sitepilot` und `var/lib/sitepilot` gemeinsam aus einer vertrauenswürdigen Sicherung wieder her. Sichern Sie vorhandene Daten vor dem Überschreiben. Das Token muss root gehören und Modus 0600 haben, die Website-Verzeichnisse dem Konto sitepilot gehören. Starten Sie zuerst Caddy, dann die Verwaltung. Prüfen Sie alle Websites und erneuern Sie das alte Token.
- **Deinstallation.** `sudo apt remove sitepilot` hält die Websites an und behält Daten und Token. `sudo apt purge sitepilot` entfernt zusätzlich Token, Terminalsprache und Porteinstellungen. Websites und Zertifikate verbleiben in `/var/lib/sitepilot`. Eine Neuinstallation liest die erhaltenen Routen ein. Prüfen Sie, welche Websites wieder online gehen sollen.

## Entwicklung und Tests

Der Hauptzweig enthält Quelltext und Bildschirmfotos. `packages/v1.4.1` enthält die auslieferbaren Dateien. Der Go-Dienst nutzt die Standardbibliothek und [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 für lokale HTML-Verweise. Webressourcen und Sprachen sind eingebettet. Zum Bauen benötigen Sie Go 1.26+, Python 3 und Netzwerkzugriff. Das Skript prüft SHA-256 des Caddy-Archivs für jede Architektur. Diese Version entstand mit Go 1.27.5. Die Pakete enthalten die Lizenzen von Drittanbietern.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

Installieren Sie Python-Abhängigkeiten auf einem Entwicklungsrechner in einer virtuellen Umgebung. `build.py` erstellt beide deb-Pakete. `guide.py` erzeugt Handbuch, Vorschau, Rechner und Prüfsummen. Browsertests erwarten `python` im PATH. Über `CHROME_PATH` können Sie das bereits installierte Chrome auswählen.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**Optionaler Offline-Leser.** Führen Sie im Hauptverzeichnis des Repositorys `python3 -m pip install markdown-it-py beautifulsoup4` und dann `python3 docs/reader/build.py` aus. Öffnen Sie `dist/SitePilot-README.html` im Browser, um beide Anleitungen mit eingebetteten Bildschirmfotos in zehn Sprachen offline zu lesen. Für Paketdownloads und externe Links ist eine Verbindung nötig. Nach der Browsereinrichtung testen Sie den Leser mit `python tests/readme_browser.py`.

| Quelle | Aufgabe |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | Lokale API, gleichzeitige Zugriffe, Website-Zustand und Konfiguration |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | Dateiprüfung, Anwendungserkennung und Website-Tests |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | Versionsgrößen, Ressourcenanalyse, Kapazität, Linux-Ressourcen und Kontingente |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | Seitentausch, Verlauf, Konfigurationsprüfung und Sicherungen |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | Messungen, authentifizierte Abfragen, Diagramme und Protokollfilter |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Caddy-Protokolle, Zähler, Neustarts, Rotation und Terminalausgabe |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | Befehle, Betrieb, Menüs, Tokenwechsel und Sprachen |
| [web](../../web), [locales](../../locales) | Oberfläche, Rechner und zehn Sprachen |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | systemd-Units, Installation und Builds für zwei Architekturen |
| [Tests](../../tests), [Messungen](../benchmarks.md) | Ubuntu-Installation, Upgrades, Browser, Befehlszeile, Routing und Kapazität |

**Nur auf entbehrlichen Test-VMs ausführen.** `tests/ubuntu.py` ändert Websites und startet Dienste neu. `tests/cli_ubuntu.py` und `tests/rotate_live.py` wechseln Tokens. `tests/upgrade.py` installiert Upgrades. `tests/capacity.py` erzeugt viele Websites. `tests/monitor_guest.py` und `tests/rotation_guest.py` erzeugen kontrollierten Verkehr und starten die Verwaltung neu. `tests/tunnel.py` kann Websites veröffentlichen und Prüfungen ausführen. Setzen Sie `SITEPILOT_DISPOSABLE=yes` nur in einer leeren, entbehrlichen Umgebung. Führen Sie diese Tests niemals in Produktion aus.

Das [Beispiel zur manuellen Konfiguration](../../examples/i18n/README.de.md) zeigt die Zuordnung in Caddy. Vermeiden Sie auf einem SitePilot-Server eine zweite Caddy-Instanz auf denselben Ports.
