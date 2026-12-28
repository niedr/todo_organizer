# Offene Fragen und Prüfungen

Stand: 19.11.2026. Offene Punkte sind keine stillschweigend getroffenen Entscheidungen.

## Nutzerentscheidungen

### Q-01 — Einzelne Arbeitsblöcke abschließen

**Status:** Vorläufig beantwortet. Nutzeranmerkung c736e3b3-385d-422f-9a7f-7f3ebe9cde40: Der Nutzer ist noch unsicher, tendiert aber dazu, Blöcke einzeln abhaken zu können. Die Erledigung der Aufgabe bleibt für ihn wichtiger; eine mögliche Auswertung der Wochenarbeitszeit macht Blockbestätigungen zusätzlich interessant.

**Beispiel:** GNSS nachbereiten braucht zunächst vier Stunden. Zwei Stunden sind Montag geplant, zwei Mittwoch. Nach dem erfolgreich bearbeiteten Montag bleibt die Gesamtaufgabe offen. Ein eigener Status am Montagsblock könnte verhindern, dass er am Dienstag als verpasst gilt.

**Vorläufige Richtung:** Ein Block kann als abgearbeitet bestätigt werden, während die Aufgabe offen bleibt. Ebenso darf ein Aufgabenabschluss nicht behaupten, alle geplanten Blöcke hätten stattgefunden. Restaufwand bleibt manuell änderbar; eine Blockbestätigung ist keine Stoppuhr oder Ist-Zeitmessung.

**Folge:** Bestätigte Blöcke nicht als verpasst neu einplanen. Bei vergangenen unbestätigten Blöcken ist nur die fehlende Bestätigung bekannt; tatsächlich geleistete Arbeit darf nicht aus fehlenden Häkchen oder verstrichener Zeit abgeleitet werden. Vorläufigen Status bei der Ausarbeitung von A-07 und A-18 bewahren.

### Q-02 — Umfang einer Wochenübersicht

**Status:** Beantwortet. Nutzerantwort: Soll bereits enthalten sein.

**Entscheidung:** Die einfache Wochenübersicht bestätigter Blöcke gehört zu Version 1. Die Frage wurde ausdrücklich für eine Summe geplanter Dauern bestätigter Blöcke gestellt; dies ist der bestätigte Umfang (R-23).

**Aussagegrenze:** Vorhandene geplante Blockdauer und Zeitpunkt der Bestätigung getrennt erhalten. Die Summe geplanter Dauern bestätigter Blöcke muss so benannt werden. Tatsächlich gearbeitete Dauer ist ohne zusätzliche Erfassung unbekannt; eine Bestätigung ist auch kein Beleg für lückenlose Zeiterfassung.

**Folge:** In P3/W-16 umsetzen und mit A-19 prüfen. Die Dokumentation der Entscheidung ist W-15 in DONE; die Funktion selbst ist noch nicht implementiert.

### Q-03 — Eine Abgabe ohne Arbeitsblock in Google Kalender

**Beantwortet.** Bei verbundenem Google Kalender erzeugt eine feste Deadline automatisch einen eigenen Fristeintrag. Die App erinnert zusätzlich selbst an die Abgabe, auch bei Aufgaben ohne Arbeitsblock. Die tägliche Zusammenfassung ist weiterhin vorgesehen. Für Mitteilungen bei geschlossener App ist bislang die Erinnerung über Google Kalender akzeptiert.

„GNSS Ex2“ mit Frist Freitag 18 Uhr und einem separat verschiebbaren Lernblock am Mittwoch ist der Prüffall für R-12/R-14. A-11 prüft den Kalender, A-20 die Erinnerung in der App. Der Nutzer hat keinen festen Erinnerungsvorlauf genannt.

### Q-04 — Tagesplanung und Warnung vor fehlender Zeit

**Beantwortet.** Die eigentliche Planung soll vor dem Arbeitstag stattfinden. „Donnerstag, zwei Stunden“ kann als Entwurf gespeichert werden. Als eingeplante Zeit für die Frist zählen konkrete Arbeitsblöcke mit Beginn und Ende. Beim Öffnen von Heute steht der Ablauf bereits fest. Verschieben und Absagen bleiben für Ausnahmen zugänglich. „Block absagen“ wird im Entwurf als Absage dieses Zeitfensters verstanden. Die Aufgabe und ihre Deadline bleiben bestehen. Siehe ADR-010 sowie A-05 und A-08.

