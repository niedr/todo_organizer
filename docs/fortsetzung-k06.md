# Fortsetzungspunkt: K06-Kontencheckpoint und K07

Stand: 20.11.2026. Der lokale K06-Konten-/Sicherheitscheckpoint ist automatisiert geprüft und als `8c49c2d` committet. K07 ergänzt lokale Projekt-/Aufgabenressourcen. K08-Unteraufgaben und unabhängiger Abschluss sind als lokaler Auftrag mit Go-/Node-Tests und vollständigem Nutzer-Host-Browserlauf geprüft (D-18). K09 Board/Listen ist mit Backendnachweisen und vollständigem Nutzer-Host-Browserlauf lokal abgeschlossen (D-20 bis D-22). Die Sandbox-Startgrenze bleibt bestehen, wurde aber nicht durch eine gelockerte Sicherheitsprüfung umgangen. W-06 und vollständige A-01-Ressourcentrennung bleiben offen.

## Arbeitsstand

- Branch: `agent/k06-accounts`; Basiscommit: `6088cf6` (`Add project specification and feasibility probe`).
- K06 ist mit `8c49c2d` committet. Der gemeinsame geprüfte K07-/K08-Codecheckpoint folgt als `ea7fa8e` (`Implement K07 workspace and K08 independent subtasks`). Planunterlagen unter `plan/` und unzugehörige Dotfiles sind nicht Teil des Commits; kein Push. Der anschließende K09-Commit enthält Board, Listen, Gruppenverschiebung und die Nachweise D-20 bis D-22.
- Go 1.23.1 ist in WSL unter `/usr/lib/go-1.23/bin` installiert. Der Pfad war in der Pi-Prozessumgebung nicht enthalten; für Prüfläufe wurde er explizit vorangestellt.
- In dieser Sandbox mussten Go-Build-, Modul-, GOPATH-/Prüfsummen- und Konfigurationscaches nach `$TMPDIR` umgeleitet werden. Die normale Go-Prüfsummenverifikation blieb aktiviert.

## Umgesetzter und geprüfter Umfang

