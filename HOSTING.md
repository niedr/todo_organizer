# Todo Organizer selbst hosten

Die App läuft als ein Linux-Prozess mit eingebetteter Weboberfläche und SQLite. Diese Anleitung startet sie auf dem eigenen Rechner. Der Test auf einem Raspberry Pi 4B mit 1 GB RAM und die HTTPS-Einrichtung im Heimnetz stehen noch aus.

Falls der Quellcode noch fehlt, mit Git den Entwicklungsbranch holen.

```bash
git clone --branch feature/planning https://github.com/niedr/todo_organizer.git
cd todo_organizer
```

## Mit Docker Compose

Du brauchst Linux, Docker Engine mit BuildKit, das Compose-v2-Plugin und beim ersten Build Internetzugang. Go, Python und SQLite musst du dafür nicht installieren. Die Befehle im Projektverzeichnis ausführen.

```bash
docker compose build app
docker compose run --rm app setup
docker compose up -d --no-build --wait
docker compose ps
```

`setup` nur einmal pro neuem Datenbestand ausführen. E-Mail und Passwort im Terminal eingeben. Das Passwort bleibt unsichtbar. Anschließend [die App öffnen](http://127.0.0.1:8080) und anmelden. Jeder mit Zugriff kann danach ein eigenes Konto erstellen.

Optional vor dem Start [`.env.example`](.env.example) als `.env` kopieren. Dort kannst du Port, Image-Tag und Cookie-Schutz ändern. Keine Zugangsdaten eintragen. Der Port ist standardmäßig an `127.0.0.1` gebunden.

Mit `docker compose stop` anhalten, mit `docker compose up -d --no-build --wait` wieder starten. Docker startet den Dienst nach einem Neustart automatisch, sofern er zuvor lief. Das Volume `data` enthält den gesamten SQLite-Ordner. Den Projektnamen beibehalten und **kein `docker compose down -v`** ausführen, sonst gehen die Daten verloren.

[Update, Sicherung, Rückkehr zur vorherigen Version und ARM64-Build](docs/compose.md)

## Ohne Docker

### 1. Voraussetzungen und Build

- Zum Bauen brauchst du **Go ab 1.23**, den Quellcode und beim ersten Build Internetzugang für die Go-Module. Prüfe die Version mit `go version`.
- Für die Ersteinrichtung unten brauchst du **Python 3.8+** mit Standardbibliothek. Für den Betrieb genügen das fertige Programm, Linux mit Zeitzonendaten (`tzdata`) und ein Browser. Node.js, Docker und ein separater SQLite-Dienst entfallen.

Auf Debian oder Raspberry Pi OS kannst du die Pakete mit `sudo apt install git golang-go python3 tzdata` installieren. Falls `go version` eine ältere Version als 1.23 meldet, brauchst du vor dem Build eine neuere Go-Installation.

Im Projektverzeichnis neben `go.mod` als normaler Benutzer ausführen.

```bash
mkdir -p -m 700 "$HOME/todo-server"
CGO_ENABLED=0 go build -o "$HOME/todo-server/todo" ./cmd/server
```

### 2. Erstes Konto anlegen

Einmalig aus dem Projektverzeichnis ausführen. Port 8080 muss frei sein. Verwende für die ersten Versuche Testdaten.

```bash
python3 scripts/setup.py "$HOME/todo-server/todo"
```

Das [Hilfsskript](scripts/setup.py) fragt E-Mail und Passwort ab, startet den Server kurz lokal und richtet das Betreiberkonto ein. Der Freigabewert wird automatisch erzeugt. Wenn das Konto schon existiert, direkt mit Schritt 3 weitermachen.

### 3. Starten und stoppen

```bash
cd "$HOME/todo-server"
./todo
```

[http://127.0.0.1:8080](http://127.0.0.1:8080) öffnen und anmelden. Mit **Strg+C** beenden. Für weitere Personen gibt es „Konto erstellen“. Jeder mit Zugriff auf die App kann sich registrieren.

Die Daten liegen standardmäßig in `./data/app.sqlite` relativ zum Startordner. Für einen anderen Speicherort setze `APP_DB_PATH` bei Einrichtung und jedem Start auf denselben absoluten Dateipfad in einem privaten Ordner (Modus `700`). Vor Updates den Server stoppen, den gesamten Datenordner sichern und die Wiederherstellung separat prüfen. Der Server migriert die Datenbank beim Start automatisch.

## Zugriff vom Handy im Heimnetz

`127.0.0.1` ist nur auf dem Server selbst erreichbar. Für andere Geräte einen HTTPS-Reverse-Proxy auf demselben Rechner einrichten, der nur im Heimnetz erreichbar ist und an `http://127.0.0.1:8080` weiterleitet. Die Geräte müssen dem Zertifikat vertrauen. Bei Compose `APP_COOKIE_SECURE=true` in `.env` setzen und `docker compose up -d --no-build --wait` ausführen. Beim nativen Start `APP_COOKIE_SECURE=true ./todo` verwenden. Diese Option schützt das Sitzungscookie, der Proxy übernimmt HTTPS. `APP_ADDR` auf der lokalen Standardadresse lassen und keine Routerports freigeben.