### Q-05 — Haupt- und Unteraufgaben im Board verschieben

**Status:** Beantwortet mit Ja. Der Nutzer hat den Vorschlag bestätigt: Hauptaufgabe und alle Unteraufgaben sind eine gemeinsam verschiebbare Einheit, einzelne Kinder werden nicht separat zwischen Spalten verschoben. Bei der Vorbereitung von K09 nach dem lokalen K07-/K08-Commit `ea7fa8e` festgestellt. Bezug: R-03/R-04/R-08; A-03/A-04/A-16; ADR-015.

K08 übernimmt Projekt und Abschnitt des Elternteils nur beim Anlegen. Es gibt noch keine Funktion zum Verschieben und keine bestätigte Regel, ob ein Teilbaum dieselbe Zuordnung behalten muss.

**Bestätigte Entscheidung:** Hauptaufgabe und sämtliche Unteraufgaben bilden für K09 eine gemeinsam verschiebbare Einheit. Beispiel: Wird „GNSS Ex2“ im Board von GNSS nach DeepLearning verschoben, wechseln alle Kinder und weiteren Nachfahren mit; einzelne Unteraufgaben werden in diesem Modell nicht separat zwischen den Spalten verschoben. Nicht gewählt wurde die Alternative unabhängiger Abschnittszuordnungen von Unteraufgaben, deren Elternbeziehung dann auch über Spalten hinweg verständlich sichtbar bleiben müsste.

Die gemeinsame Einheit ist damit bestätigt. Die entsprechende Regel ist in Liste, Board und kontogebundener Transaktion umzusetzen und zu testen; die Nutzerantwort allein ist noch kein Implementierungsnachweis. Die übrigen bestätigten Abnahmekriterien, insbesondere unabhängiger manueller Abschluss, bleiben unverändert.

## Technische Nachweise

| ID | Zu prüfen | Nachweis für Abschluss | Aktueller Status |
|---|---|---|---|
| G-01 | DuckDNS, internes DNS/Router, HTTPS auf Apple-Geräten und Google-Kalender-Autorisierung zusammen | Reproduzierbarer Heimnetz-Aufbau, akzeptiertes Zertifikat, erfolgreicher Kontoanschluss und Token-Erneuerung; Bedingungen der Google-Konfiguration dokumentiert | Nicht ausgeführt |
| G-02 | Offline-PWA auf echtem iPhone und iPad | Erstladung, offline Neustart, Bearbeitung, erneutes Öffnen und Abgleich ohne Datenverlust; getestete OS-/Browser-Versionen dokumentiert | Nicht ausgeführt |
| G-03 | Raspberry Pi OS und 1-GB-Zielgerät | OS-/CPU-Architektur, Start des Prototyps und dessen Speicherbedarf auf dem Pi protokollieren. A-15 misst später das lauffähige Gesamtsystem unter Last. | Nicht ausgeführt |
| G-04 | E-Mail-Zugang und Versand | Eine Testmail über den vorgesehenen SMTP-Zugang an ein Betreiber-Testkonto zustellen und Empfang belegen. Der Zeitplan der Tagesmail wird in A-13 geprüft. | Nicht ausgeführt |

Die konkreten SMTP-Zugangsdaten, der Festplatten-Mountpunkt und Domain-/Google-Konfiguration werden bei der Einrichtung benötigt. Geheimnisse werden nicht in diesen Dateien abgelegt.

## Übergabe

Die [technische Ausarbeitung](technik-v1.md) enthält Entwurfswerte für Terminangaben, Aufwandssummen, Google-Konflikte, Erinnerungen und Sicherungen. Die [Machbarkeitsprüfung](machbarkeit.md) enthält die ausgeführten lokalen Proben sowie Datensatz und Messziel für den Pi. Für den ursprünglichen lokalen Einstieg war keine weitere Interviewantwort erforderlich. Q-05 zur K09-Verschiebelogik ist inzwischen bestätigt; weitere Nutzerantworten sind für diesen lokalen Schritt nicht erforderlich.
