# Todo

Stand 20.11.2026. Für einzelne Arbeitsaufträge und ihre Vorgänger gelten die [Agentenaufträge](docs/agentenauftraege.md). Die Tabelle bündelt sie pro Ergebnis. Prüfprotokolle stehen in der [Machbarkeitsprüfung](docs/machbarkeit.md).

| ID | Arbeitspaket und Ergebnis | Abhängigkeit | Abschlussnachweis |
|---|---|---|---|
| W-03 | G-01: Heimnetz-Adresse, DuckDNS, Zertifikat und Google-Autorisierung prototypisch prüfen | Nutzerzugänge und Heimnetz verfügbar | Erfolgreicher Verbindungsaufbau auf Computer/iPhone/iPad, OAuth- und Zertifikatsnachweis; keine öffentliche Erreichbarkeit eingerichtet |
| W-04 | G-02/G-03: Offline-Speicherung und Zielplattform prüfen | Echtes iPhone/iPad und Pi verfügbar | Reproduzierbares Offline-Protokoll; OS-Version/Architektur und Startnachweis auf Pi |
| W-05 | Betriebsentscheidungen und konkrete Paketversionen nach den Versuchen ergänzen | W-03/W-04 für den jeweiligen Gerätebefund | Die [technische Ausarbeitung](docs/technik-v1.md) um nachgewiesene Betriebsbedingungen ergänzen. |
| W-06 | Kernmodell, lokale Konten und versionierte Schnittstellen umsetzen | Technischer Entwurf liegt vor, lokaler Einstieg K06 | A-01 bis A-04 sowie Berechtigungs- und Migrationstests. **K06-Konten-/Sicherheitscheckpoint geprüft:** Go 1.23.1 (Linux/amd64); Bootstrap-Freigabe mit `APP_SETUP_TOKEN`, Logout-DB-Fehlerbehandlung und SQLite-Ignore-Regeln umgesetzt. `gofmt`, `go test -count=1 ./...`, `git diff --check` und `git check-ignore` für DB/WAL/SHM bestanden; ein paralleler Setup-Test mit unterschiedlichen E-Mail-Adressen und ein SQL-Test der `operator_slot`-UNIQUE-Constraint belegen den Schutz des Setup-Pfads: genau ein erfolgreicher Operator-Insert mit `operator_slot=1`. Per-Verbindung-Pragmas, escaped Dateipfade, private Datenbankverzeichnisse und Dateirechte vor Migration sind getestet; fehlende/nicht eindeutige `operator_slot`-Schemas werden beim Start abgelehnt. Login mit 72 Byte und Ablehnung von 73 Byte ist getestet. Ältere Schemas bleiben bis zu einer Migration ausdrücklich nicht unterstützt. K06 ist in `8c49c2d` committet. K07 schützt die bisherigen Projekt-/Aufgaben-/Labelressourcen und bindet den lokalen Formularablauf an das erwartete Konto. K08-Unteraufgaben und unabhängiger Abschluss sind lokal geprüft und in DONE abgeschlossen (D-18); vollständige A-01-Isolation und A-04 mit Board bleiben offen. Nachweis: [Fortsetzungspunkt K06](docs/fortsetzung-k06.md), [DONE D-11 bis D-18](DONE.md). |
| W-21 | Integritätsprüfung des bestehenden V3-/V4-Schemas und seiner Daten konkretisieren (R-01; A-01/A-14) | K07, isolierte beschädigte Test-Fixtures | In separaten Tests fehlende bzw. abweichende Indizes, verletzte Fremdschlüssel und SQLite-Integrität untersuchen; dokumentiert ablehnen oder einen geprüften Reparaturpfad samt Sicherung/Restore festlegen. Keine produktiven Daten verwenden. |
| W-22 | Sitzungswechsel zwischen Tabs genauer absichern (R-01; Teilbereich A-01) | K07/ADR-014, überprüfter Sitzungsvertrag | Verspätete erfolgreiche Login-Header und Logout-Retry bei neuer Sitzung desselben Kontos in echten Mehrtab-Tests behandeln; alte Entwürfe schützen und Ausfälle/Abstürze der Koordination berücksichtigen. Keine Gleichsetzung mit der bereits getesteten Kontobindung. |
| UX-01 | Erfassungs- und Planungsabläufe auf echten Geräten prüfen und anhand der Rückmeldung verbessern (R-02/R-04/R-05; A-16) | Lokale Oberfläche und Beispieldaten aus D-26 | Nutzer prüft Heute, Aufgabenerfassung, Projektboard und Umplanung auf Computer, iPhone und iPad. Befunde und Korrekturen mit Geräten und Nachweis dokumentieren. |
| K12 | Fehlende reservierte Minuten vor einer Frist anzeigen (R-06/R-07/R-10, A-08) | K10 Restaufwand, K11 Arbeitsblöcke (D-25) | Bei 120 Minuten Restaufwand den Wunschtag sowie ein und zwei Stunden Reservierung vergleichen. Absagen, überlappende Intervalle von Eltern und Kindern, Fristgrenze und unbekannten Restwert prüfen. |
| W-07 | Erfassung, Listen, Board und Kalender umsetzen | W-06 | A-03 bis A-06 sowie Erfassen, Ansichtswechsel und Planen aus A-16. Zusatzfelder bestehender Aufgaben änderbar machen; lokaler Boardnachweis siehe D-22, Geräteprüfung noch ergänzen. Die fachliche Warnung aus A-08 gehört zu W-08. |
| W-08 | Aufwand, unabhängige Blockbestätigung, Deadline-Warnungen und Neuplanung umsetzen | W-01, W-07 | A-05 bis A-08 und A-18 einschließlich Sommerzeit und mehrfacher Ausführung; vorläufigen Status von R-22 beachten |
| W-16 | Einfache Wochenübersicht bestätigter Blöcke umsetzen | W-08, W-15 | A-19: korrekte Summe, Zuordnung zur Woche, keine Doppelzählung und klare Bezeichnung als geplante Dauer bestätigter Blöcke |
| W-09 | Offline-Warteschlange und Geräteabgleich umsetzen | W-06, W-04 | A-09/A-10; keine verlorenen Entwürfe oder Duplikate |
| W-10 | Google-Kalender-Anbindung und Kalenderkonflikte umsetzen | W-03, W-08, W-09 | A-11/A-12 mit isoliertem Testkalender |
| W-20 | Eigene Fristerinnerung in der App umsetzen | W-06 für die Deadline, W-07 für die Anzeige | A-20 mit kontrollierter Uhr auch ohne verbundenen Kalender bestehen |
| W-19 | Versandweg auf dem Pi mit einer Testmail prüfen | SMTP-Zugang und Testempfänger des Betreibers | G-04 mit Versandzeit und bestätigtem Empfang protokollieren |
| W-11 | Tageszusammenfassung umsetzen | W-08, W-19 für den echten Versand | A-13 mit lokalem Zeitplan, Wiederholung und Fehlerbehandlung prüfen |
| W-12 | Festplattenbackup und isolierte Wiederherstellung umsetzen | Sicherungsziel, W-06 | A-14 einschließlich fehlender Festplatte und beschädigter Sicherung |
| W-13 | Installation, Updates, Rückweg und Messung auf 1-GB-Pi dokumentieren | W-06 bis W-12, W-16 | A-15; tatsächliche Ressourcenmessungen und Wiederanlauf |
| W-14 | Version 1 vollständig abnehmen | W-13, W-20 | Alle A-xx bestanden; Nachweise, bekannte Grenzen und Versionsstand dokumentiert |

## Späterer Backlog

- Wiederkehrende Aufgaben.
- Planungsvorschläge; danach automatische Planung.
- Google Drive als zusätzliches Sicherungsziel.
- Privater VPN-Zugang.
- Öffentliche Erreichbarkeit erst nach gesonderter Sicherheitsbewertung.
- Gemeinsame Projekte und Zuweisungen bei erneut bestätigtem Bedarf.

Der spätere Backlog ist keine zugesagte Implementierungsreihenfolge innerhalb dieser Themen.

Die einfache Wochenübersicht gehört zu Version 1 (W-16/R-23). W-01 und W-15 sind als Dokumentationsarbeit in DONE abgelegt; die Antwort zu W-01 bleibt ausdrücklich vorläufig. Eine Erfassung tatsächlicher Ist-Arbeitszeiten ist weiterhin nicht beauftragt.