- `go.mod`/`go.sum`: Go-Modul mit SQLite-Treiber `modernc.org/sqlite` und bcrypt aus `golang.org/x/crypto`, Abhängigkeiten aufgelöst.
- `cmd/server/main.go`: lokaler HTTP-Start, konfigurierbarer Datenbankpfad und Adresse; Standardadresse `127.0.0.1:8080`. Der vorhandene Pfad wird vor dem Anlegen fehlender Verzeichnisse geprüft; unsichere gruppen-/fremdbeschreibbare Eltern, Symlinks, nicht reguläre oder hardgelinkte Datenbankdateien werden abgelehnt. Fehlende Verzeichnisse entstehen mit `0700`, die Datei wird vor SQLite-Öffnung auf `0600` gesetzt.
- `internal/accounts/accounts.go`: SQLite-Erstmigration, einmaliges Betreiber-Setup (`POST /setup`) mit mindestens 32-Byte-`APP_SETUP_TOKEN` und `X-Setup-Token`-Header, Sitzung (`POST`/`DELETE /session`), Identitätsprobe (`GET /api/v1/me`) und Kontoanlage durch Betreiber (`POST /api/v1/accounts`). Der DB-Pool ist auf eine Verbindung begrenzt, Setup-Transaktionen serialisieren; `Migrate` lehnt vorhandene Schemas ohne `operator_slot`-Spalte und eindeutigen Index beim Start ab, statt einen späteren Setup-Fehler zu riskieren. `operator_slot` ist zusätzlich per UNIQUE-Constraint geschützt. `SQLiteDSN` erzeugt eine escaped `file:`-URI (auch für `?` und Leerzeichen im Dateinamen) und setzt `foreign_keys` sowie `busy_timeout` bei jeder neuen physischen Verbindung; Tests prüfen Verbindungswechsel und den exakten Dateipfad. Logout meldet Widerrufsfehler statt 204.
- `docs/decisions.md` ADR-011: dokumentiert die fail-closed SQLite-Pfad-/Schemaentscheidung, Alternativen, Folgen und Prüfnachweis.
- `.gitignore`: ignoriert SQLite-Hauptdateien sowie `-wal`, `-shm` und `-journal`-Dateien.
- `cmd/server/main_test.go`: Integration des gemeinsamen `openDatabaseWithin`-Startpfads mit Test-Vertrauenswurzel, konfiguriertem Dateinamen samt `?`/Leerzeichen, `PRAGMA database_list`, Modus `0600` und Migration; zusätzlich Ablehnungstests für Symlinks, Hardlinks, nicht reguläre Dateien, gemeinsam zugängliche Verzeichnisse und unsichere Eltern sowie ein Modustest für eine vorhandene Datei.
- `internal/accounts/accounts_test.go`: Tests für fehlende/ungültige/zu kurze Setup-Freigaben, autorisierte einmalige und parallele Ersteinrichtung mit unterschiedlichen E-Mail-Adressen, gleichlange falsche Tokens, UNIQUE-Schranke des `operator_slot`, PRAGMA-Konfiguration bei neuen Verbindungen, Ablehnung alter Schemata ohne eindeutigen `operator_slot`, Login mit 72-Byte-Passwort und Zurückweisung von 73 Bytes, Token-Hashspeicherung, Sitzungsablauf mit Cookie-Löschung, Wiederanmeldung nach Sitzungs-Erstellungsfehler, JSON-Größenlimit, Authentifizierung, Betreiberrechte, getrennte Kontositzungen, Logout-Widerrufsfehler und -Wiederholung samt anschließender Ablehnung des alten Cookies, Eingabevalidierung und wiederholbare Migration. Eine fehlerhafte Logout-Assertion, die nach Logout das Setup- statt des Login-Cookies prüfte, wurde berichtigt.
- Verifikation mit Go 1.23.1 linux/amd64: `gofmt` ohne verbleibende Formatabweichungen, `go mod tidy` erfolgreich, `go test -count=10 -run '^TestSetupCreatesOperatorOnlyOnceConcurrently$' ./internal/accounts` und `go test -count=1 ./...` und `go vet ./...` erfolgreich (`cmd/server` und `internal/accounts`: bestanden), `git diff --check` ohne Befund. `git check-ignore` bestätigte `data/app.sqlite`, `data/app.sqlite-wal` und `data/app.sqlite-shm`.

Reproduzierbarer Prüflauf in dieser Umgebung (Caches bewusst außerhalb des Repositories):

```sh
export PATH=/usr/lib/go-1.23/bin:$PATH
export GOCACHE="$TMPDIR/go-cache" GOMODCACHE="$TMPDIR/go-mod-cache"
export GOPATH="$TMPDIR/go-path" XDG_CONFIG_HOME="$TMPDIR/go-config"
gofmt -w cmd/server/main.go cmd/server/main_test.go internal/accounts/accounts.go internal/accounts/accounts_test.go
go mod tidy
go test -count=10 -run '^TestSetupCreatesOperatorOnlyOnceConcurrently$' ./internal/accounts
go test -count=1 ./...
go vet ./...
git diff --check
git check-ignore -v data/app.sqlite data/app.sqlite-wal data/app.sqlite-shm
```

## Grenzen und nächster Schritt

Nicht auf produktive Daten anwenden und nicht im Heimnetz bereitstellen. K07 ergänzt Projekte, Abschnitte, Eingang, Aufgabenfelder und Labels; Go-Tests und ein isolierter Chromium-Headless-Lauf decken den bisherigen Erfassungsablauf ab. Einzelheiten und Grenzen stehen in [D-12/D-13](../DONE.md). A-01 und W-06 bleiben offen. iPhone-/iPad-, Heimnetz-, HTTPS-, Pi- und Produktivprüfungen wurden nicht ausgeführt. Nur isolierte Testdatenbanken und unabhängige K06-/K07-V2-Schema-Fixtures wurden verwendet; ein produktiver Upgrade-/Restore-Nachweis fehlt. Fehlende, nicht eindeutig oder nur partiell indizierte `operator_slot`-Spalten werden beim Start abgelehnt.

