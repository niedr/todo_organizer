# Plan

Stand 29.12.2026. K06 teilweise, K07 bis K14 lokal umgesetzt. D-27 bis D-29 dokumentieren Planungshinweis, Neuplanung, vorläufige Blockbestätigung und Wochenübersicht. UX-01 hat eine lokal geprüfte Boardansicht nach Nutzervorlage (D-31). UX-02 ergänzt den lokal geprüften Aufgabendialog (D-32). UX-03 ergänzt den eigenen Erstellungsdialog (D-33). UX-04 ermöglicht nach der Ersteinrichtung die direkte Registrierung ohne Freigabe (D-34/D-35, ADR-023). Neue Passwörter benötigen mindestens sechs Zeichen ohne Emojis. K21 erinnert lokal an Fristen, der A-20-Lauf mit Google steht aus (D-36). Als Nächstes folgen Rückmeldung und Gerätetests unter UX-01. Geräte- und Produktabnahme stehen aus.


## Ziel

Eine eigene, möglichst ohne zusätzliche laufende Dienstkosten betriebene Organisationsapp für den Nutzer und wenige bekannte Personen. Jede Person organisiert zunächst ausschließlich ihre eigenen Aufgaben. Zielhardware: Raspberry Pi 4B, 1 GB RAM, Raspberry Pi OS.

## Etappen

| Etappe | Ergebnis | Freigabekriterium | Status |
|---|---|---|---|
| P0 Anforderungen und Übergabe | Fachregeln und einzeln prüfbare Agentenaufträge | Anforderungen mit Beispielen und Nachweisen verknüpft | Dokumentiert. Q-02 bis Q-04 beantwortet, Q-01 vorläufig bevorzugt |
| P1 Technische Machbarkeit | Heimnetz-HTTPS und Google-Freigabe, Offline-Probe auf Apple-Geräten, Start auf dem Pi sowie SMTP-Probe | G-01 bis G-04 je mit Befund und Umgebung dokumentieren. Lastmessung für die fertige App folgt in P5. | Begonnen. Vier lokale SQLite-Versuche bestanden, Geräte- und Dienstprüfungen offen |
| P2 Fachlicher Kern | Konten, Projekte, Abschnitte, Aufgaben, Unteraufgaben, Notizen, Labels, Aufwand und Datum/Deadline | A-01 bis A-04 sowie relevante Teile A-05/A-08 | Begonnen: K06 in Commit `8c49c2d`. K07: Eingang, Projekte, Abschnitte, Aufgabenfelder und Labels lokal implementiert und in Go sowie Chromium geprüft. K08-Unteraufgaben und unabhängiger Abschluss lokal mit Go, Node und vollständigem Nutzer-Host-Browserlauf geprüft (D-18). W-06 und vollständige A-01/A-03/A-04 bleiben offen; keine Geräte- oder Produktivfreigabe. |
| P3 Planung und Ansichten | Listen, Board, Kalender, mehrere Arbeitsblöcke, Neuplanung, dezente Warnungen und Wochenübersicht | Vorläufige Blockregeln ausdrücklich berücksichtigen; A-03 bis A-08, A-18 und A-19 | Begonnen: K09-Projektboard mit gemeinsamem Gruppenwechsel lokal implementiert, Backend-/Helfertests bestanden, Host-Browserprüfung bestanden (D-22). K10-Planungsfelder, Restaufwand und Datumsansichten lokal geprüft (D-23/D-24). Arbeitsblöcke und Tageskalender lokal geprüft (D-25). K12–K14 lokal geprüft (D-27 bis D-29). K21 Fristerinnerungen ohne verbundenen Kalender lokal geprüft (D-36, R-14, Teilbereich A-20). |
| P4 Offline und Kalenderabgleich | Lokale Bearbeitung, nachvollziehbare Konflikte, Google-Anbindung | A-09 bis A-12 | Offen |
| P5 Betrieb und Gesamtabnahme | Tages-E-Mail, Backup/Restore, Installation, Updates und Hardwaremessung | A-01 bis A-20 einschließlich der dokumentierten Übergabe in A-17 bestanden | Offen |

