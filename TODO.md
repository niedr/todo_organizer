# Todo

Stand 29.12.2026. Für einzelne Arbeitsaufträge und ihre Vorgänger gelten die [Agentenaufträge](docs/agentenauftraege.md). Die Tabelle bündelt sie pro Ergebnis. Prüfprotokolle stehen in der [Machbarkeitsprüfung](docs/machbarkeit.md).

| ID | Arbeitspaket und Ergebnis | Abhängigkeit | Abschlussnachweis |
|---|---|---|---|
| W-03 | G-01: Heimnetz-Adresse, DuckDNS, Zertifikat und Google-Autorisierung prototypisch prüfen | Nutzerzugänge und Heimnetz verfügbar | Erfolgreicher Verbindungsaufbau auf Computer/iPhone/iPad, OAuth- und Zertifikatsnachweis; keine öffentliche Erreichbarkeit eingerichtet |
| W-04 | G-02/G-03: Offline-Speicherung und Zielplattform prüfen | Echtes iPhone/iPad und Pi verfügbar | Reproduzierbares Offline-Protokoll; OS-Version/Architektur und Startnachweis auf Pi |
| W-05 | Betriebsentscheidungen und konkrete Paketversionen nach den Versuchen ergänzen | W-03/W-04 für den jeweiligen Gerätebefund | Die [technische Ausarbeitung](docs/technik-v1.md) um nachgewiesene Betriebsbedingungen ergänzen. |
| W-06 | Kernmodell, lokale Konten und versionierte Schnittstellen umsetzen | Technischer Entwurf liegt vor, lokaler Einstieg K06 | A-01 bis A-04 sowie Berechtigungs- und Migrationstests. **K06-Konten-/Sicherheitscheckpoint geprüft:** Go 1.23.1 (Linux/amd64); Bootstrap-Freigabe mit `APP_SETUP_TOKEN`, Logout-DB-Fehlerbehandlung und SQLite-Ignore-Regeln umgesetzt. `gofmt`, `go test -count=1 ./...`, `git diff --check` und `git check-ignore` für DB/WAL/SHM bestanden; ein paralleler Setup-Test mit unterschiedlichen E-Mail-Adressen und ein SQL-Test der `operator_slot`-UNIQUE-Constraint belegen den Schutz des Setup-Pfads: genau ein erfolgreicher Operator-Insert mit `operator_slot=1`. Per-Verbindung-Pragmas, escaped Dateipfade, private Datenbankverzeichnisse und Dateirechte vor Migration sind getestet; fehlende/nicht eindeutige `operator_slot`-Schemas werden beim Start abgelehnt. Login mit 72 Byte und Ablehnung von 73 Byte ist getestet. Ältere Schemas bleiben bis zu einer Migration ausdrücklich nicht unterstützt. K06 ist in `8c49c2d` committet. K07 schützt die bisherigen Projekt-/Aufgaben-/Labelressourcen und bindet den lokalen Formularablauf an das erwartete Konto. K08-Unteraufgaben und unabhängiger Abschluss sind lokal geprüft und in DONE abgeschlossen (D-18); Direkte Registrierung und getrennte Aufgabensicht sowie Passwortregeln lokal geprüft (D-34/D-35), vollständige A-01-Isolation und A-04 mit Board bleiben offen. Nachweis: [Fortsetzungspunkt K06](docs/fortsetzung-k06.md), [DONE D-11 bis D-18](DONE.md). |
| W-21 | Integritätsprüfung des bestehenden V3-/V4-Schemas und seiner Daten konkretisieren (R-01; A-01/A-14) | K07, isolierte beschädigte Test-Fixtures | In separaten Tests fehlende bzw. abweichende Indizes, verletzte Fremdschlüssel und SQLite-Integrität untersuchen; dokumentiert ablehnen oder einen geprüften Reparaturpfad samt Sicherung/Restore festlegen. Keine produktiven Daten verwenden. |
| W-22 | Sitzungswechsel zwischen Tabs genauer absichern (R-01; Teilbereich A-01) | K07/ADR-014, überprüfter Sitzungsvertrag | Verspätete erfolgreiche Login-Header und Logout-Retry bei neuer Sitzung desselben Kontos in echten Mehrtab-Tests behandeln; alte Entwürfe schützen und Ausfälle/Abstürze der Koordination berücksichtigen. Keine Gleichsetzung mit der bereits getesteten Kontobindung. |
| UX-01 | Rückmeldung zum Board und Aufgabendialog einholen und Erfassung und Planung auf echten Geräten prüfen (R-01/R-02/R-03/R-04/R-05/R-08/R-11/R-14, A-01/A-03/A-04/A-06/A-16/A-20) | Lokale Oberfläche und isolierte Vorschau aus D-31 bis D-36 | Nutzer prüft Registrierung, Anmeldung, Heute, Fristerinnerungen, Aufgabenerfassung, Projektboard und Umplanung auf Computer, iPhone und iPad. Befunde und Korrekturen mit Geräten und Nachweis dokumentieren. |
| W-07 | Erfassung, Listen, Board und Kalender umsetzen | W-06 | A-03 bis A-06 sowie Erfassen, Ansichtswechsel und Planen aus A-16. Bearbeitung und Erstellung im Dialog lokal geprüft (D-32/D-33); lokaler Boardnachweis siehe D-22, Geräteprüfung noch ergänzen. Die fachliche Warnung aus A-08 gehört zu W-08. |
| W-08 | Lokal umgesetzt (D-27–D-29). Planung im Gesamtsystem verifizieren | W-01, W-07 | A-05 bis A-08 und A-18 einschließlich Sommerzeit und mehrfacher Ausführung; vorläufigen Status von R-22 beachten |
| W-09 | Offline-Warteschlange und Geräteabgleich umsetzen | W-06, W-04 | A-09/A-10; keine verlorenen Entwürfe oder Duplikate |
| W-10 | Google-Kalender-Anbindung und Kalenderkonflikte umsetzen | W-03, W-08, W-09 | A-11/A-12 mit isoliertem Testkalender |
| W-20 | Fristerinnerung im Zusammenspiel mit Google prüfen (R-14, A-20). Lokale Umsetzung und Prüfung ohne Kalender siehe D-36. | W-10, isolierter Testkalender | Dieselbe Frist ohne Arbeitsblock mit und ohne verbundenen Kalender über den Vorlauf bewegen. In beiden Fällen genau eine eigene Erinnerung mit Titel und Frist nachweisen. |
| W-19 | Versandweg auf dem Pi mit einer Testmail prüfen | SMTP-Zugang und Testempfänger des Betreibers | G-04 mit Versandzeit und bestätigtem Empfang protokollieren |
| W-11 | Tageszusammenfassung umsetzen | W-08, W-19 für den echten Versand | A-13 mit lokalem Zeitplan, Wiederholung und Fehlerbehandlung prüfen |
| W-12 | Festplattenbackup und isolierte Wiederherstellung umsetzen | Sicherungsziel, W-06 | A-14 einschließlich fehlender Festplatte und beschädigter Sicherung |
| W-13 | [Lokale Hosting-Anleitung](HOSTING.md) und Betreiber-Setup auf Linux amd64 geprüft (D-37). Installation, Updates, Rückweg und Messung auf 1-GB-Pi ergänzen | W-06 bis W-12, W-16 | A-15; tatsächliche Ressourcenmessungen und Wiederanlauf |
| W-14 | Version 1 vollständig abnehmen | W-13, W-20 | Alle A-xx bestanden; Nachweise, bekannte Grenzen und Versionsstand dokumentiert |

