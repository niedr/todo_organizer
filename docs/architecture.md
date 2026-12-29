# Architekturentwurf

Stand: 19.11.2026. Status: begründeter technischer Vorschlag; noch keine Implementierung oder Messung. Siehe [Entscheidungen](decisions.md).

## Ergänzung zum Betrieb

Der lokale Go-Dienst läuft auch mit [Docker Compose](compose.md). Ein unprivilegierter Prozess bedient die eingebettete Oberfläche und speichert SQLite samt Begleitdateien im Volume. Der veröffentlichte Port bindet an die Loopback-Adresse des Hosts. [ADR-025](decisions.md) beschreibt den Stand und die noch ausstehende Pi-Prüfung.

## Zielaufbau

- Responsive, installierbare Browseroberfläche als PWA. Vorschlag: TypeScript und React mit Vite; statische Produktionsdateien werden vom App-Server ausgeliefert.
- Ein Go-Prozess mit modularer Fachlogik, HTTP-Schnittstelle und persistenten Hintergrundjobs; kein separater Node-Produktionsserver erforderlich.
- SQLite auf lokalem Datenträger, Transaktionen, aktivierte Fremdschlüssel, WAL und eingebettete Migrationen. Vorschlag für den Go-Treiber: modernc.org/sqlite, das Linux ARM und ARM64 unterstützt.
- IndexedDB im Browser für lokale Daten und ausstehende Änderungen. Service Worker für die offline verfügbare Oberfläche. Abgleich bei geöffneter App und wieder erreichbarem Server; keine vorausgesetzte iOS-Hintergrundsynchronisation.
- Caddy vor dem App-Prozess für HTTPS. DuckDNS und DNS-basierte Zertifikatsprüfung als zu erprobender Aufbau. Kein öffentlicher Eingangsport für Version 1.
- Bereitstellung als vorgebaute ARM-/ARM64-Artefakte und systemd-Dienste. Entwicklungs- und Build-Werkzeuge müssen nicht dauerhaft auf dem 1-GB-Pi laufen.

## Fachliche Trennung

Konto → Projekte → Abschnitte → Aufgaben mit Elternbeziehung. Labels sind nutzerbezogen. Notizen und Links hängen an Aufgaben. Geplante Tage, Arbeitsblöcke, Deadline, ursprüngliche Aufwandsschätzung und verbleibender Aufwand sind unterschiedliche Informationen.

Ein Arbeitsblock verweist auf genau eine Aufgabe oder Unteraufgabe. Die [technische Ausarbeitung](technik-v1.md) legt den Umgang mit Tagesvormerkung, Reservierung, Zeitdeckung, Elternaufwand und überschneidenden Blöcken für die Umsetzung fest.

Eine Hauptaufgabe wird nicht allein durch das letzte erledigte Kind automatisch abgeschlossen. Eine verstrichene Blockzeit beweist nicht, dass gearbeitet wurde. Restaufwand ändert sich nicht allein durch das Verstreichen der Zeit.

Vorläufige Nutzerpräferenz R-22: Ein Arbeitsblock erhält eine eigene, manuell gesetzte Bestätigung unabhängig vom Aufgabenstatus. Ein bestätigter Block schließt die Aufgabe nicht ab und reduziert den Restaufwand nicht automatisch. Aufgabenabschluss bestätigt umgekehrt keine geleistete Arbeitszeit in allen zugehörigen Blöcken. Vergangene unbestätigte Blöcke sind ungeklärt, nicht bewiesenermaßen ungenutzt.

Für die in Version 1 bestätigte Wochenübersicht R-23 müssen geplante Zeit/Dauer und die Bestätigung unterscheidbar bleiben. Der Bestätigungszeitpunkt ist keine tatsächliche Arbeitszeit. Die Ansicht summiert ausschließlich die geplante Dauer bestätigter Blöcke und zeigt die enthaltenen Einträge. Unbestätigte Blöcke und Tageszuweisungen ohne Dauer erzeugen keine bestätigten Stunden; Aufgabenabschluss alleine zählt ebenfalls nicht als Arbeitszeit.

Vorgeschlagene Berechnungsregel für die Umsetzung: Zuordnung einer ganzen Blockdauer zur Woche seines geplanten Beginns in der Profilzeitzone, Wochenbeginn Montag. Späteres Abhaken ändert nicht allein die zugehörige Arbeitswoche. Bestätigung zurücknehmen entfernt den Block aus der Summe; erneutes Bestätigen zählt ihn genau einmal. Der Tages-/Wochenwechsel eines Blocks wird damit ohne anteilige Aufteilung behandelt. Diese Berechnungsdetails sind ein technischer Default; der vom Nutzer bestätigte Umfang ist die einfache Übersicht in Version 1. Keine Ist-Zeiterfassung aus Kalenderdaten erfinden.

