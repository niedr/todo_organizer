# Eigene Aufgaben- und Organisationsapp

Stand 20.11.2026. Die Anforderungen und die technische Übergabe sind dokumentiert. Erste lokale Machbarkeitsproben sind ausgeführt. Die Produktimplementierung steht aus.

Persönliche Projekt- und Zeitplanung, an Todoist orientiert. Hauptbeispiel ist die Uni-Organisation: Lehrveranstaltungen, Nachbereitung, Lernen und Abgaben.

## Einstieg für spätere Agents

1. [Agentenregeln](AGENTS.md) lesen.
2. [Plan](PLAN.md), [offene Arbeit](TODO.md) und [Erledigtes](DONE.md) prüfen.
3. [Anforderungen](docs/requirements.md), [Architektur](docs/architecture.md) und [Abnahme](docs/acceptance.md) gemeinsam verwenden.
4. [Entscheidungen](docs/decisions.md) und [offene Punkte](docs/open-questions.md) beachten.
5. Einen [Agentenauftrag](docs/agentenauftraege.md) wählen. Die [technischen Verträge](docs/technik-v1.md) und der [Stand der Machbarkeitsprüfung](docs/machbarkeit.md) liefern Eingaben und erwartete Ergebnisse.
6. Für die erste parallele Runde mit Pi gibt es einen [Startablauf mit Worktrees, Aufträgen und Review](docs/pi-start.md).

Dieses Verzeichnis ist der eigenständige Arbeitsbereich für Planung und spätere Implementierung. Die vorhandenen Dateien im übergeordneten Projekt und dessen `sources/` sind Referenzen und bleiben unverändert.

Bestätigte Wünsche, technische Vorschläge und noch unbewiesene Annahmen sind in den Dokumenten ausdrücklich getrennt. Eine geplante Prüfung ist kein bestandener Test.

## Erster Implementierungsschritt: lokale Konten

Das aktuelle Go-Grundgerüst liegt in `cmd/server` und `internal/accounts`. Es ist ein lokaler Entwicklungsstand, keine installierte oder für das Heimnetz freigegebene App. Voraussetzungen sind Go 1.23 oder neuer und Zugriff auf die Go-Modulabhängigkeiten.

```sh
go mod tidy
go test ./...
go run ./cmd/server
```

Der Dienst bindet standardmäßig nur an `127.0.0.1:8080` und legt die Datenbank unter `./data/app.sqlite` an. `APP_DB_PATH` und `APP_ADDR` können für isolierte lokale Tests gesetzt werden. Lege benutzerdefinierte Datenbanken außerhalb des Repositorys in einem privaten Verzeichnis ab. Der Server prüft den vorhandenen Pfad vor dem Anlegen fehlender Verzeichnisse; vorhandene Komponenten müssen root- oder dienstkontoeigen sein, unsichere gruppen-/fremdbeschreibbare Eltern und Symlinks werden zurückgewiesen. Nicht reguläre oder hardgelinkte Datenbankdateien sind unzulässig; fehlende Verzeichnisse entstehen mit `0700`. Die Datenbankdatei wird schon vor der Migration auf `0600` begrenzt. `.gitignore` deckt SQLite-Dateien mit `.sqlite`-Endung und ihre Sidecars ab. Für die einmalige Betreiber-Ersteinrichtung muss `APP_SETUP_TOKEN` vor dem Serverstart mit mindestens 32 Bytes gesetzt (empfohlen: 32 kryptografisch zufällige Bytes, hex-kodiert als 64 Zeichen; der Code prüft die Länge, nicht die Entropie) und derselbe Freigabewert im Header `X-Setup-Token` an `POST /setup` gesendet werden; JSON-Felder sind `email` und `password`. Ohne ausreichend langen serverseitigen oder passenden Freigabewert wird die Einrichtung mit 403 abgelehnt. Sie kann nur einmal erfolgreich ausgeführt werden. Den Freigabewert nur sicher über die Umgebung bereitstellen, nicht im Repository speichern oder protokollieren. Den Header nur über TLS übertragen; bis HTTPS eingerichtet ist, die Ersteinrichtung ausschließlich über `127.0.0.1` ausführen und den Token nicht unverschlüsselt über das LAN senden. Falls nach Anlage des Betreiberkontos ein interner Fehler bei der Sitzungserstellung auftritt, die Einrichtung nicht wiederholen, sondern mit den gewählten Zugangsdaten normal über `POST /session` anmelden. Das erste Konto erhält die Betreiberrolle. Weitere Konten legt der angemeldete Betreiber über `POST /api/v1/accounts` an. Anmeldung und Abmeldung erfolgen über `POST /session` und `DELETE /session`; `GET /api/v1/me` ist ein geschützter Identitätstest. Der Sitzungs-Cookie ist HttpOnly und SameSite=Strict. `APP_COOKIE_SECURE=true` setzt nur das `Secure`-Attribut des Cookies und aktiviert kein TLS. Bis ein HTTPS-Vorderdienst eingerichtet ist, `APP_ADDR` auf Loopback belassen. Ältere Datenbanken ohne `operator_slot` oder ohne dessen eindeutige Indexierung werden von diesem frühen K06-Stand nicht migriert und beim Start mit einem Schemafehler abgelehnt; verwende eine neue lokale Datenbank beziehungsweise erst nach einem geprüften Schema-Upgrade eine ältere.

Der lokale Konten-/Sitzungsstand wurde mit Go 1.23.1 formatiert und automatisiert getestet. Projekte und Aufgaben sind noch nicht implementiert; deren Kontentrennung und damit A-01 bleiben bis K07 offen. Die App ist weder auf Zielgeräten noch im Heimnetz geprüft. Der [Fortsetzungspunkt](docs/fortsetzung-k06.md) hält Prüfergebnis und nächsten Schritt fest.
