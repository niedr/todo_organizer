# Architekturentscheidungen

Stand: 19.11.2026. Statuswerte: **Bestätigt**, **Vorläufig bevorzugt**, **Vorgeschlagen**, **Offen**, **Ersetzt**. Ein bestätigter Wunsch ist kein technischer Erfolgsnachweis. Vorläufig bevorzugt bewahrt ausdrücklich die noch bestehende Unsicherheit des Nutzers.

## ADR-001 — Eigene App für getrennte private Nutzung

**Status:** Bestätigt. **Grundlage:** R-01, R-03, R-15, R-16.

**Kontext:** Kosten sparen und persönliche Organisation an Todoist orientieren; wenige weitere bekannte Personen sollen die App ebenfalls getrennt nutzen können.

**Entscheidung:** Lokale Konten, getrennte Daten, eigene Hardware. Pi 4B mit 1 GB RAM und Raspberry Pi OS als Ziel. Heimnetz in Version 1.

**Alternativen:** Einzelbenutzer-App, gemeinsame Teamorganisation oder öffentliches Produkt.

**Folgen:** Kontotrennung muss sofort korrekt sein. Teamfunktionen, Abrechnung und Tariflimits werden nicht aus der Referenzanalyse übernommen. Nachweis: A-01/A-02/A-15.

## ADR-002 — Unabhängige Planung, Deadline und Aufwand

**Status:** Kern bestätigt; separate Blockbestätigung vorläufig bevorzugt, siehe ADR-007. **Grundlage:** R-05 bis R-10, R-22.

**Entscheidung:** Mehrere Arbeitsblöcke je Aufgabe, getrennte Deadline, geschätzter und manuell verbleibender Aufwand. Hauptaufgaben werden manuell abgeschlossen. Verpasste Arbeit kommt in Heute – neu einzuplanen, ohne automatisch einen neuen Uhrzeitslot zu belegen.

**Alternativen:** Ein Termin pro Aufgabe; automatisches Durchplanen; automatische Erledigung anhand verstrichener Zeit.

**Folgen:** Vorläufige Antwort zu Q-01 berücksichtigen. Keine stillschweigende Gleichsetzung von geplant, bearbeitet und erledigt. Nachweis: A-04 bis A-08, A-18.

## ADR-003 — Schlanker Pi-Betrieb und offlinefähige Browseroberfläche

**Status:** Vorgeschlagen. **Grundlage:** R-02, R-15, R-16.

**Vorschlag:** React/TypeScript-PWA, Go-Anwendungsprozess, SQLite, lokale Browserdaten in IndexedDB, systemd-Betrieb mit vorgebauten Artefakten. Konkrete Versionen und Abhängigkeiten beim technischen Prototyp festhalten.

**Alternativen:** Mehrere native Clients; umfangreicher Server mit eigener Datenbankinstanz; ausschließlich online verfügbare Oberfläche.

**Folgen:** Wenige dauerhaft laufende Komponenten. Offline-Konflikte bleiben eine explizite Fachaufgabe. Eignung und Speicherverbrauch sind auf echter Hardware zu beweisen; keine Vorabgarantie. Nachweis: G-02/G-03, A-09/A-10/A-15/A-16.

## ADR-004 — Heimnetz-HTTPS mit DuckDNS

**Status:** Dienst vorläufig vom Nutzer akzeptiert; konkreter Aufbau vorgeschlagen und ungeprüft. **Grundlage:** R-16/R-17.

**Vorschlag:** Kostenlose DuckDNS-Unteradresse, Caddy mit DNS-Zertifikatsprüfung, ausschließlich interne Erreichbarkeit der App. Kontoverbindung zu Google über eine registrierte HTTPS-Rücksprungadresse.

**Alternativen:** Eigene bezahlte Domain; eigene Zertifizierungsstelle mit Vertrauenseinrichtung auf allen Geräten.

**Folgen:** DNS-Auflösung, Routerverhalten, Zertifikatserneuerung und tatsächliche Google-Autorisierung müssen zusammen getestet werden. Veröffentlichen der App ist keine Ersatzlösung für einen fehlgeschlagenen Heimnetztest. Nachweis: G-01, A-11/A-15.

## ADR-005 — Nachvollziehbarer Abgleich statt stiller Überschreibungen

**Status:** Konfliktentscheidung durch Nutzer bestätigt; technische Umsetzung vorgeschlagen. **Grundlage:** R-12/R-13.

