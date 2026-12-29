# Eigene Aufgaben- und Organisationsapp

Stand 20.11.2026. Anforderungen und technische Übergabe sind dokumentiert. Lokale Machbarkeitsproben sowie frühe Konten- und Projekt-/Aufgaben-Checkpoints sind umgesetzt. Die vollständige Produktimplementierung steht aus.

Persönliche Projekt- und Zeitplanung, an Todoist orientiert. Hauptbeispiel ist die Uni-Organisation: Lehrveranstaltungen, Nachbereitung, Lernen und Abgaben.

**[Hosting und erster Start](HOSTING.md)** · Docker Compose oder nativer Start, Betreiberkonto und Zugriff im Heimnetz.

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

Das aktuelle Go-Grundgerüst liegt in `cmd/server` und `internal/accounts`. Es ist ein lokaler Entwicklungsstand, keine installierte oder für das Heimnetz freigegebene App. Für den nativen Build brauchst du Go 1.23 oder neuer und Zugriff auf die Go-Modulabhängigkeiten.

```sh
go test ./...
go run ./cmd/server
```

Der Dienst bindet standardmäßig nur an `127.0.0.1:8080` und legt die Datenbank unter `./data/app.sqlite` an. `APP_DB_PATH` und `APP_ADDR` können für isolierte lokale Tests gesetzt werden. Lege benutzerdefinierte Datenbanken außerhalb des Repositorys in einem privaten Verzeichnis ab. Der Server prüft den vorhandenen Pfad vor dem Anlegen fehlender Verzeichnisse; vorhandene Komponenten müssen root- oder dienstkontoeigen sein, unsichere gruppen-/fremdbeschreibbare Eltern und Symlinks werden zurückgewiesen. Nicht reguläre oder hardgelinkte Datenbankdateien sind unzulässig; fehlende Verzeichnisse entstehen mit `0700`. Die Datenbankdatei wird schon vor der Migration auf `0600` begrenzt. `.gitignore` deckt SQLite-Dateien mit `.sqlite`-Endung und ihre Sidecars ab. Für die einmalige Betreiber-Ersteinrichtung muss `APP_SETUP_TOKEN` vor dem Serverstart mit mindestens 32 Bytes gesetzt (empfohlen: 32 kryptografisch zufällige Bytes, hex-kodiert als 64 Zeichen; der Code prüft die Länge, nicht die Entropie) und derselbe Freigabewert im Header `X-Setup-Token` an `POST /setup` gesendet werden; JSON-Felder sind `email` und `password`. Ohne ausreichend langen serverseitigen oder passenden Freigabewert wird die Einrichtung mit 403 abgelehnt. Sie kann nur einmal erfolgreich ausgeführt werden. Den Freigabewert nur sicher über die Umgebung bereitstellen, nicht im Repository speichern oder protokollieren. Den Header nur über TLS übertragen; bis HTTPS eingerichtet ist, die Ersteinrichtung ausschließlich über `127.0.0.1` ausführen und den Token nicht unverschlüsselt über das LAN senden. Falls nach Anlage des Betreiberkontos ein interner Fehler bei der Sitzungserstellung auftritt, die Einrichtung nicht wiederholen, sondern mit den gewählten Zugangsdaten normal über `POST /session` anmelden. Das erste Konto erhält die Betreiberrolle. Weitere Konten können direkt über die Anmeldeseite erstellt werden. Die bestehende Schnittstelle `POST /api/v1/accounts` bleibt dem Betreiber vorbehalten. Anmeldung und Abmeldung erfolgen über `POST /session` und `DELETE /session`; `GET /api/v1/me` ist ein geschützter Identitätstest. Der Sitzungs-Cookie ist HttpOnly und SameSite=Strict. `APP_COOKIE_SECURE=true` setzt nur das `Secure`-Attribut des Cookies und aktiviert kein TLS. Bis ein HTTPS-Vorderdienst eingerichtet ist, `APP_ADDR` auf Loopback belassen. Ältere Datenbanken ohne `operator_slot` oder ohne dessen eindeutige Indexierung werden von diesem frühen K06-Stand nicht migriert und beim Start mit einem Schemafehler abgelehnt; verwende eine neue lokale Datenbank beziehungsweise erst nach einem geprüften Schema-Upgrade eine ältere.

### Eigenes Konto erstellen

