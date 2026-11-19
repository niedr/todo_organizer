# Machbarkeitsprüfung und Protokoll

Stand 19.11.2026. Erste Prüfungen am Windows-Entwicklungsrechner sind ausgeführt. Heimnetz, Pi, Apple-Geräte, externer Datenträger und Testkonten sind eigene Prüfumgebungen.

## Lokal ausgeführt

Aus dem Verzeichnis `app` mit Python 3 den Befehl `python probes/planungsprobe.py` ausführen. Die [Probe](../probes/planungsprobe.py) verwendet vier getrennte temporäre Datenbanken, synthetische Aufgaben und kontrollierte Minutenwerte.

| Versuch | Beobachtetes Ergebnis |
|---|---|
| Tag vormerken, teilweise und vollständig reservieren, Block absagen | Bei zwei Stunden Restaufwand betrug die fehlende Zeit nacheinander 120, 60, 0 und 120 Minuten. Die Deadline behielt ihren Wert. |
| Zwei sich überschneidende Blöcke an der Frist | Vor der Frist standen 100 eindeutige Minuten zur Verfügung. Bei 120 Minuten Aufwand fehlten 20. Bei späterer Auswertung waren noch 60 Minuten verfügbar. |
| Zwei Datenbankverbindungen ändern dieselbe Version | Die veraltete Änderung betraf null Zeilen. Die zuerst gespeicherte Version und der Eintrag für ihre Operations-ID blieben lesbar. Die Konfliktanzeige am Gerät wird in A-10 geprüft. |
| Sicherung während einer offenen Schreibtransaktion | Die isoliert wiederhergestellte Datenbank enthielt den letzten bestätigten Restaufwand von 120 Minuten samt Block. Die Quelle hatte danach 30 Minuten. Integritätsprüfung meldete `ok`. |

Windows 10 x64, Python 3.11.15, SQLite 3.50.4. Vier von vier Versuchen bestanden. Der erste Start scheiterte beim Öffnen der temporären Datenbank. Mit Schreibzugriff auf den temporären Ordner liefen dieselben vier Fälle erfolgreich. Die Probe nutzt die Python-Anbindung an SQLite. G-03 prüft separat den vorgesehenen Go-Treiber auf Raspberry Pi OS. Der lokale Sicherungsversuch nutzt die [SQLite Online Backup API](https://www.sqlite.org/backup.html).

## Protokoll für die Zielumgebung

Je Lauf Datum, Version des Prototyps, Gerät, Betriebssystem, Eingaben, beobachtetes Ergebnis und Fehlerursache festhalten. Für Anbieterprüfungen nur isolierte Testkonten verwenden.

| Prüfung | Durchführung | Erfolgskriterium | Stand |
|---|---|---|---|
| G-01 Heimnetz und Google | DuckDNS-Adresse im LAN auf die interne Adresse auflösen. Zertifikat per DNS-Prüfung erhalten. Im heimischen WLAN mit Computer, iPhone und iPad öffnen. OAuth im Browser durchlaufen, separaten Testkalender lesen und später Token-Erneuerung nachweisen. Verbindung widerrufen und lokale Aufgabe erneut öffnen. | Gültiges Zertifikat auf allen Geräten, richtige Kontozuordnung, erfolgreicher Abgleich und erklärbarer Zustand nach Widerruf. Routerkonfiguration ohne öffentliche Freigabe dokumentiert. | Heimnetz, DuckDNS und Google-Testkonto erforderlich |
| G-02 Offline | Je Apple-Gerät Testseite einmal im Heimnetz laden und aktivierten Offline-Cache prüfen. Flugmodus einschalten und WLAN ausschalten. App schließen, wieder öffnen, Testaufgabe erfassen, ändern, erledigen, erneut öffnen. Wieder ins Heimnetz wechseln. | Gleiche lokale Daten nach Neustart. Für den vollständigen A-09-Lauf erscheinen Operationen genau einmal auf dem Server und dem zweiten Gerät. | iPhone und iPad erforderlich |
| G-03 Raspberry Pi | Auf dem Pi OS-Version, Architektur, verfügbaren RAM und Datenträger erfassen. Passendes vorgebautes Testprogramm starten, Datensatz schreiben und nach Dienstneustart lesen. Spitzenbedarf von Dienst und HTTPS-Prozess getrennt erfassen. | Start, Schreiben und Wiederanlauf gelingen auf Pi 4B/1 GB. Messwerte im Protokoll. | Ziel-Pi erforderlich |
| G-04 Mailweg | Vom Pi eine einzelne Testmail an den vorgesehenen Testempfänger senden. Ankunft und lokalen Zeitstempel erfassen. | Testmail im Postfach. Den späteren Zeitplan und das Wiederholungsverhalten prüft A-13. | SMTP-Zugang und Testpostfach erforderlich |
| A-14/A-15 Betriebsabnahme | Auf anderem Verzeichnis von der externen Festplatte wiederherstellen. Für den Lastlauf 3 Testkonten mit je 1.000 Aufgaben und 2.000 Blöcken anlegen. Pro Konto 100-mal Heute und Kalenderwoche im LAN öffnen. | Technischer Zielvorschlag für den warmen API-Aufruf p95 unter 500 ms. Kein Abbruch wegen Speichermangel. OS- und Dienstspeicher, Fehlerzahl und tatsächliche Antwortzeiten dokumentieren. | Anwendung, Pi und externe Festplatte erforderlich |

Erste Übergabe an einen Agenten ist K01 für den Gerätetest oder K06 für die lokale Entwicklung. Bei einem Gerätebefund die konkrete Alternative nur für die betroffene Komponente bewerten. Stärkere Homelab-Hardware ist als Ausweichziel bereits vorgesehen.
