# Plan
Aktuell 28.12.2026 · K12 und K13 lokal umgesetzt (D-27/D-28). Weiter mit K14. Die nachfolgenden Abschnitte beschreiben den Ausgangsstand.


Stand: 20.11.2026. Aktuelle Phase: K06 ist committet; K07-Erfassung ist lokal implementiert und mit Go sowie Headless-Chromium geprüft. K08 ist als lokaler Auftrag implementiert und geprüft: Go-/Node-Nachweise und der vom Nutzer ausgeführte vollständige Chromium-Hostlauf bestehen (D-18). Der gemeinsame K07-/K08-Codecheckpoint ist in `ea7fa8e` committet. Q-05 ist mit Ja bestätigt. K09 Board/Listen und atomarer Abschnittswechsel ganzer Gruppen sind lokal implementiert; Go-/Node-Prüfungen bestehen, die Recovery-Korrektur und die Board-/Listenabläufe sind im vollständigen Nutzer-Hostlauf mit Exitcode 0 geprüft (D-22, ADR-016). K09 bis K11 sind lokal abgeschlossen. D-25 dokumentiert den Tageskalender und die Abnahme der Arbeitsblöcke. K10 ergänzt Aufwand, Wunschtag und Frist mit Go- und Chromium-Nachweisen (D-23/D-24). In der Sandbox bleibt der produktive Serverstart wegen der `/tmp`-Eigentümerprüfung blockiert; daraus folgt keine Geräte- oder Produktivfreigabe. Referenz: [Anforderungen](docs/requirements.md).

## Ziel

Eine eigene, möglichst ohne zusätzliche laufende Dienstkosten betriebene Organisationsapp für den Nutzer und wenige bekannte Personen. Jede Person organisiert zunächst ausschließlich ihre eigenen Aufgaben. Zielhardware: Raspberry Pi 4B, 1 GB RAM, Raspberry Pi OS.

## Etappen

| Etappe | Ergebnis | Freigabekriterium | Status |
|---|---|---|---|
| P0 Anforderungen und Übergabe | Fachregeln und einzeln prüfbare Agentenaufträge | Anforderungen mit Beispielen und Nachweisen verknüpft | Dokumentiert. Q-02 bis Q-04 beantwortet, Q-01 vorläufig bevorzugt |
| P1 Technische Machbarkeit | Heimnetz-HTTPS und Google-Freigabe, Offline-Probe auf Apple-Geräten, Start auf dem Pi sowie SMTP-Probe | G-01 bis G-04 je mit Befund und Umgebung dokumentieren. Lastmessung für die fertige App folgt in P5. | Begonnen. Vier lokale SQLite-Versuche bestanden, Geräte- und Dienstprüfungen offen |
| P2 Fachlicher Kern | Konten, Projekte, Abschnitte, Aufgaben, Unteraufgaben, Notizen, Labels, Aufwand und Datum/Deadline | A-01 bis A-04 sowie relevante Teile A-05/A-08 | Begonnen: K06 in Commit `8c49c2d`. K07: Eingang, Projekte, Abschnitte, Aufgabenfelder und Labels lokal implementiert und in Go sowie Chromium geprüft. K08-Unteraufgaben und unabhängiger Abschluss lokal mit Go, Node und vollständigem Nutzer-Host-Browserlauf geprüft (D-18). W-06 und vollständige A-01/A-03/A-04 bleiben offen; keine Geräte- oder Produktivfreigabe. |
| P3 Planung und Ansichten | Listen, Board, Kalender, mehrere Arbeitsblöcke, Neuplanung, dezente Warnungen und Wochenübersicht | Vorläufige Blockregeln ausdrücklich berücksichtigen; A-03 bis A-08, A-18 und A-19 | Begonnen: K09-Projektboard mit gemeinsamem Gruppenwechsel lokal implementiert, Backend-/Helfertests bestanden, Host-Browserprüfung bestanden (D-22). K10-Planungsfelder, Restaufwand und Datumsansichten lokal geprüft (D-23/D-24). Arbeitsblöcke und Tageskalender lokal geprüft (D-25). Planungshinweis, Neuplanung und Wochenübersicht offen. |
| P4 Offline und Kalenderabgleich | Lokale Bearbeitung, nachvollziehbare Konflikte, Google-Anbindung | A-09 bis A-12 | Offen |
| P5 Betrieb und Gesamtabnahme | Tages-E-Mail, Backup/Restore, Installation, Updates und Hardwaremessung | A-01 bis A-20 einschließlich der dokumentierten Übergabe in A-17 bestanden | Offen |

Die Etappen sind keine Einschränkung des bestätigten Version-1-Umfangs. Version 1 ist erst nach P5 abgenommen.

Aktuelle Ergänzung: Der Nutzer bevorzugt vorläufig das separate Abhaken von Arbeitsblöcken. Die Aufgabe bleibt davon unabhängig offen oder erledigt. Die einfache Wochenübersicht ist für Version 1 bestätigt (Q-02/R-23): Sie summiert die geplante Dauer bestätigter Blöcke und weist diese entsprechend aus.

## Später

Wiederholungen, Planungsvorschläge, automatische Zeitplanung und Google-Drive-Backups. Anschließend privater VPN-Zugang. Eine öffentliche HTTPS-Erreichbarkeit erfordert eine eigene Sicherheitsbewertung und Priorisierung. Gemeinsame Projekte sind nicht Teil von Version 1.

## Arbeitsstand

Der K06-Kontencheckpoint ist committet und mit Go 1.23.1 automatisiert geprüft. K07 enthält isolierte Projekt-/Aufgabenressourcen und einen lokal geprüften Erfassungsablauf einschließlich Formular- und Sitzungs-Race-Regressionen (D-14), aber noch keinen vollständigen A-01-/A-03-Nachweis. W-21/W-22 halten Integritäts- und verbleibende Sitzungsrisiken offen. K08 ergänzt Unteraufgaben und unabhängigen Abschluss; der lokale Auftrag ist mit Go-/Node-Tests und dem vollständigen Nutzer-Host-Browserlauf abgeschlossen (D-18). Der K07-/K08-Codecheckpoint ist als `ea7fa8e` gespeichert (D-19). Q-05 ist bestätigt und mit ADR-016 als gemeinsamer Gruppenwechsel umgesetzt. Der lokale K09-Auftrag ist mit Backend- und Browsernachweisen abgeschlossen (D-20 bis D-22). K10 ist lokal abgeschlossen (D-23/D-24). K11 ist mit A-05 lokal in Chromium geprüft (D-25). Die Oberfläche öffnet Heute und stellt die Aufgabenerfassung in den Vordergrund (D-26). Nächster Auftrag ist K12 Planungshinweis. Der lokale Fachablauf für A-03/A-04 ist in Chromium geprüft; dies ersetzt keine Geräte- oder Produktabnahme. Der [Fortsetzungspunkt](docs/fortsetzung-k06.md), [TODO](TODO.md) und [DONE](DONE.md) halten Befund und nächsten Schritt fest. Architekturvorschläge bleiben bis zum jeweiligen Nachweis als solche gekennzeichnet.

Die [Agentenaufträge](docs/agentenauftraege.md) zerlegen die Etappen in einzeln abnehmbare Änderungen. [Machbarkeitsproben](docs/machbarkeit.md) führen den Stand der lokalen Versuche und die Prüfschritte für das Heimnetz.
