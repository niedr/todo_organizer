# Docker Compose im Betrieb

Zum [ersten Start](../HOSTING.md) genügen Docker und Compose. Die folgenden Schritte verwenden die Standardeinstellungen der [Compose-Datei](../compose.yaml). Jeder Compose-Projektname hat ein eigenes Volume. Die Datenbank liegt darin unter `/data/store/app.sqlite`. Der Healthcheck prüft den HTTP-Dienst und einen Lesezugriff auf SQLite.

## Vor einem Update

Den bisherigen Image-Tag beibehalten und den neuen Stand unter einem freien Tag bauen. Hier heißt das bisherige Image `local` und das neue `v2`. Den alten Quellstand samt Compose-Datei aufbewahren. Die folgenden Befehle in derselben Bash-Sitzung ausführen und bei Fehlern abbrechen.

```bash
TODO_TAG=v2 docker compose build app
docker pull alpine:3.22
umask 077
backup=$(mktemp "$HOME/todo-backup-XXXXXXXX.tar")
docker compose stop app
id=$(docker compose ps -aq app)
docker run --rm --network none --user 10001:10001 --cap-drop=ALL \
  --volumes-from "$id:ro" alpine:3.22 tar -C /data/store -cf - . > "$backup"
echo "$backup"
```

Das Archiv enthält auch Konten und Sitzungen. Geschützt und separat aufbewahren. Das Alpine-Hilfsimage liest das gestoppte Volume ausschließlich zur Sicherung.

## Rückweg vor dem Update prüfen

Mit dem bisherigen Image unter einem **neuen** Projektnamen ein leeres Volume anlegen und die Sicherung dort einspielen. Nie über einen bestehenden Datenbestand entpacken.

```bash
probe=todo-restore-$(date +%s)
echo "$probe"
docker compose -p "$probe" create --no-build app
ziel=$(docker compose -p "$probe" ps -aq app)
docker run --rm -i --network none --user 10001:10001 --cap-drop=ALL \
  --volumes-from "$ziel:rw" alpine:3.22 tar -C /data/store -xf - < "$backup"
docker compose -p "$probe" up -d --no-build --wait
```

Anmelden und bekannte Aufgaben prüfen. Den Namen der geprüften Kopie für den Rückweg aufheben. Bis zur Entscheidung keine neuen Nutzdaten erfassen.

## Aktualisieren oder zurückkehren

```bash
docker compose -p "$probe" stop app
TODO_TAG=v2 docker compose up -d --no-build --wait
docker compose ps
```

Der Server führt beim Start ausstehende Migrationen aus. Nach erfolgreicher Anmeldung und Datenprüfung `TODO_TAG=v2` dauerhaft in `.env` setzen.

**Bei Problemen** den aktualisierten Container stoppen und die geprüfte Kopie mit dem alten Image starten. Das aktualisierte Volume bleibt separat erhalten. Änderungen nach der Sicherung fehlen in der Kopie.

```bash
docker compose stop app
TODO_TAG=local docker compose -p "$probe" up -d --no-build --wait
```

Für den weiteren Betrieb dieser Kopie den alten Tag und `COMPOSE_PROJECT_NAME` mit dem ausgegebenen Wert von `$probe` in `.env` festhalten.

## Image für einen 64-Bit-Pi vorbereiten

Auf einem Entwicklungsrechner mit Buildx bauen, um den Pi beim Kompilieren zu entlasten.

```bash
docker buildx build --platform linux/arm64 --load -t todo-organizer:pi1 .
docker save -o "$HOME/todo-pi1.tar" todo-organizer:pi1
```

Archiv und `compose.yaml` auf das Zielgerät kopieren. Auf dem Pi zuerst das 64-Bit-System prüfen (`uname -m` sollte `aarch64` ergeben und `getconf LONG_BIT` den Wert 64). Im Verzeichnis der Compose-Datei `docker load -i todo-pi1.tar` ausführen und `TODO_TAG=pi1` in `.env` setzen. Beim [ersten Start](../HOSTING.md) den Build überspringen. Der Test auf echter Pi-Hardware steht aus.

## Reproduzierbarer Test mit Wegwerfdaten

`docker build --target test .` führt Go-Tests und `go vet` aus. Für den Integrationstest sind zusätzlich Python 3, `pexpect`, Alpine 3.22 und zwei lokale Image-Tags erforderlich. Beispiel mit den oben verwendeten Tags im Projektverzeichnis ausführen.

```bash
python3 tests/compose-smoke.py local v2
```

Der [Test](../tests/compose-smoke.py) erzeugt zufällige Projektnamen, richtet ein Testkonto ein und prüft Anmeldung und Aufgabe nach Neustart, Containerwechsel, Wiederherstellung, Update und Rückkehr. Danach entfernt er seine beiden Testprojekte samt Test-Volumes.
