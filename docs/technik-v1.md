# Technische Ausarbeitung für Version 1

Die Geschäftsregeln aus ADR-002, ADR-007 bis ADR-010 gelten für alle Ansichten. Die konkreten Datenfelder, Rechenregeln, Endpunkte und Betriebswerte unten sind Umsetzungsvorschläge für die Agents. Änderungen an diesen Vorgaben mit einem Beispiel in der passenden Entscheidung begründen.

## Vom Entwurf zum Arbeitstag

| Zustand oder Aktion | Gespeicherte Information | Sichtbares Ergebnis |
|---|---|---|
| Aufgabe erfassen | Eigentümer, Projekt bzw. Eingang, optional Abschnitt, Elternaufgabe, Labels, Notiz, Priorität, gewünschter Tag, Schätzung und Restminuten | Ein gewünschter Tag ist eine Vormerkung. Die Aufgabe kann sofort gespeichert werden. |
| Zeit reservieren | Je Block eine stabile ID, Aufgabe, Beginn, Ende, IANA-Zone und Version. Ende folgt aus Start plus Dauer oder wird explizit gewählt. | Der vorbereitete Tagesplan zeigt konkrete Arbeitsblöcke nach Beginn. Ein Block öffnet direkt Aufgabe, Unteraufgaben und Notiz. |
| Verschieben oder absagen | Verschieben aktualisiert denselben Block. Absagen markiert nur diesen Block als abgesagt. | Tagesplan, reservierte Minuten und Kalenderabgleich aktualisieren sich. Aufgabe und Frist bleiben bestehen. |
| Block bestätigen | Bestätigung unabhängig vom Aufgabenstatus, widerrufbar. | Die Wochenübersicht zählt die geplante Dauer einmal. Der Nutzer kann den Restaufwand bei Bedarf ändern. |
| Aufgabe abschließen | Manueller Abschluss. Künftige offene Reservierungen werden freigegeben, bereits bestätigte Blöcke bleiben in der Wochenübersicht. | Tagesplan und Fristerinnerung für die abgeschlossene Aufgabe entfallen. Bei Wiederöffnung kann der Nutzer neu planen. |
| Tag verpasst | Am lokalen Folgetag abgelaufene, unbestätigte und weiterhin offene Blöcke je Aufgabe zusammenfassen. | „Heute – neu einzuplanen“ zeigt die Ausnahme einmal. Bestätigen, konkret verschieben oder ausdrücklich absagen löst den Eintrag auf. |

Die Tagesansicht startet mit den vorbereiteten Blöcken. Vormerkungen bleiben in der Planung auffindbar. Für das Öffnen oder Bearbeiten einer Aufgabe ist weder eine Bestätigung des Tagesplans noch eine Schätzung erforderlich.

## Zeit und Aufwand rechnen

- Ein Datum ohne Uhrzeit bleibt ein lokaler Kalendertag. Eine Deadline mit Uhrzeit hat eine Zone. Bei einer reinen Datumsfrist ist die exklusive Obergrenze der Beginn des Folgetages in der Profilzeitzone. Sommerzeit über Zeitzonenregeln auflösen. Bei mehrdeutiger lokaler Uhrzeit die beiden Instanzen im Eingabedialog unterscheidbar machen.
- In der Planungsansicht ist die Fehlzeit das Maximum aus null und Restaufwand abzüglich reservierter Minuten bis zur Frist. Reservierte, zeitlich konkrete Intervalle auf den Zeitraum ab Auswertungszeit bis zur Frist beschneiden. Überschneidungen derselben Aufgabe und ihrer Kinder über die Vereinigung der Intervalle zählen. Vormerkungen, Fristeinträge, bestätigte und abgesagte Blöcke tragen null bei. Unbekannter Restaufwand erlaubt keine numerische Warnung. Der Lauf der Uhr erzeugt keinen Planungsdialog in Heute.
- Ausgangswert des Restaufwands ist die erste Schätzung. Für eine Hauptaufgabe gilt ein ausdrücklich eingetragener eigener Restwert als Gesamtwert inklusive Kindern. Fehlt dieser, offene Kinder rekursiv summieren. Enthält die Summe einen unbekannten Restwert, Aufwand als unvollständig kennzeichnen. Einen Block immer über seine eigene ID zählen.
- Deutsche Schnelleingabe lokal auswerten. Beispiel mit kontrollierter Uhr am Mittwoch: „Ex2 morgen 10 Uhr 2h #Studium“ ergibt Titel Ex2 und einen vorgeschlagenen Donnerstagsblock von 10 bis 12 Uhr. „Ex2 morgen #Studium“ ergibt einen vorgemerkten Tag. „Frist Freitag 18 Uhr“ füllt das getrennte Deadline-Feld. Datum, Uhrzeit, Dauer und Projekt vor Speichern korrigierbar anzeigen. Unbekannte Wörter erhalten, mehrdeutige Treffer zur Auswahl lassen.

## Persistenz und Schnittstellen

