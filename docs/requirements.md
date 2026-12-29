# Anforderungen und vorläufige Festlegungen

Stand: 29.12.2026. Quelle der folgenden Anforderungen: Antworten des Nutzers im Interview. R-22 ist ausdrücklich eine vorläufige Präferenz. Technische Ergänzungen stehen getrennt in Architektur und Entscheidungen.

## Version 1

| ID | Bestätigtes Verhalten | Abnahme |
|---|---|---|
| R-01 | Für den Nutzer und wenige bekannte Personen; getrennte private Nutzung und eigene Zugangsdaten. Nach der Ersteinrichtung kann sich jeder mit Zugriff auf die App im Heimnetz direkt per E-Mail und Passwort registrieren, ohne Einladung oder Betreiberfreigabe. Neue Passwörter müssen mindestens sechs Zeichen lang sein und dürfen keine Emojis enthalten. Google-Kalender-Verbindung zusätzlich zur lokalen Anmeldung. | A-01, A-02 |
| R-02 | Zunächst Browserapp für Computer, iPhone und iPad. Offline ansehen, erfassen, ändern und erledigen; späterer Geräteabgleich. | A-09, A-10, A-16 |
| R-03 | Eingang, Projekte, Abschnitte, Aufgaben, Unteraufgaben und projektübergreifende Labels. Das bestätigte Uni-Beispiel ist ein Projekt Studium mit Abschnitten je Lehrveranstaltung. | A-03 |
| R-04 | Listen für Eingang, Heute, kommende Tage und Projekte; zusätzlich Board und Kalender. Im Board sind Lehrveranstaltungsabschnitte die Spalten. Hauptaufgabe und sämtliche Unteraufgaben bilden beim Abschnittswechsel eine gemeinsam verschiebbare Einheit; einzelne Kinder werden nicht separat zwischen Spalten verschoben (Q-05). Die Erledigungszustände bleiben unabhängig. | A-03, A-04, A-16 |
| R-05 | Der Nutzer kann Aufgaben und Unteraufgaben einem Tag vormerken und vor dem Arbeitstag in einem oder mehreren konkreten Zeitfenstern einplanen. Heute zeigt die vorbereiteten Blöcke in zeitlicher Reihenfolge. Der Nutzer kann direkt anfangen und bei Bedarf einen Block verschieben oder absagen. | A-05, A-08 |
| R-06 | Verbindliche Deadlines und geplante Bearbeitung getrennt behandeln. Neuplanung darf die Deadline nicht verschieben. | A-05, A-07, A-08 |
| R-07 | Geschätzter Aufwand ist wichtig. Verbleibender Aufwand kann über ein einfaches Feld Noch benötigte Zeit manuell angepasst werden. Keine Arbeitszeitprotokollierung als Voraussetzung. | A-06, A-08, A-18 |
| R-08 | Uni-Abgaben werden als Hauptaufgabe erfasst und gegebenenfalls in Unteraufgaben zerlegt. Nach Erledigung der Unteraufgaben hakt der Nutzer die Hauptaufgabe selbst ab. | A-04, A-18 |
| R-09 | Verpasste Arbeit erscheint heute als neu einzuplanen beziehungsweise neu zuzuteilen. Keine automatische Belegung derselben Uhrzeit am Folgetag. Bestätigte Blöcke werden dabei berücksichtigt; siehe vorläufige Festlegung R-22. Eine fehlende Bestätigung beweist nicht, dass nicht gearbeitet wurde. | A-07, A-18 |
| R-10 | Dezent warnen, wenn vor einer Deadline zu wenig Arbeitszeit reserviert ist. Ein Wunschtag mit Aufwandsschätzung liefert noch keine reservierten Minuten. Der Hinweis aktualisiert sich bei der Vorausplanung anhand der konkreten Zeitfenster. | A-08 |
| R-11 | Aufgaben über ein Formular erfassen. Titel, Projekt, Priorität und Datumsangaben haben eigene Felder. | A-06 |
| R-12 | Vorhandene Google-Termine in der App sehen. Geplante Aufgabenblöcke übertragen und Zeitverschiebungen in beiden Richtungen übernehmen. Für jede feste Deadline automatisch einen eigenen Eintrag im verbundenen Google Kalender anlegen, auch bei einer Aufgabe ohne Arbeitsblöcke. | A-02, A-11, A-12 |
| R-13 | Bei widersprüchlichen Änderungen auf mehreren Geräten beide Varianten zeigen; der Nutzer entscheidet. | A-10, A-12 |
| R-14 | Die App selbst erinnert an feste Abgabefristen. Diese Erinnerung funktioniert auch ohne Google-Verbindung. Hinzu kommen die tägliche E-Mail-Zusammenfassung und bei verbundenem Kalender die Google-Erinnerung. Für Mitteilungen bei geschlossener App ist Google Kalender in Version 1 akzeptiert. | A-11, A-13, A-20 |
| R-15 | Möglichst keine zusätzlichen laufenden Dienstkosten. Eigene Hardware: Raspberry Pi 4B mit 1 GB RAM und Raspberry Pi OS. | A-15 |
| R-16 | Version 1 nur Heimnetz. Offline-Änderungen unterwegs gleichen sich bei wieder bestehender Verbindung zum Heimserver ab. VPN später, öffentliche Adresse noch später mit Sicherheitsbewertung. | A-09, A-15 |
| R-17 | Keine vorhandene Domain. Kostenloser DuckDNS-Dienst als vorläufige Lösung akzeptiert. Eignung für Heimnetz-HTTPS und Google-Anmeldung der Kalenderanbindung muss geprüft werden. | A-11, A-15 |
| R-18 | Tägliche automatische Backups auf externe Festplatte und geprüfte Wiederherstellung. Google Drive erst später. | A-14 |
| R-19 | Textnotizen und Links reichen; keine Dateianhänge in Version 1. | A-03 |
| R-20 | Bestehende Aufgaben werden neu angelegt; kein Todoist-Import erforderlich. | A-03 |
| R-21 | Projektstatus und Entscheidungsgrundlagen dauerhaft in Dateien halten. Plan, Todo, Done und Agentenregeln; jede Umsetzung muss verifizierbar sein. | A-17 |
| R-22 | Vorläufige Präferenz: Einzelne Arbeitsblöcke lassen sich unabhängig vom Aufgabenabschluss abhaken. Der Aufgabenstatus bleibt das wesentliche Erledigungskriterium. Die Bestätigung verlangt keine Stoppuhr und ändert den Restaufwand nicht automatisch. Nutzer tendiert zu Ja; keine endgültige Festlegung behaupten. | A-07, A-18 |
| R-23 | Eine einfache Wochenübersicht ist bereits in Version 1 enthalten. Sie zeigt je Woche die Summe der geplanten Dauer bestätigter Blöcke sowie die zugehörigen Einträge. Die Bestätigung eines Blocks zählt unabhängig davon, ob die gesamte Aufgabe erledigt ist. Die Stunden werden klar als geplante Dauer bestätigter Blöcke bezeichnet. | A-19 |