Die Etappen sind keine Einschränkung des bestätigten Version-1-Umfangs. Version 1 ist erst nach P5 abgenommen.

Aktuelle Ergänzung: Der Nutzer bevorzugt vorläufig das separate Abhaken von Arbeitsblöcken. Die Aufgabe bleibt davon unabhängig offen oder erledigt. Die einfache Wochenübersicht ist für Version 1 bestätigt (Q-02/R-23): Sie summiert die geplante Dauer bestätigter Blöcke und weist diese entsprechend aus.

## Betrieb mit Docker Compose

W-24 ist auf Linux AMD64 lokal umgesetzt und mit isolierten Daten geprüft (D-39, ADR-025). Das ARM64-Programm lief unter QEMU. Als Nächstes folgen die Plattformprüfung W-04 und der Vergleich mit dem nativen Betrieb auf dem Pi 4B mit 1 GB RAM (W-13). Die [Betriebsanleitung](docs/compose.md) enthält den Rückweg über eine separat geprüfte Sicherung.

## Später

W-23 hält die gewünschte Steuerung durch KI-Agenten über API oder MCP fest. Umfang und Priorität sind noch offen.

Wiederholungen, Planungsvorschläge, automatische Zeitplanung und Google-Drive-Backups. Anschließend privater VPN-Zugang. Eine öffentliche HTTPS-Erreichbarkeit erfordert eine eigene Sicherheitsbewertung und Priorisierung. Gemeinsame Projekte sind nicht Teil von Version 1.

## Arbeitsstand

Die [Hosting-Kurzanleitung](HOSTING.md) mit einmaligem Betreiber-Setup wurde auf Linux amd64 geprüft (D-37). Heimnetz-HTTPS und Pi-Nachweis bleiben unter W-03 und W-13 offen.

Der K06-Kontencheckpoint ist committet und mit Go 1.23.1 automatisiert geprüft. K07 enthält isolierte Projekt-/Aufgabenressourcen und einen lokal geprüften Erfassungsablauf einschließlich Formular- und Sitzungs-Race-Regressionen (D-14), aber noch keinen vollständigen A-01-/A-03-Nachweis. W-21/W-22 halten Integritäts- und verbleibende Sitzungsrisiken offen. K08 ergänzt Unteraufgaben und unabhängigen Abschluss; der lokale Auftrag ist mit Go-/Node-Tests und dem vollständigen Nutzer-Host-Browserlauf abgeschlossen (D-18). Der K07-/K08-Codecheckpoint ist als `ea7fa8e` gespeichert (D-19). Q-05 ist bestätigt und mit ADR-016 als gemeinsamer Gruppenwechsel umgesetzt. Der lokale K09-Auftrag ist mit Backend- und Browsernachweisen abgeschlossen (D-20 bis D-22). K10 ist lokal abgeschlossen (D-23/D-24). K11 ist mit A-05 lokal in Chromium geprüft (D-25). Die Oberfläche startet mit Heute. Über die Seitenleiste öffnet ein Projekt direkt sein Board (D-31). K12–K14 siehe D-27 bis D-29. Erstellung und Bearbeitung haben eigene Dialoge (D-32/D-33). Rückmeldung und Gerätetests bleiben in UX-01 offen. Der lokale Fachablauf für A-03/A-04 ist in Chromium geprüft; dies ersetzt keine Geräte- oder Produktabnahme. Der [Fortsetzungspunkt](docs/fortsetzung-k06.md), [TODO](TODO.md) und [DONE](DONE.md) halten Befund und nächsten Schritt fest. Architekturvorschläge bleiben bis zum jeweiligen Nachweis als solche gekennzeichnet.

Die [Agentenaufträge](docs/agentenauftraege.md) zerlegen die Etappen in einzeln abnehmbare Änderungen. [Machbarkeitsproben](docs/machbarkeit.md) führen den Stand der lokalen Versuche und die Prüfschritte für das Heimnetz.
