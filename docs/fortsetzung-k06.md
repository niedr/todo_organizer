# Fortsetzungspunkt: K06-Kontencheckpoint und K07

Stand: 20.11.2026. Der lokale Konten-/Sicherheitscheckpoint ist automatisiert geprüft, aber noch nicht gestaged oder committet; Diff und Testergebnis warten auf Nutzerreview. K06/W-06 bleibt für das Projekt-/Aufgabenmodell und vollständige A-01-Ressourcentrennung offen.

## Arbeitsstand

- Branch: `agent/k06-accounts`; Basiscommit: `6088cf6` (`Add project specification and feasibility probe`).
- Änderungen sind noch nicht committet. Planunterlagen unter `plan/` gehören nicht in den K06-Codecheckpoint.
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

Nicht auf produktive Daten anwenden und nicht im Heimnetz bereitstellen. Es gibt noch keine Projekt-/Aufgabenressourcen. Daher belegt der bestandene Testlauf keine Isolation fremder Projekt- oder Aufgaben-IDs; A-01 und W-06 bleiben dafür offen. Geräte-, Heimnetz-, HTTPS-, Pi- und Produktivprüfungen wurden nicht ausgeführt. Es wurden nur frisch erzeugte Testdatenbanken verwendet; ältere Schemata sind nicht migriert. Fehlende oder nicht eindeutig indizierte `operator_slot`-Spalten werden beim Start abgelehnt.

Nächste Schritte:

1. Diff und Testergebnis dem Nutzer zeigen und Review abwarten.
2. Nicht stagen oder committen, bevor der Nutzer den Commit ausdrücklich freigibt.
3. K07 später beginnen und Projekt-/Aufgaben-Eigentümerschaft samt Zugriffstests für A-01 ergänzen.