Der Heimserver führt SQLite als maßgeblichen Datenbestand. Bei jeder Schreiboperation prüft er Konto, Elternbeziehung und Version. Vorgeschlagene HTTP-Schnittstellen unter `/api/v1`:

| Schnittstelle | Eingabe und Ergebnis |
|---|---|
| `POST /session`, `DELETE /session` | Lokale Zugangsdaten prüfen, sichere Sitzung als HttpOnly-Cookie ausstellen oder widerrufen. Passwörter als gesalzene Passwort-Hashes speichern. Konto aus der Sitzung ableiten. |
| `POST /changes` | Eine Operation mit stabiler Operations-ID, Art, Objekt-ID, Basisversion und fachlichen Werten. Transaktion umfasst Prüfung, Datenänderung, Änderungsfolge, gespeichertes Ergebnis und gegebenenfalls Versandauftrag. Identische Wiederholung liefert das erste Ergebnis. Abweichender Inhalt unter derselben ID wird zurückgewiesen. |
| `GET /changes?after=…` | Kontoabhängige Änderungen samt Löschmarkierungen und nächstem Cursor. Bei abgelaufenem Cursor konsistenten Snapshot ausliefern und die lokalen ausstehenden Operationen erneut abgleichen. |
| Versionskonflikt | Antwort 409 mit Basisversion und aktuellem erlaubtem Objektstand. Den lokalen Vorschlag erhalten. Die gewählte Fassung als neue Operation gegen die aktuelle Version senden. |
| `GET /calendar/connect`, `GET /calendar/callback` | Angemeldetes Konto mit zufälligem, kurzlebigem OAuth-Zustand binden. Rücksprungadresse, erlaubte Kalender und widerrufene Autorisierung im G-01-Lauf prüfen. Zugangstokens bleiben auf dem Pi. |

Die Browserdatenbank trennt Konten. Ein lokaler Änderungsschritt schreibt Objekt und Warteschlangeneintrag gemeinsam. Auf dem Heimnetz bei geöffneter App erneut übertragen. Abmelden bei ausstehenden Entwürfen verlangt eine sichtbare Entscheidung, bevor private lokale Daten entfernt werden. Das aktive Konto bestimmt sämtliche Ansichten einschließlich der Wochenübersicht.

## Kalender, Hinweise und Sicherung

Arbeitsblöcke und Deadlines haben getrennte Zuordnungen pro Konto und Kalender. Für einen Fristeintrag in Google den Status „frei“ verwenden. Bei Datum ohne Uhrzeit passt ein ganztägiger Eintrag, bei Uhrzeit ein kurzer Marker ab dem Abgabezeitpunkt. Ein extern verschobener Arbeitsblock folgt der bestätigten Zwei-Wege-Regel. Für eine extern geänderte Frist zunächst den abweichenden Wert zur Übernahme anbieten. Das Löschen eines verknüpften Arbeitsblocks gibt nach erfolgreichem Abgleich dessen Zeit frei. Bei konkurrierender Änderung auf beiden Seiten entscheiden die Nutzer wie in A-12. Im Testkalender die getrennten IDs, Zeitpunkte und Anzahl prüfen. [Google-Ereignisfelder](https://developers.google.com/workspace/calendar/api/v3/reference/events)

Google-Änderungen mit fortsetzbarem Cursor abrufen. Erst nach der letzten erfolgreichen Seite den neuen Cursor übernehmen. Bei ungültigem Token den externen Kalenderbestand neu lesen. Nutzeraufgaben und offene lokale Änderungen bleiben beim Neuabgleich erhalten. [Google-Abgleich](https://developers.google.com/workspace/calendar/api/guides/sync)

Als Startwert für die eigene Fristerinnerung einen Tag Vorlauf vorsehen und den Vorlauf änderbar halten. Sobald die App geöffnet ist, überfällige Erinnerungen für offene Aufgaben nachholen. Technischer Vorschlag für reine Datumsfristen ist 9 Uhr am Vortag. Den Versand der Tagesmail je Konto und lokalem Tag eindeutig protokollieren. Nach eindeutig abgewiesenem Versand erneut versuchen. Bei unklarem Ergebnis nach Annahme durch den Mailserver den Zustand sichtbar machen und unkontrollierte Doppelzustellung vermeiden.

Für die externe Sicherung einen konsistenten SQLite-Snapshot und ein versioniertes Manifest erzeugen. Ziel über erwartete Datenträger-ID prüfen. Erst nach erfolgreicher Prüf- und Lesekontrolle als gültige Sicherung verzeichnen. Vorschlag für den Betrieb sind 14 Tagesstände in einem verschlüsselten Sicherungsarchiv mit separat verwahrtem Wiederherstellungsschlüssel. Zum Restore Daten und nötige Konfiguration in ein isoliertes Verzeichnis lesen, Integrität und Beispielkonten prüfen, externe Versandjobs gesperrt lassen. [SQLite-Sicherung](https://www.sqlite.org/backup.html)