Datumswerte ohne Uhrzeit bleiben Kalendertage. Zeitfenster verwenden lokale Uhrzeit und IANA-Zeitzone; Transport/Jobs können zusätzlich UTC verwenden. Sommerzeit und Tageswechsel gehören zu den Pflichtprüfungen.

## Schnittstellen und Abgleich

Die technische Ausarbeitung beschreibt die erste versionierte JSON-HTTP-Schnittstelle für Anmeldung, Schreiboperationen, Abgleich und die Kalenderverbindung. Jeder Umsetzungsschritt ergänzt das verbundene Fachbeispiel um einen ausführbaren Vertragstest.

Browseränderungen tragen eine eindeutige Operations-ID und die gelesene Basisversion. Serveränderungen sind transaktional und über einen fortsetzbaren Änderungscursor einschließlich Löschmarkierungen abrufbar. Wiederholte Übertragung darf keine Duplikate erzeugen. Konflikte erhalten beide Varianten bis zur Nutzerentscheidung. Nicht mehr gültige Anmeldung darf keine Offline-Entwürfe vernichten.

Jeder Zugriff ist an das eigene Konto gebunden; IDs allein verleihen keinen Zugriff. Lokale Browserdaten verschiedener Konten dürfen sich nicht vermischen. Zugangsdaten und Kalender-Tokens werden serverseitig geschützt, nicht im Repository aufbewahrt.

## Google Kalender

Vorschlag für Version 1: ein optional verbundenes Google-Konto je App-Konto. Bestehende, ausgewählte Kalender liefern Termine zur Anzeige. Ein separater von der App verwalteter Kalender enthält die eigenen Arbeitsblöcke und Fristeinträge. Ein Arbeitsblock verweist auf seine Block-ID, der Fristeintrag auf die Deadline der Aufgabe. Damit kann derselbe Abgleich beide Einträge unabhängig aktualisieren.

Zeitänderungen an App-Blöcken werden in beide Richtungen abgeglichen. Verknüpfungen, Anbieterversionen, Wiederholungsversuche und Konflikte werden persistent gespeichert. Löschung eines externen Blocks darf nicht stillschweigend die zugehörige Aufgabe löschen. Die App leitet ihre eigene Erinnerung direkt aus der Deadline ab. Die Google-Verbindung dient der zusätzlichen Zustellung über den Kalender. Der Fristeintrag reserviert fachlich keine Arbeitszeit und geht weder in die Wochenstunden noch in die Zeitdeckung vor der Deadline ein.

Für den Heimnetzbetrieb nutzt der Pi ausgehende Abfragen statt eines öffentlich erreichbaren Webhooks. Vorgeschlagener Aktualisierungstakt: bis zu fünf Minuten bei erreichbaren Diensten; manuelle Aktualisierung zusätzlich. Anbieterlimits, abgelaufene Berechtigungen und Datenstand werden sichtbar behandelt.

## E-Mail und Sicherungen

- Täglicher Versand über einen konfigurierten SMTP-Zugang. Vorschlag: pro Nutzer einstellbare Uhrzeit, Startwert 07:00 in der Profilzeitzone. Zusammenfassung von heutigem Plan, neu einzuplanender Arbeit und anstehenden/überfälligen Deadlines.
- Täglicher konsistenter Datenbanksnapshot auf die externe Festplatte, mit Schema-/Versionsangabe und Prüfsumme. Nicht bloß die laufende Datenbankdatei kopieren.
- Fehlender Datenträger oder fehlgeschlagene Sicherung wird sichtbar; ein leeres Mount-Verzeichnis darf nicht als erfolgreiche externe Sicherung gelten.
- Wiederherstellung zunächst isoliert testen. Benötigte Schlüssel und Konfiguration, ihre sichere Aufbewahrung und der Wiederanlauf sind Teil des Restore-Konzepts.

## Vorgeschlagene Defaults und Prüfgrenzen

Deutsch, Wochenbeginn Montag, zunächst Europe/Budapest als anpassbare Profilzeitzone. Diese Defaults sind technische Vorschläge, keine zusätzlichen Interviewzusagen. Für lokale Konten gilt die bestätigte direkte Registrierung im Heimnetz nach einmaliger Einrichtung des Betreiberkontos (R-01, ADR-023).

Ressourcen- und Leistungsgrenzen werden anhand eines festgelegten Testdatensatzes auf dem echten Pi gemessen. Die Eignung für 1 GB RAM ist ein Abnahmekriterium und noch nicht bewiesen. Siehe G-01 bis G-04 und A-15.