Nach der Ersteinrichtung kann jede Person, die die App im Heimnetz erreicht, über „Konto erstellen“ eine eigene E-Mail-Adresse und ein Passwort eingeben. Das Passwort zweimal eingeben und anschließend anmelden. Die App übernimmt dafür die Adresse. Es gibt weder Einladung noch Betreiberfreigabe. Die E-Mail-Adresse dient als Anmeldename und wird nicht per Mail verifiziert. Auch Gäste mit Zugriff auf die App können sich registrieren.

`POST /api/v1/register` akzeptiert ausschließlich die JSON-Felder `email` und `password`. Neue Passwörter brauchen mindestens sechs Zeichen und dürfen keine Emojis enthalten. Ein Umlaut zählt als ein Zeichen. Bei zu langen Eingaben bittet das Formular um Kürzung. Bestehende Passwörter bleiben gültig. Bei Erfolg entsteht ein normales Konto ohne neue Sitzung. Vor Abschluss der Ersteinrichtung antwortet der Server mit 403, bei belegter Adresse mit 409. Siehe [ADR-023](docs/decisions.md#adr-023--direkte-registrierung-im-heimnetz).

Der frühe K07-/K08-Entwicklungsstand stellt unter `/` ein einfaches Online-Formular für Anmeldung, Projekte, Abschnitte, Eingang, Labels und Aufgaben mit Titel, Notiz, Link und Priorität bereit. Vorher muss das Betreiberkonto über `/setup` angelegt werden. Die Oberfläche ergänzt Unteraufgaben mit Elternauswahl sowie unabhängiges Erledigen und Wiederöffnen. K08 ist als lokaler Auftrag mit Go-/Node-Nachweisen und einem vollständig erfolgreichen, vom Nutzer ausgeführten Chromium-Hostlauf geprüft (D-18, siehe Fortsetzungspunkt). K09 ergänzt Projekt-/Eingangsfilter, ein Projektboard mit Abschnittsspalten und ein Menü zum gemeinsamen Verschieben von Hauptaufgabe und allen Kindern. Backend und vollständiger Host-Browserlauf sind lokal geprüft (D-20 bis D-22, ADR-016). UX-02 ergänzt die Bearbeitung der Zusatzfelder. Die JSON-Schnittstellen unter `/api/v1/workspace/` sind vorläufig und ersetzen nicht den späteren Offline-/Abgleichvertrag.

Für direkte API-Aufrufe benötigen alle Workspace-Anfragen und `DELETE /session` den Header `X-Workspace-Account` mit der erwarteten Konto-ID. Die ID steht in der Loginantwort und deren gleichnamigem Header; sie ist keine Authentifizierung. Fehlender Header ergibt 400, eine gültige Sitzung eines anderen Kontos 409. Logout widerruft den zugehörigen Server-Token, löscht aber den Browser-Cookie nicht per Antwortheader; ein ungültiger Cookie bleibt bis zur nächsten Anmeldung oder seinem Ablauf bestehen. Bei einem Kontowechsel in einem anderen Tab sperrt die Oberfläche den alten Entwurf beim nächsten Zugriff und bietet eine ausdrückliche Prüfung desselben Kontos an. Ungespeicherte Entwürfe bleiben nur im geöffneten Tab. Nach einem unklaren Speicherergebnis erst die Liste prüfen: eine bewusste Wiederholung kann Duplikate erzeugen. Verspätete erfolgreiche Loginantworten können den gemeinsamen Cookie weiterhin überschreiben; die gebundene Schreibanfrage verhindert hierbei ein Speichern unter dem falschen Konto, erhält aber nicht die neuere Sitzung. Weitere Grenzen und Prüfnachweise: [ADR-014](docs/decisions.md#adr-014--kontobindung-und-konservative-formular-sitzungszustände), [D-14](DONE.md).

Unteraufgaben werden über `POST /api/v1/workspace/tasks` mit `parent_id` angelegt. Projekt und Abschnitt werden beim Anlegen von der eigenen Elternaufgabe übernommen; beide Felder am besten weglassen. Widersprüchliche explizite Zuordnungen werden mit 400 abgelehnt, fremde oder fehlende Eltern mit 404. Elternbeziehungen sind derzeit nicht nachträglich änderbar. Die Liste und Einzelabfrage liefern `parent_id` und `completed`. `PATCH /api/v1/workspace/tasks/{id}` akzeptiert einen Titel und/oder einen expliziten booleschen Zielwert `completed`; ausgelassene Werte bleiben unverändert, `null` und leere Updates werden abgelehnt. Ein Abschluss oder eine Wiederöffnung ändert keine Eltern- oder Kinderstatus. Nach erfolgreicher Erstellung öffnet der nächste leere Dialog wieder mit „Keine – Hauptaufgabe“. Auch Abschlussänderungen benötigen den Kontobindungsheader; bei unklarer Antwort wird nicht automatisch wiederholt.

Der Server ergänzt beim Start unterstützte K06-/K07-Datenbanken automatisch um Migrationen 2 bis 6. Migration 6 ergänzt die Arbeitsblöcke. Migration 5 ergänzt die optionalen Planungsfelder in einer eigenen Tabelle. Migration 4 fügt nur die Zustandstabelle für Elternbeziehungen und Abschluss hinzu; bestehende Aufgaben ohne Zustandszeile gelten als offene Hauptaufgaben. Der Umbau akzeptiert nur bekannte V2-Tabellendefinitionen und weist unbekannte Abhängigkeiten ab. Der V3-Start prüft die erwarteten Workspace-Tabellendefinitionen; dies ist keine vollständige Datenbank- oder Restore-Prüfung. Nur isolierte Testdaten verwenden; vor einer späteren produktiven Migration sind Backup, Wiederherstellung und Rückweg gesondert zu prüfen. Die lokale Kontentrennung, Migration und ein Chromium-Formularablauf sind automatisiert geprüft; A-01 ist insgesamt offen. Der lokale Board-/Listenablauf für A-03/A-04 ist im Browser nachgewiesen (D-22), nicht auf realen Mobilgeräten. Keine iPhone-/iPad-, Pi-, Heimnetz- oder Produktivprüfung. Siehe [TODO](TODO.md), [DONE](DONE.md) und [Fortsetzungspunkt](docs/fortsetzung-k06.md).

Für Abschnittswechsel innerhalb desselben Projekts dient vorläufig `POST /api/v1/workspace/tasks/{id}/move` mit den erforderlichen String-Feldern `project_id`, `from_section_id` und `section_id`. Leere Abschnitts-IDs bedeuten „Ohne Abschnitt“; fehlende oder NULL-Werte sind ungültig. Der Endpunkt verlangt dieselbe Kontobindung und erlaubt nur Hauptaufgaben. Alle Nachfahren wechseln atomar mit, Inhalte und unabhängige Abschlüsse bleiben erhalten. Geänderte Quelle ergibt 409, fremdes/fehlendes Ziel 404; ein einzelnes Kind kann nicht verschoben werden (400). Projektübergreifendes Verschieben und Eingangszuweisung sind noch nicht Teil dieses lokalen Vertrags. Ein unklarer oder nicht abgeglichener Ausgang sperrt das Verschiebemenü bis zu einem neuen erfolgreichen Listenabruf. Kein automatischer Retry und noch kein vollständiger Offline-/Versionsvertrag.

### Aufwand, Wunschtag und Frist

Die Planungsfelder stehen beim Anlegen und über „Bearbeiten“ in Liste und Board bereit. Schätzung und manuell eingetragener Restwert werden getrennt in ganzen Minuten gespeichert. Ein leerer Wert ist unbekannt, null Minuten sind ein bekannter Wert. Bei einer Aufgabe mit Kindern hat ein eigener Restwert Vorrang. Andernfalls werden offene Kinder rekursiv summiert und unbekannte Beiträge gekennzeichnet.

„Heute“ und „Kommende Tage“ zeigen offene Aufgaben kontoweit nach Wunschtag oder Fristdatum. Heute verwendet den lokalen Kalendertag des Browsers. Eine Frist mit Uhrzeit wird nach dem Kalendertag ihrer eingegebenen Zone angezeigt. Eine Uhrzeit benötigt eine IANA-Zeitzone und einen UTC-Offset. Der Offset macht die beiden Instanzen einer doppelt vorkommenden Uhrzeit unterscheidbar. Für reine Datumsfristen genügt das Datum. Die Projektliste enthält weiterhin alle Aufgaben des Projekts. Unter „Kalender“ einen Tag auswählen und über „Arbeitsblock planen“ eine Aufgabe, Beginn und Dauer festlegen. „Heute“ zeigt die vorbereiteten Blöcke nach Beginn in der Ortszeit des Browsers. Aufklappen zeigt Notiz und Unteraufgaben. „Verschieben“ übernimmt die Dauer, „Absagen“ gibt das einzelne Zeitfenster frei. API-Details stehen in [ADR-017](docs/decisions.md#adr-017--eigene-planungsfelder-pro-aufgabe).

### Fristerinnerungen

Unter **Fristen** in der Seitenleiste stehen die aktuellen Erinnerungen aus allen Projekten. Die Leiste über der aktuellen Ansicht zeigt den Aufgabentitel und die Frist. Ein Klick auf den Titel öffnet die Aufgabe. Erledigen oder Entfernen der Frist nimmt den Hinweis aus der Liste. Ein Wunschtag allein löst keine Erinnerung aus.

Unter **Fristen → Vorlauf einstellen** kannst du beide Vorläufe ändern. Die App erinnert standardmäßig 24 Stunden vor einer Frist mit Uhrzeit. Ohne Uhrzeit erscheint der Hinweis um 9 Uhr Ortszeit am Vortag. Der Browser speichert die Auswahl pro Konto auf diesem Gerät. Ist der Browserspeicher gesperrt, gilt die Auswahl nur für die Sitzung.

Die Erinnerung funktioniert ohne Arbeitsblock oder Google-Konto. Die geöffnete App kann bereits geladene Aufgaben auch ohne Netz prüfen. Verpasste Erinnerungen zu offenen Aufgaben erscheinen beim nächsten Laden. Bei geschlossener App gibt es keine eigene Push-Mitteilung.

### Isolierter Browser-Test

`tests/workspace-browser.cjs` erstellt und entfernt eine eigene Testdatenbank unter `$TMPDIR`, startet den Server nur auf Loopback und benötigt Node.js, Go sowie Playwright/Chromium. Beispiel für eine isolierte Installation (Browserdownload erforderlich):

```sh
mkdir -p "$TMPDIR/browser-work"
npm install --cache "$TMPDIR/npm-cache" --prefix "$TMPDIR/browser-work" --no-save playwright@1.56.1
export PLAYWRIGHT_BROWSERS_PATH="$TMPDIR/playwright-browsers"
"$TMPDIR/browser-work/node_modules/.bin/playwright" install chromium
export NODE_PATH="$TMPDIR/browser-work/node_modules"
export APP_SERVER_BIN="$TMPDIR/browser-work/server"
go build -o "$APP_SERVER_BIN" ./cmd/server
node tests/workspace-browser.cjs
```

Die Testdatenbank durchläuft die unveränderte produktive Pfadprüfung. In einer Sandbox, die `/tmp` als fremde UID (beobachtet: 65534) abbildet, wird der Start deshalb abgelehnt, auch bei privatem Test-Unterverzeichnis. Die Prüfung nicht lockern; den isolierten Lauf dann auf dem Host ausführen. Der erste Nutzer-Hostlauf erreichte die Oberfläche, scheiterte jedoch an einem mehrdeutigen Titel-Selektor (D-16). Nach dessen Korrektur erreichte der nächste Lauf den Abschluss-/Recovery-Test und brach mit `Route is already handled!` ab. Die beiden dort verzögerten PATCH-Antworten werden nun im Tab gepuffert, ohne offene Playwright-Route und ohne Rekonstruktion einer HTTP-204-Antwort. Gezielt erfasste Abschluss-Promises und Fehler werden vor dem Schließen beobachtet; die primäre Fehlermeldung bleibt erhalten. Der anschließende vollständige Nutzer-Hostlauf meldete mit Chromium 141.0.7390.37 PASS für K08 und die bisherigen Regressionen (D-18). Die Fehler und Korrekturen bleiben in D-16/D-17 nachvollziehbar. Nach diesen reinen Testcodekorrekturen war kein Neubau der Server-Binary erforderlich.

`node --test tests/completion-buffer.test.cjs` prüft den serialisierten Puffer unabhängig mit Node.js und echten `Response`-Objekten, ohne Browserinstallation, Server oder Datenbank. Die inzwischen sechs Unit-Tests (zusätzlich gepufferte POST-/JSON-Antwort) ersetzen weder den App-Browserlauf noch einen Cookie-/Recovery-Nachweis. Bei einem abrupten früheren Node-Abbruch kann ein Testserver übrig geblieben sein; gegebenenfalls nur Prozesse mit exakt dem temporären `$APP_SERVER_BIN`-Pfad beenden, keine allgemeinen Go-/Node-Prozesse oder produktiven Dienste.

Der aktuelle K09-Test ergänzt Board/Liste, Gruppenmenüs und Verschiebe-Races. Der vollständige Nutzer-Hostlauf ist mit Chromium 141.0.7390.37 und Exitcode 0 bestanden (D-22). Nach Serveränderungen muss die Test-Binary erneut gebaut werden.

Der Test verwendet Headless-Chromium mit `--no-sandbox` ausschließlich lokal; er ersetzt keine Prüfung auf Zielgeräten. JavaScript aus prüft nur, dass Zugangsdaten nicht in der URL landen, nicht die Benutzbarkeit ohne JavaScript.

### Stand K12 bis K14 (28.12.2026)

Liste und Board weisen auf fehlende reservierte Minuten vor der Frist hin. „Dauer ändern“ verlängert oder verkürzt einzelne offene Blöcke. „Heute“ gruppiert frühere ungeklärte Blöcke zur Neuplanung. Die vorläufige Blockbestätigung ist unabhängig von der Aufgabe. „Woche“ summiert geplante Dauern bestätigter Blöcke nach geplantem Beginn in Browserortszeit. Bestätigungen lassen sich widerrufen und im Tageskalender wieder setzen.

Migration 7 ergänzt den Bestätigungszeitpunkt. Für die Vorschau ausschließlich isolierte Kopien verwenden. Mit den oben beschriebenen Testvariablen startet `node tests/workspace-browser.cjs --planning` die gezielten K11–K14-Prüfungen. Optional verweist CHROME_BIN auf einen lokal installierten Chrome. `node --test tests/*.test.cjs` prüft die Planungsregeln und den Antwortpuffer ohne Browser.

### Projektboard und Seitenleiste

Ein Projekt in der Seitenleiste öffnet das Board. „Aufgabe hinzufügen“ in der Seitenleiste und das mobile Plus öffnen den Erstellungsdialog. Das Plus am Modul wählt auch den Abschnitt vor. Titel eingeben und mit Enter speichern oder „Weitere Details“ öffnen. Escape und × behalten einen angefangenen Entwurf im aktuellen Tab. Beim erneuten Öffnen hat dessen Zuordnung Vorrang. Neuladen und Abmelden verwerfen den Entwurf. Der Aufgabentitel öffnet den Bearbeitungsdialog. Das Dreipunktmenü bietet den schnellen Abschnittswechsel für Hauptaufgaben. Der Kreis schließt eine Aufgabe ab oder öffnet sie wieder. Auf kleinen Bildschirmen öffnet die Menütaste die Navigation.

Mit den Testvariablen aus dem Abschnitt zum Browser-Test prüft `node tests/workspace-browser.cjs --board` das Board bei fünf Fensterbreiten. Der vollständige Browserlauf enthält diesen Test ebenfalls. Schriften und Symbole werden beim Go-Build eingebettet (ADR-021).

### Aufgabendialog

Im Board den Titel, in der Liste „Bearbeiten“ oder im aufgeklappten Arbeitsblock „Aufgabe bearbeiten“ wählen. „Speichern“ übernimmt die Aufgabenfelder samt Projekt, Abschnitt, Labels und Planung gemeinsam. Bei Unteraufgaben bestimmt der übergeordnete Eintrag die Zuordnung. Der Dialog speichert das Abhaken, das Hinzufügen von Unteraufgaben und das Einplanen einzelner Arbeitsblöcke sofort. Abbrechen verwirft nach Rückfrage nur ungespeicherte Eingaben.

Löschen ist endgültig und umfasst die zugehörigen unbestätigten Blöcke. Der Dialog verlangt eine ausdrückliche Bestätigung. Solange eine Aufgabe Kinder oder bestätigte Blöcke hat, bleibt sie geschützt. Für Tests nur isolierte Beispieldaten verwenden. Mit den Browser-Testvariablen führt `node tests/workspace-browser.cjs --editor` den Dialogtest aus.