## Aktuelle K08-Fortsetzung

Ergebnis und Befehlsnachweise: [D-15 bis D-18](../DONE.md), Modellentscheidung: [ADR-015](decisions.md#adr-015--additive-unteraufgabenbeziehungen-und-expliziter-abschluss). Die Go-Tests einschließlich V3-Upgrade, Kontobindung, unabhängigen Abschlusses, Persistenz und Rollback sowie fünf Node-Puffertests bestehen. Der vom Nutzer ausgeführte vollständige Hostlauf mit `node tests/workspace-browser.cjs` meldete Chromium 141.0.7390.37 und PASS für K08 und die vorhandenen Regressionen. Das ist ein automatisierter Headless-Nachweis vom Nutzer-Host, kein bestandener Sandbox-/Pi-/iOS-Gerätelauf.

Der Chromium-Test startet die unveränderte Produktionsbinary. In der aktuellen Sandbox erscheint `/tmp` als UID 65534; die produktive Vertrauenskette lehnt diese Vorfahren zu Recht ab. Beide bisherigen Sandbox-Browserläufe stoppten vor der ersten Assertion. Der anschließende vom Nutzer ausgeführte Host-Lauf startete Chromium 141.0.7390.37 und erreichte die Oberfläche, scheiterte dann aber an `getByText('Erste Aufgabe')`: Titel in Elternauswahl und Aufgabenliste. Die Prüfungen von Aufgabeninhalten sind jetzt auf `#list` begrenzt; die Elternoption wird separat ausdrücklich geprüft. Nach der Selektorkorrektur erreichte der folgende Host-Lauf den Abschluss-/Recovery-Test, brach aber mit `route.fulfill: Route is already handled!` ab. Dies kann ein Folgefehler beim Aufräumen sein; der ursprüngliche Fehler ist aus diesem Stack nicht gesichert. Beide dort verzögerten PATCH-Antworten sind deshalb auf Fetch-Puffer umgestellt, einschließlich frühzeitiger Fehlerbeobachtung und gezielten Abwartens der Abschlussfunktion. Fünf Node-Unit-Tests des Puffers bestehen. Der anschließende vollständige Nutzer-Hostlauf bestand (D-18); die fehlgeschlagenen Vorläufe bleiben in D-16/D-17 dokumentiert. Installation mit privatem npm-Cache und Browserdownload ist inzwischen gelungen. Pfadprüfung nicht lockern und keine produktiven Daten einsetzen.

**Wiederholung des Nachweises bei Bedarf:** Nach Änderungen am Server die Binary neu bauen; bei reinen Testskriptänderungen war für D-18 kein Neubau erforderlich. Der neue Helfer `tests/completion-buffer.cjs` gehört zum Testskript; `node --test tests/completion-buffer.test.cjs` prüft ihn separat, aber nicht die App-Recovery. Ein durch den abrupten Node-Abbruch möglicherweise verbliebener Testserver darf nur anhand seines exakten temporären Binary-Pfads beendet werden; keine allgemeinen Prozessmuster verwenden. Die Browser-Abhängigkeiten, Browserinstallation und frisch gebaute Binary liegen im temporären Sitzungsverzeichnis unter `browser-work/` und `playwright-browsers/`. Auf dem Host `TMPDIR` auf dieses bestehende Sitzungsverzeichnis setzen, `NODE_PATH="$TMPDIR/browser-work/node_modules"`, `PLAYWRIGHT_BROWSERS_PATH="$TMPDIR/playwright-browsers"` und `APP_SERVER_BIN="$TMPDIR/browser-work/server"` exportieren und `node tests/workspace-browser.cjs` im Worktree ausführen. Es werden ausschließlich eine frisch angelegte isolierte Datenbank und Loopback verwendet. Temporäre Artefakte enden mit der Sitzung; nach deren Ende gemäß README neu installieren/bauen.

## Aktuelle K09-Fortsetzung

[Q-05](open-questions.md#q-05--haupt--und-unteraufgaben-im-board-verschieben) ist mit Ja bestätigt: nur die Hauptaufgabe und alle Nachfahren gemeinsam zwischen Abschnitten verschieben; Erledigungszustände bleiben unabhängig. [ADR-016](decisions.md#adr-016--projektboard-und-atomarer-abschnittswechsel-ganzer-aufgabengruppen) dokumentiert den implementierten Vertrag. Projekt-/Eingangsfilter, Liste/Board, Abschnittsspalten und das ausdrücklich ausgelöste Gruppenmenü sind ergänzt. Keine neue Datenbankmigration.

**Bestanden:** Go 1.23.1 linux/amd64: vollständige Suite, neue Gruppen-/Legacy-/Konkurrenztests fünffach, Vet, Formatierung und Build; sechs Node-Puffertests sowie Skript-/Inline-Syntax. Der Backend-Checkpoint und die damals noch ausstehenden Browserfälle stehen in D-20. Der frühere K08-PASS D-18 ist kein K09-Nachweis. D-21 ergänzt den Recovery-Fall: Beide Antwortreihenfolgen sind in einem isolierten JS-Kontrollflusstest geprüft, nicht im Browser. Der Sandbox-Lauf stoppte vor der ersten Browserprüfung an der unveränderten Datenbank-Pfadprüfung.

**Hostnachweis:** Der vom Nutzer gemeldete Lauf mit Chromium 141.0.7390.37 bestand mit Exitcode 0 (D-22). Verwendeter Pfad: `$TMPDIR/browser-work/server`; dokumentierter SHA-256 des Builds: `6e5cb205adddc3bfc801bd0b8eee235dcb14093a38b15847ec2098286e80e326`. Das aktuelle Skript ergänzt Gruppenwechsel mit Inhalts-/Statusprüfung, Board-/Listenabgleich, Serverneustart, ohne Abschnitt, verlorene/verspätete Antworten, beide Snapshotreihenfolgen, fachlichen Quell-409 sowie Recovery desselben Kontos und Kontowechsel. Danach wurde K10 abgeschlossen (D-23/D-24). Die lokalen A-03/A-04-Abläufe sind in Chromium geprüft; echte Geräteprüfungen bleiben offen. W-06 und die Produktabnahme bleiben offen. Die Nutzerfreigabe für den K07-/K08-Commit ist mit `ea7fa8e` umgesetzt; weitere Änderungen nicht ohne neue Commitfreigabe stagen oder committen.


## K10 und nächster Schritt

Die V5-Migration, Planungs-API, Bearbeitung, Restaufwandsberechnung und Datumsansichten sind im Arbeitsbaum lokal geprüft. Der vollständige Chromium-Lauf mit der neu gebauten Binary und isolierter Testdatenbank bestand mit Exitcode 0 (D-24). Playwright 1.56.1 und Chromium 141.0.7390.37 wurden aus dem vorhandenen temporären Sitzungsverzeichnis wiederverwendet. Der anschließende K11-Nachweis steht in D-25. A-05 ist im lokalen Chromium-Test abgedeckt. K12 bis K14 sind inzwischen lokal geprüft (D-27 bis D-29). Weiter mit UX-01. Die Auswertung verwendet die wirksamen Restminuten aus K10 und die aktiven Zeitintervalle aus K11. A-06 insgesamt, echte Geräte und Produktivbetrieb sind offen.
