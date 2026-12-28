# Plan

Stand: 20.11.2026. Aktuelle Phase: K06-Konten-/Sicherheitscheckpoint implementiert und geprüft; Review vor Commit. Referenz: [Anforderungen](docs/requirements.md).

## Ziel

Eine eigene, möglichst ohne zusätzliche laufende Dienstkosten betriebene Organisationsapp für den Nutzer und wenige bekannte Personen. Jede Person organisiert zunächst ausschließlich ihre eigenen Aufgaben. Zielhardware: Raspberry Pi 4B, 1 GB RAM, Raspberry Pi OS.

## Etappen

| Etappe | Ergebnis | Freigabekriterium | Status |
|---|---|---|---|
| P0 Anforderungen und Übergabe | Fachregeln und einzeln prüfbare Agentenaufträge | Anforderungen mit Beispielen und Nachweisen verknüpft | Dokumentiert. Q-02 bis Q-04 beantwortet, Q-01 vorläufig bevorzugt |
| P1 Technische Machbarkeit | Heimnetz-HTTPS und Google-Freigabe, Offline-Probe auf Apple-Geräten, Start auf dem Pi sowie SMTP-Probe | G-01 bis G-04 je mit Befund und Umgebung dokumentieren. Lastmessung für die fertige App folgt in P5. | Begonnen. Vier lokale SQLite-Versuche bestanden, Geräte- und Dienstprüfungen offen |
| P2 Fachlicher Kern | Konten, Projekte, Abschnitte, Aufgaben, Unteraufgaben, Notizen, Labels, Aufwand und Datum/Deadline | A-01 bis A-04 sowie relevante Teile A-05/A-08 | Begonnen: K06-Konten-/Sicherheitscheckpoint formatiert/verifiziert (Go 1.23.1, `go test -count=1 ./...` bestanden; paralleler Setup-Test mit eindeutigen E-Mails, SQLite-Pragma-Verbindungswechsel, geschütztem Dateipfad und Schema-Ablehnung); W-06 bleibt für Projekte/Aufgaben und vollständige A-01-Isolation offen. Diff/Testergebnis wartet auf Nutzerreview, kein Commit |
| P3 Planung und Ansichten | Listen, Board, Kalender, mehrere Arbeitsblöcke, Neuplanung, dezente Warnungen und Wochenübersicht | Vorläufige Blockregeln ausdrücklich berücksichtigen; A-03 bis A-08, A-18 und A-19 | Offen |
| P4 Offline und Kalenderabgleich | Lokale Bearbeitung, nachvollziehbare Konflikte, Google-Anbindung | A-09 bis A-12 | Offen |
| P5 Betrieb und Gesamtabnahme | Tages-E-Mail, Backup/Restore, Installation, Updates und Hardwaremessung | A-01 bis A-20 einschließlich der dokumentierten Übergabe in A-17 bestanden | Offen |

Die Etappen sind keine Einschränkung des bestätigten Version-1-Umfangs. Version 1 ist erst nach P5 abgenommen.

Aktuelle Ergänzung: Der Nutzer bevorzugt vorläufig das separate Abhaken von Arbeitsblöcken. Die Aufgabe bleibt davon unabhängig offen oder erledigt. Die einfache Wochenübersicht ist für Version 1 bestätigt (Q-02/R-23): Sie summiert die geplante Dauer bestätigter Blöcke und weist diese entsprechend aus.

## Später

Wiederholungen, Planungsvorschläge, automatische Zeitplanung und Google-Drive-Backups. Anschließend privater VPN-Zugang. Eine öffentliche HTTPS-Erreichbarkeit erfordert eine eigene Sicherheitsbewertung und Priorisierung. Gemeinsame Projekte sind nicht Teil von Version 1.

## Arbeitsstand

Der erste lokale K06-Kontencheckpoint ist mit Go 1.23.1 formatiert und automatisiert geprüft. W-06 und A-01 bleiben offen, bis Projekte/Aufgaben und deren Fremdzugriffsschutz umgesetzt und getestet sind. Der [Fortsetzungspunkt](docs/fortsetzung-k06.md), [TODO](TODO.md) und [DONE](DONE.md) halten Befund und K07-Nächsten Schritt fest. Architekturvorschläge bleiben bis zum jeweiligen Nachweis als solche gekennzeichnet.

Die [Agentenaufträge](docs/agentenauftraege.md) zerlegen die Etappen in einzeln abnehmbare Änderungen. [Machbarkeitsproben](docs/machbarkeit.md) führen den Stand der lokalen Versuche und die Prüfschritte für das Heimnetz.