## Späterer Backlog

### W-23 – App über API oder MCP mit KI-Agenten bedienen

- **Ergebnis** – Ein autorisierter Agent kann Aufgaben suchen, lesen, anlegen, bearbeiten, verschieben, erledigen, wieder öffnen und löschen. Projekte, Abschnitte, Labels und Zeitblöcke bei der Planung der Schnittstelle berücksichtigen.
- **Abhängigkeiten** – Kontentrennung und bestehende Workspace-API (W-06/W-07). Vor der Umsetzung klären, ob eine dokumentierte API, ein MCP-Server oder beides gebraucht wird. Kontogebundene, widerrufbare Zugriffe mit getrennten Rechten für Lesen, Schreiben und Löschen vorsehen. Heimnetzgrenze und Löschschutz beibehalten (R-01/R-03/R-16).
- **Abschlussnachweis** – Ein Testagent legt in Konto A eine Aufgabe an, findet, ändert, verschiebt, erledigt, öffnet und löscht sie. Die Oberfläche zeigt die Änderungen. In isolierten Tests bleiben fremde Daten aus Konto B, geschützte Aufgaben und Aktionen ohne passende Rechte oder nach Widerruf gesperrt (A-01/A-03/A-04).

### W-24 – Docker Compose als zusätzliche Installationsvariante

- **Ergebnis** – Multi-Stage-Dockerfile für Linux auf AMD64 und ARM64, `compose.yaml`, `.env.example` ohne Zugangsdaten, Healthcheck und automatischer Neustart. Das gesamte SQLite-Datenverzeichnis liegt auf einem persistenten Volume. [HOSTING.md](HOSTING.md) um Ersteinrichtung, Start, Update und Rückkehr zur vorherigen Version ergänzen.
- **Abhängigkeiten** – Betreiber-Setup und Dateirechte des Go-Dienstes berücksichtigen. Für die Pi-Prüfung die installierte Betriebssystemarchitektur feststellen (W-04) und die Lastmessung mit W-13 abstimmen. Zugriff auf das Heimnetz begrenzen (R-01/R-15/R-16).
- **Abschlussnachweis** – Auf beiden Architekturen ohne lokal installiertes Go starten und Healthcheck prüfen. Mit isolierten Testdaten Betreiberkonto und Aufgabe anlegen. Nach Neustart, Containerwechsel, Update und geprüftem Rückweg Anmeldung und Datenbestand kontrollieren. Auf dem Pi 4B mit 1 GB RAM Speicherbedarf und Antwortzeiten unter gleicher Last mit dem nativen Betrieb vergleichen (A-01/A-15).

### Weitere Ideen

- Wiederkehrende Aufgaben.
- Planungsvorschläge; danach automatische Planung.
- Google Drive als zusätzliches Sicherungsziel.
- Privater VPN-Zugang.
- Öffentliche Erreichbarkeit erst nach gesonderter Sicherheitsbewertung.
- Gemeinsame Projekte und Zuweisungen bei erneut bestätigtem Bedarf.

Der spätere Backlog ist keine zugesagte Implementierungsreihenfolge innerhalb dieser Themen.

Die einfache Wochenübersicht gehört zu Version 1 (W-16/R-23). W-16 ist lokal abgeschlossen (D-29). W-01 und W-15 sind als Dokumentationsarbeit in DONE abgelegt; die Antwort zu W-01 bleibt ausdrücklich vorläufig. Eine Erfassung tatsächlicher Ist-Arbeitszeiten ist weiterhin nicht beauftragt.