## Aussage der Wochenübersicht

Der Nutzer hat die einfache Wochenübersicht nach Erläuterung ihrer Aussage ausdrücklich für Version 1 gewünscht (Q-02). Eine Summe geplanter Dauern bestätigter Blöcke ist keine Messung tatsächlich gearbeiteter Zeit. Echte Ist-Dauern oder eine Stoppuhr sind damit nicht beauftragt. Unbestätigte Blöcke, reine Aufgabenabschlüsse und Tageszuweisungen ohne Blockdauer liefern keine bestätigten Stunden.

## Explizit später

Wiederholungen, Planungsvorschläge und automatische Planung, Google-Drive-Backups, VPN sowie gegebenenfalls öffentliche Erreichbarkeit. Gemeinsame Nutzung von Projekten ist nicht Teil von Version 1.

## Konkretes Uni-Beispiel

- Projekt: Studium.
- Abschnitte aus dem ersten Screenshot: RoboticsFrameworks, DeepLearning, GNSS, AdvPT, FOSS, PSWT und IntroML; außerdem Aufgaben ohne Abschnitt.
- Aufgabe aus dem zweiten Screenshot: GNSS: Ex2 mit Aufgabe 1, Aufgabe 2 und Aufgabe 3 als Unteraufgaben.
- Je nach Größe wird ein Übungsblatt an einem Tag erledigt oder eine längere Nachbereitung über mehrere Tage verteilt.

Die Screenshots belegen die gewünschte Organisationsweise. Andere sichtbare Todoist-Bedienelemente, etwa Kommentare, Standort oder Spracheingabe, sind dadurch nicht automatisch als Anforderungen bestätigt.

## Noch nicht festgelegt

Siehe [offene Punkte](open-questions.md). Insbesondere sind genaue Hierarchietiefe, frei konfigurierbare Filter, Designvarianten und technische Detailregeln nicht durch pauschale Übernahme aus Todoist festgelegt.