**Entscheidung:** Bei widersprüchlichen Änderungen beide Varianten anzeigen und den Nutzer entscheiden lassen.

**Vorschlag:** Versionsprüfung, persistente ausstehende Operationen, wiederholbare Übertragung und ein eigener Google-Kalender für App-Blöcke. Bestehende Google-Termine zunächst zur Anzeige.

**Alternativen:** Letzte Änderung gewinnt ohne Rückfrage; Planung nur innerhalb der App.

**Folgen:** Abgleich braucht klare Zuordnungen und Fehlerzustände. Netzabbrüche oder widerrufene Google-Berechtigungen dürfen keine Aufgaben löschen. Nachweis: A-09 bis A-12.

## ADR-006 — Externe Festplatte als erstes Sicherungsziel

**Status:** Bestätigt; Umsetzung vorgeschlagen. **Grundlage:** R-18.

**Entscheidung:** Tägliche automatische Sicherung auf externe Festplatte; Google Drive später.

**Alternativen:** Nur manueller Export; Google Drive bereits in Version 1.

**Folgen:** Konsistenter Snapshot, verifiziertes Sicherungsziel, Prüfungen auf Beschädigung sowie getestete Wiederherstellung sind erforderlich. Aufbewahrungsdauer, Verschlüsselung und Schlüsselhandhabung werden vor der Backup-Implementierung konkretisiert. Nachweis: A-14.

## ADR-007 — Arbeitsblock und Aufgabenabschluss getrennt bestätigen

**Status:** Vorläufig bevorzugt, noch mit Unsicherheit. **Grundlage:** R-07 bis R-09, R-22; Nutzeranmerkung zu Q-01.

**Kontext:** Ein Lernblock kann stattgefunden haben, obwohl die gesamte Nachbereitung noch nicht erledigt ist. Bestätigte Blöcke bilden außerdem die Grundlage der für Version 1 bestätigten Wochenübersicht (ADR-008).

**Vorläufige Entscheidung:** Einzelne Blöcke separat abhaken können; Aufgabenstatus bleibt unabhängig und wesentlich. Keine automatische Erledigung der Aufgabe oder rechnerische Reduktion des manuell geführten Restaufwands. Umgekehrt bedeutet eine erledigte Aufgabe nicht, dass alle geplanten Blöcke abgearbeitet wurden.

**Alternativen:** Nur Aufgabenabschluss ohne einzelne Blockbestätigung; vollständige Ist-Zeiterfassung. Letztere ist nicht beauftragt.

**Folgen:** Bestätigte Blöcke nicht als verpasst wieder vorlegen. Geplante Dauer, Blockbestätigung und tatsächlich gearbeitete Zeit auseinanderhalten. Wochenübersicht nach ADR-008/R-23 in Version 1 aufnehmen. Nachweis: A-07 und A-18; keine bereits implementierte Zeiterfassung behaupten.

## ADR-008 — Einfache Wochenübersicht in Version 1

**Status:** Aufnahme und Aussage bestätigt; Berechnungsdetails in architecture.md vorgeschlagen. **Grundlage:** R-23; Nutzerantwort zu Q-02.

**Kontext:** Der Nutzer möchte bereits in Version 1 einen Überblick über seine bestätigten Arbeitsblöcke erhalten. Als Grundlage ist deren geplante Dauer bekannt, keine gemessene Ist-Zeit.

**Entscheidung:** Eine Wochenübersicht mit der Summe der geplanten Dauer bestätigter Blöcke und den zugehörigen Einträgen in Version 1 bereitstellen. Ein bestätigter Block zählt auch bei noch offener Aufgabe. Rein geplante, unbestätigte Blöcke und bloße Aufgabenabschlüsse nicht als bestätigte Stunden werten.

**Alternativen:** Übersicht später ergänzen; vollständige Ist-Zeiterfassung. Beauftragt ist die einfache Übersicht jetzt; Ist-Zeiterfassung wurde nicht gewählt.

**Folgen:** Blockstatus und Dauer werden für die Wochenansicht benötigt. Keine stillschweigende Erweiterung um Timer oder verpflichtende Zeitprotokolle. Umsetzung W-16, Nachweis A-19.

## ADR-009 — Abgabefrist mit Kalendereintrag und eigener Erinnerung

