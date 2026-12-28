# Kleine Aufträge für die Umsetzung

Stand 20.11.2026. K06 ist teilweise umgesetzt, K07 als lokaler Erfassungsauftrag abgeschlossen (D-13); vollständige A-01/A-03 bleiben offen. K08 ist als lokaler Auftrag mit Go-/Node-Tests und vollständigem Nutzer-Host-Browserlauf abgeschlossen (D-18). K09 ist nach bestätigter Q-05 mit Backend- und vollständigem Host-Browsernachweis lokal abgeschlossen (D-20 bis D-22). K10 Aufwand, Wunschtag und Frist ist lokal abgeschlossen (D-23/D-24). K11 ist lokal mit A-05 in Chromium geprüft (D-25). K12 bis K14 sind lokal geprüft (D-27 bis D-29). Weiter mit K15. Geräte- und Produktabnahme bleiben separat. Eine Zeile ist eine einzeln abnehmbare Änderung. „Nach“ nennt die fachlich erforderlichen Vorgänger. Die Reihenfolge in der Tabelle ist eine mögliche Arbeitsfolge. Geräteschritte können neben den lokalen Änderungen stattfinden.

Ein Agent liest die [Fachregeln](technik-v1.md) und die genannten [Abnahmefälle](acceptance.md), wählt einen freien Auftrag und markiert seine ID im [Todo](../TODO.md) als in Arbeit. Beim Abschluss Ergebnis, Version, ausgeführten Befehl oder Geräteablauf und beobachtetes Ergebnis in [Done](../DONE.md) eintragen. Die größeren W-Pakete schließen, sobald alle zugehörigen K-Aufträge und deren Nachweise vorliegen.

