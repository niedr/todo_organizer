# Arbeitsanweisungen für Agents

## Ziel und Grenzen

- Arbeite innerhalb dieses `app/`-Verzeichnisses. Beachte zusätzlich die übergeordneten AGENTS.md-Anweisungen.
- Ändere keine synchronisierten Projektdateien und nichts unter dem übergeordneten `sources/`.
- Entwickle die in `docs/requirements.md` bestätigte Version 1. Übernimm nicht pauschal Funktionen oder Architektur aus der Todoist-Referenzanalyse.
- Derzeit ist Dokumentationsarbeit erledigt; es gibt noch keinen App-Code und keine bestandenen App-Tests.

## Vor Arbeitsbeginn

- Lies README, PLAN, TODO, DONE und die verlinkten Fachdokumente.
- Prüfe offene Fragen und den Status der Architekturentscheidungen. `Vorgeschlagen` bedeutet nicht vom Nutzer bestätigt oder technisch bewiesen.
- Stelle dem Nutzer höchstens eine Frage auf einmal. Frage nur nach tatsächlich fehlenden Entscheidungen; erforsche technische Fakten selbst.
- Q-01 ist vorläufig mit Ja beantwortet: Einzelne Blöcke können unabhängig von der Aufgabe bestätigt werden. Bewahre den vorläufigen Status; der Nutzer hat diese Richtung noch mit Unsicherheit beschrieben.
- Die einfache Wochenübersicht ist für Version 1 bestätigt (R-23, Q-02). Sie summiert die geplante Dauer bestätigter Blöcke. Bestätigte Blockdauer ist nicht automatisch tatsächlich gearbeitete Zeit; erfinde keine Zeiterfassung aus Kalenderdaten.

## Nachvollziehbare Umsetzung

- Verknüpfe jede Arbeitseinheit mit einer Anforderung R-xx und den relevanten Abnahmefällen A-xx.
- Jeder TODO-Eintrag braucht Ergebnis, Abhängigkeiten und einen überprüfbaren Abschlussnachweis.
- Halte PLAN, TODO und DONE nach abgeschlossenen Arbeitseinheiten gemeinsam aktuell; der Chat ist kein Ersatz für Projektstatus.
- Verschiebe Arbeit erst nach DONE, wenn ein überprüfbares Ergebnis und sein Nachweis vorliegen. Dokumentation, Implementierung und Verifikation sind unterschiedliche Ergebnisse.
- Halte fehlgeschlagene, übersprungene und nicht ausführbare Prüfungen ausdrücklich fest. Erfinde keine Testergebnisse, Geräteprüfungen, Laufzeiten oder Verbrauchswerte.
- Dokumentiere relevante Architekturänderungen als neue oder ersetzende Entscheidung mit Kontext, Alternativen, Folgen und Prüfnachweis.
- Ergänze sinnvolle Tests für Fachregeln und Integrationen. Unterscheide automatisierte Tests von erforderlichen Prüfungen auf echtem Pi, iPhone und iPad.

## Betriebsregeln

- Version 1 bleibt im Heimnetz. Öffne keine Routerports, aktiviere keine öffentlichen Tunnel und veröffentliche die App nicht im Rahmen einer Routineänderung.
- Nutzerkonten und Daten sind getrennt. Kalenderzugriffe müssen zur jeweiligen Person gehören.
- Speichere Passwörter, Tokens, SMTP-Zugangsdaten und DuckDNS-Schlüssel weder in Dokumentation noch im Repository oder in Standardlogs.
- Nutze isolierte Testdaten und einen Testkalender. Keine Lösch- oder Restore-Tests gegen produktive Nutzerdaten.
- Kostenpflichtige Dienste gehören nicht zum bestätigten Betriebsmodell.
- Sichere bestehende Daten vor Migrationen; prüfe Wiederherstellung und Rückweg vor einer produktiven Umstellung.

## Übergabe

Nenne das konkrete Ergebnis, die tatsächlich ausgeführten Prüfungen, offene Einschränkungen und den nächsten TODO-Eintrag. Verweise auf die aktualisierten Projektdateien.