Mit Q-03 bestätigt der Nutzer den automatischen Google-Fristeintrag und die zusätzliche eigene Erinnerung der App für Version 1. Beide hängen an der Deadline der Aufgabe. Bei einer offenen Abgabe ohne eingeplante Lernzeit kann die App somit selbst erinnern und bei verbundenem Google-Konto den Fristeintrag übertragen. Das Verschieben eines Lernblocks lässt die Abgabezeit unberührt. Der Zeitpunkt des Hinweises wird in der technischen Ausarbeitung konkretisiert. Belege für die spätere Abnahme liefern A-11 und A-20.

## ADR-010 — Den Arbeitstag im Voraus festlegen

Der Nutzer möchte am geplanten Tag direkt anfangen können. Ein vorgemerkter Tag erleichtert die Vorbereitung. Für die Zeitdeckung gilt die reservierte Blockdauer mit konkreter Start- und Endzeit. Heute öffnet direkt den vorbereiteten Ablauf. Bestätigung nach der Arbeit ist freiwillig. Eine erneute Planfreigabe am Morgen entfällt. Verschieben und Absagen sind ausdrückliche Einzelaktionen für Ausnahmen. Verpasste Arbeit bleibt wie vereinbart unter „Heute – neu einzuplanen“ auffindbar.

**Entwurfsannahme zum Absagen.** Die Aktion „Block absagen“ gibt dieses Zeitfenster frei. Aufgabe, Deadline und weitere Blöcke bestehen fort. Eine Absage allein löst am Folgetag keine erneute Vorlage desselben Blocks aus. Die offene Aufgabe bleibt in ihrem Projekt und ein möglicher Zeitmangel wird wieder sichtbar. Diese Regeln lassen sich mit A-05, A-07 und A-08 prüfen.

## ADR-011 — SQLite-Dateipfad und Schema fail-closed behandeln

**Status:** K06 technische Sicherheitsentscheidung; noch keine Geräte- oder Produktivfreigabe. **Grundlage:** R-01, lokale Konten und Betreiber-Ersteinrichtung.

**Kontext:** Die erstmalige Betreiberanlage hängt von einem eindeutigen SQLite-Schema ab. Datenbankpfade können auf vorhandene Dateien, Symlinks oder für andere lokale Konten erreichbare Verzeichnisse zeigen; SQLite öffnet die Datei über den Pfad erneut.

**Entscheidung:** Vor dem Anlegen fehlender Verzeichnisse vorhandene Pfadkomponenten und deren Eigentümer-/Schreibrechte prüfen; gruppen-/fremdbeschreibbare unsichere Eltern, Symlink-Komponenten sowie nicht reguläre, fremde oder hardgelinkte Datenbankdateien ablehnen. Neu angelegte Verzeichnisse erhalten Modus `0700`, die Datenbankdatei wird vor SQLite-Öffnung auf `0600` gesetzt. SQLite erhält `foreign_keys` und `busy_timeout` über die Verbindungs-URI für jede neue Verbindung; der Pool wird auf eine Verbindung beschränkt. Vorhandene Schemas ohne eindeutigen `accounts.operator_slot` werden beim Start abgelehnt statt implizit migriert.

**Alternativen:** Datenbank nach der Migration chmodden; beliebige Pfade akzeptieren; alte Schemaformen mit `CREATE TABLE IF NOT EXISTS` stillschweigend weiterlaufen lassen; alle Schemaänderungen automatisch migrieren.

**Folgen:** `APP_DB_PATH` muss in einer vertrauenswürdigen Linux-Verzeichnisstruktur liegen; Symlink-Pfade und nicht unterstützte Alt-Datenbanken müssen vor dem Start bereinigt oder durch eine gesonderte geprüfte Migration ersetzt werden. Ein Schemafehler verhindert den Serverstart. Die Prüfung schützt nicht gegen einen Angreifer unter derselben Dienst-UID.

**Prüfnachweis:** Go-Tests prüfen den geöffneten SQLite-Dateipfad über `PRAGMA database_list`, Dateimodus, Symlink-/Dateityp-/Ancestor-Ablehnungen, neue Verbindungen und alte Schemas. Im Sandbox-Test wird die Vertrauenswurzel auf ein privates Testverzeichnis begrenzt; die produktive Eigentümerprüfung bis `/` und der echte Pi-Betrieb bleiben separat zu prüfen.