| Auftrag | Nach | Ergebnis und konkreter Abnahmenachweis | Bezug |
|---|---|---|---|
| K01 Pi-Startprobe | – | Minimalen Go-Dienst mit SQLite für die installierte ARM-Variante bauen. Am Pi Zeile schreiben, Dienst neu starten, Zeile lesen, Speicherverbrauch protokollieren. | W-04, G-03, R-15, A-15 |
| K02 Heimnetz-HTTPS | – | Interne Auflösung und Zertifikat einrichten. Adressauflösung, Aufruf von iPhone/iPad/Computer und Konfiguration ohne eingehende Freigabe dokumentieren. | W-03, G-01, R-16/R-17, A-15 |
| K03 Google-Freigabe | K02 | Testkonto verbinden, Testkalender lesen, Zugriff erneuern und widerrufen. Fehlerzustand im lokalen Konto prüfen. | W-03, G-01, R-01/R-12, A-02 |
| K04 Apple-Offlineprobe | K02 | Minimale Testseite mit Service Worker und IndexedDB bereitstellen. Je Gerät offline neu öffnen, Testwert ändern und nach Neustart wieder auslesen. | W-04, G-02, R-02, A-09 |
| K05 Mailweg | – | Vom Pi aus G-04 mit ausdrücklichem Testempfänger durchführen und Empfang dokumentieren. | W-19, R-14, A-13 |
| K06 Lokale Konten | – | Erstmigration, Betreiber-Kontoanlage und Anmeldung. Zwei Nutzer anlegen und Ressourcenzugriffe des jeweils anderen verweigern. | W-06, R-01, A-01 |
| K07 Projekt und Aufgabe | K06 | Studium mit Abschnitten und Eingang erstellen. Aufgaben mit Titel, Notiz, Link, Priorität und Labels über Formular erfassen und nach Neuladen wiederfinden. | W-06/W-07, R-03/R-19/R-20, A-03 |
| K08 Unteraufgaben | K07 | GNSS Ex2 in drei Kinder gliedern. Alle Kinder und danach manuell die Hauptaufgabe erledigen. | W-06, R-08, A-04 |
| K09 Board und Listen | K07 | Hauptkarte mit allen Nachfahren zwischen Abschnitten bewegen (Q-05). Projektliste und Board zeigen danach dieselbe Zuordnung und unabhängigen Abschlusszustände, per Abschnittsmenü auch ohne Drag-and-drop. Einzeln verschiebbare Kinder sind nicht gewählt. | W-07, R-03/R-04, A-03/A-16 |
| K10 Aufwand, Wunschtag und Frist | K08 | Werte getrennt speichern und ändern. Mit zwei Kindern die Regeln für Gesamtaufwand prüfen. Heute, kommende Tage und Projektliste zeigen die jeweilige Auswahl. | W-06/W-07, R-04/R-06/R-07, A-05/A-06 |
| K11 Reservierungen und Kalender | K10 | Mehrere Blöcke für eine Aufgabe vorab setzen. Heute öffnet den vorbereiteten Ablauf. Einen Block verschieben oder absagen und die anderen Termine prüfen. | W-07/W-08, R-05/R-06, A-05/A-16 |
| K12 Planungshinweis | K11 | „Donnerstag, zwei Stunden“ und „Donnerstag, 10–12 Uhr“ anhand A-08 vergleichen. Überlappung, Fristgrenze und unbekannten Restaufwand prüfen. | W-08, R-10, A-08 |
| K13 Neuplanung und Blockhäkchen | K11 | Über Tageswechsel bestätigte, verpasste und abgesagte Blöcke unterscheiden. Tageswechsel zweimal ausführen, erneut prüfen. | W-08, R-09/R-22, A-07/A-18 |
| K14 Wochenübersicht | K13 | Testwoche aus A-19 anzeigen. Bestätigung widerrufen und erneut setzen. Summen und Einträge gegen Erwartung prüfen. | W-16, R-23, A-19 |
| K15 Deutsche Schnelleingabe | K10, K11 | Gleiche GNSS-Aufgabe per Formular und Freitext inklusive Vorschau erfassen. Reiner Tageswunsch, Zeitblock und Frist ergeben die erwarteten getrennten Felder. | W-07, R-11, A-06 |
| K16 Offline-Schreiben | K07 | Oberfläche lokal öffnen. Neue und geänderte Aufgaben inklusive Operations-ID gemeinsam speichern und nach Offline-Neustart wieder anzeigen. | W-09, R-02, A-09 |
| K17 Geräteabgleich | K11, K16 | Zwei Browserprofile ändern denselben Block. Entwurf bei Konflikt bewahren, beide Varianten zeigen, Nutzerwahl übertragen, dieselbe Operation nochmals senden. | W-09, R-02/R-13, A-09/A-10 |
| K18 Kalender lesen | K03, K11 | Ausgewählten Google-Testkalender mit Änderungen und Löschungen anzeigen. Einen ungültigen Cursor provozieren und den kontrollierten Neuabgleich prüfen. | W-10, R-12, A-02/A-11 |
| K19 Blöcke abgleichen | K17, K18 | Block in der App und in Google verschieben. Erneute Übertragung, konkurrierende Änderungen und externe Löschung am Testkalender prüfen. | W-10, R-12/R-13, A-12 |
| K20 Google-Frist | K18 | Deadline ohne Arbeitsblock als eigenen Eintrag übertragen, Arbeitsblock daneben anlegen. Änderung eines Blocks lässt die Frist bestehen. Google-Erinnerung auf Zielgerät prüfen. | W-10, R-12/R-14, A-11 |
| K21 Erinnerung in der App | K10 | Testuhr über den Vorlauf bewegen und nach dem Öffnen die fällige Erinnerung für eine offene Aufgabe zeigen, auch offline bei bereits geladenen Daten. | W-20, R-14, A-20 |
| K22 Tagesmail | K05, K10, K13 | Testtag mit Frist, Block und verpasster Arbeit versenden. Wiederholung, eindeutigen Fehler und unklare Zustellung getrennt prüfen. | W-11, R-14, A-13 |
| K23 Backup schreiben | K06 | Externes Sicherungsziel prüfen und täglichen verschlüsselten Snapshot erzeugen. Festplatte abziehen und aussagekräftigen Fehler belegen. | W-12, R-18, A-14 |
| K24 Wiederherstellen | K11, K23 | Isolierte Wiederherstellung samt Konten, Aufgabe, Block und Deadline. Beschädigte Sicherung zurückweisen. Neustart anhand der Anleitung wiederholen. | W-12, R-18, A-14 |
| K25 Installation und Last | K01, K11, K17, K24 | Auf dem 1-GB-Pi Installieren, Neustart, Update und Rückweg mit Testdaten durchspielen. Reproduzierbare Last und Zeiten gemäß Machbarkeitsprotokoll messen. | W-13, R-15/R-16, A-15 |
| K26 Gesamtabnahme | K01–K25 | Einen GNSS-Ablauf auf Computer, iPhone und iPad durchspielen. Belege aller A-Fälle für denselben Release prüfen und Restbefunde im Projektstatus vermerken. | W-14, R-21, A-01 bis A-20 |

Der fachliche Kern kann mit K06 lokal beginnen. K01–K05 klären parallel die tatsächlichen Betriebsbedingungen. Eine ausstehende externe Prüfung wird in der Übergabe mit Gerät, Zugang oder Dienst als Voraussetzung benannt. Sie bleibt für die betroffene Freigabe offen.
