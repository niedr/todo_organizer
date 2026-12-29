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

**Prüfnachweis:** Go-Tests prüfen den geöffneten SQLite-Dateipfad über `PRAGMA database_list`, Dateimodus, Symlink-/Dateityp-/Ancestor-Ablehnungen, neue Verbindungen und alte Schemas. Im Sandbox-Test wird die Vertrauenswurzel auf ein privates Testverzeichnis begrenzt; die produktive Eigentümerprüfung bis `/` und der echte Pi-Betrieb bleiben separat zu prüfen. Partielle Unique-Indizes werden seit D-12 ebenfalls abgelehnt.

## ADR-012 — Lokaler K07-Vertikalschnitt vor Offline-Vertrag

**Status:** Technische Zwischenlösung, keine Produktivfreigabe. **Grundlage:** R-01/R-03, Teilnachweise A-01/A-03.

**Kontext:** Der lokale Kontencheckpoint benötigt einen kleinen prüfbaren Projekt-/Aufgabenablauf. Der vorgeschlagene Offline-Operationsvertrag ist noch nicht umgesetzt.

**Entscheidung:** Migration 2 legt kontogebundene Projekt-, Abschnitts- und Aufgabentabellen mit zusammengesetzten Fremdschlüsseln an. Eine kleine lokale Online-Formularseite verwendet vorläufige sitzungsgebundene JSON-Endpunkte; sie implementieren ausdrücklich weder Offline-Warteschlange noch idempotente Operations-IDs. Nicht migrierte vorhandene Workspace-Tabellen und fehlende Tabellen trotz Marker 2 werden abgelehnt; eine vollständige Prüfung der vorhandenen Spalten und Constraints steht aus.

**Alternativen:** Erst den vollständigen Offline-/Abgleichvertrag entwickeln; lediglich ein Backend ohne Formular implementieren. **Folgen:** Früher lokaler Test möglich, aber weder endgültige Schnittstelle noch Offline-Fähigkeit oder Browser-/Gerätefreigabe. Migration bestehender Produktivdaten benötigt gesonderte Sicherungs-, Restore- und Rückwegprüfung.

**Prüfnachweis:** Isolierte Go-Tests zu Authentifizierung, Konto- und Referenztrennung, Datenbank-Neuöffnung und Upgrade einer unabhängigen K06-Schema-Fixture; zum D-12-Stand war kein Browserlauf ausgeführt. Ergänzung zu Migration 3 und dem späteren Browserlauf: ADR-013/D-13.

## ADR-013 — Eingang, kontogebundene Labels und defensiver V2-Umbau

**Status:** Lokaler Entwicklungsstand, keine Produktivfreigabe. **Grundlage:** R-01/R-03/R-19, Teilnachweise A-01/A-03.

**Kontext:** Der Erfassungsablauf benötigt Aufgaben ohne Projekt oder ohne Abschnitt und Labels über Projekte hinweg. Ein zusammengesetzter SQLite-Fremdschlüssel allein schützt bei NULL-Spalten nicht. Migration 3 muss den befüllten V2-Stand erhalten.

**Entscheidung:** Projekt und Abschnitt sind optional, ein Abschnitt setzt aber ein Projekt voraus. Neben dem zusammengesetzten Abschnitt-FK bleibt ein eigener Projekt-/Konto-FK bestehen. Labels gehören einem Konto und Zuordnungen prüfen beide Eigentümer; Aufgabe und Labels werden transaktional gespeichert. Als technische Defaults gelten Prioritäten 0–3 und ein optionaler HTTP(S)-Link; der Link wird als Text angezeigt. Migration 3 baut die Aufgabentabelle transaktional um. Bekannte V2-/V3-Tabellendefinitionen werden validiert, unbekannte Views, auf Aufgaben bezogene Trigger, zusätzliche Aufgabenindizes und eingehende Fremdschlüssel vor dem Umbau abgelehnt.

**Alternativen:** Eingang als festes künstliches Projekt; fehlende Abschnitte nur in der API prüfen; unbekannte V2-Tabellen blind umbauen. **Folgen:** Eingang bleibt ohne künstliche Projektzuordnung modelliert; unerwartete V2-Schemata stoppen statt riskant umgebaut zu werden. Der strenge DDL-Vergleich kann auch funktional gleichwertige, anders formulierte Schemas abweisen. Es handelt sich nicht um eine vollständige Datenbankintegritätsprüfung oder einen geprüften produktiven Rückweg.

**Prüfnachweis:** Go-Tests für NULL-/Fremdschlüssel, fremde Labels, V2-Fixture und Rollback; Chromium-Headless-Test für den lokalen Formularablauf und Kontowechsel. Details und Grenzen in D-13.

## ADR-014 — Kontobindung und konservative Formular-/Sitzungszustände

**Status:** Lokale technische Zwischenlösung; kein vollständiger A-01-Nachweis oder Produktivfreigabe. **Grundlage:** R-01/R-03/R-19/R-20, Teilbereiche A-01/A-03.

**Kontext:** Browser-Tabs teilen den Sitzungs-Cookie. Ein alter Tab darf seinen Entwurf nach einem Kontowechsel nicht unter dem neuen Konto speichern oder dessen Sitzung abmelden. Antworten können ausbleiben oder nach neueren Aktionen eintreffen; das Browser-Löschen eines Cookies in einer späten Logout-/401-Antwort kann eine neuere Sitzung überschreiben.

**Entscheidung:** Jede Workspace-Anfrage und `DELETE /session` trägt `X-Workspace-Account` mit der erwarteten Konto-ID. Die Sitzung **derselben Anfrage** bleibt die Autorisierungsquelle; der Server vergleicht die erwartete ID vor Zugriff bzw. Widerruf. Fehlender Header ergibt 400, ein gültiger Token eines anderen Kontos 409. Logout widerruft nur den mitgesendeten Token; ein fehlender, ungültiger oder abgelaufener Token ergibt 204, Datenbankfehler 500. Logout und ungültige Sitzungen senden keinen Cookie-löschenden `Set-Cookie`-Header; ein ungültiger Cookie bleibt deshalb bis zur nächsten Anmeldung oder seinem Ablauf im Browser. Erfolgreiches Login nennt die Konto-ID zusätzlich im Antwortheader `X-Workspace-Account`.

Die Oberfläche bindet Formulare an das bestätigte Konto, sperrt sie bei Kontokonflikt und hält deren Entwürfe nur im geöffneten Tab verborgen; ein ausdrücklicher erneuter Identitätsabgleich desselben Kontos und erfolgreicher Listenabruf öffnen sie wieder. Einzelne Refresh-Antworten werden auch nach einem früheren Fehler auf 401/Kontokonflikt beobachtet. Nach unklarer Login-Antwort prüft ein ausdrücklicher Klick `/me` gegen die Konto-ID aus dem Loginheader, falls vorhanden, und die eingegebene normalisierte Adresse; ohne Header nur gegen diese Adresse. Ein anderes Konto wird weder übernommen noch abgemeldet. Schreib- und Login-Formulare verhindern gleichzeitiges Doppelsenden; Formularmeldungen unterscheiden bestätigtes Speichern, bestätigte Ablehnung und unklaren Ausgang. Eine manuelle Listenaktualisierung bewahrt den Entwurf.

**Alternativen:** Konto ausschließlich aus gemeinsamem Cookie ableiten; Cookie bei jeder Abmeldung/401 löschen; neue Sitzung und Entwürfe automatisch übernehmen; alle fehlerhaften POSTs als fehlgeschlagen anzeigen. Diese Alternativen riskieren kontoübergreifende Schreibvorgänge, Verlust neuer Cookies oder irreführende Wiederholungen.

**Folgen und Grenzen:** Der Header ist keine eigenständige Authentifizierung und bindet an ein Konto, nicht an einen bestimmten Token. Ein Logout-Retry kann bei zwischenzeitlich neuer Sitzung **desselben** Kontos diese neue Sitzung widerrufen. Ein inaktiver Tab erkennt einen Kontowechsel erst bei einer Anfrage. Verspätete erfolgreiche Login-Header können einen inzwischen gesetzten Cookie eines anderen Tabs weiterhin ersetzen; der nächste gebundene Zugriff sperrt den betroffenen alten Tab, verhindert aber das Überschreiben des Cookies nicht. Entwürfe und Warnungen überleben kein Schließen/Neuladen des Tabs. Nach unbekanntem POST-Ausgang kann eine bewusste Wiederholung duplizieren: keine Idempotenz oder Offline-Warteschlange. Konsistente Sitzungswechsel und dauerhafte Entwürfe erfordern gesonderte Folgearbeit (W-22/W-09).

**Prüfnachweis:** Go-Tests für Header, Konto-/Logout-Konflikt, Fehler und abgelaufenen Fremdtoken; isoliertes Chromium für Wiederherstellung, Formular-Races, zwei Tabs und vor Browserzustellung gepufferte Logout-/401-/Login-HTTP-Header. Einzelheiten und nicht ausgeführte Prüfungen in D-14.

## ADR-015 — Additive Unteraufgabenbeziehungen und expliziter Abschluss

**Status:** Lokale K08-Implementierung mit Go-/Node-Nachweisen und vollständigem Nutzer-Host-Browserlauf geprüft (D-18). Keine Geräte- oder Produktivfreigabe. **Grundlage:** R-01/R-03/R-08; Teilbereiche A-01/A-04.

**Kontext:** K08 benötigt Elternbeziehungen und einen manuellen Abschluss ohne automatische Kaskade. Ein erneuter Umbau der V3-Aufgabentabelle würde vorhandene Label-FKs und weitere Abhängigkeiten betreffen. Die genaue maximale Hierarchietiefe ist nicht vom Nutzer festgelegt.

**Entscheidung:** Migration 4 ergänzt `task_states` mit Aufgabe, Konto, optionaler Eltern-ID und booleschem Abschluss. Zusammengesetzte FKs binden Aufgabe und Eltern an dasselbe Konto; CHECKs schützen Boolean und direkte Selbstreferenzen. Bestehende Aufgaben ohne Zustand bleiben offene Hauptaufgaben. Neue Aufgaben und Zustand entstehen gemeinsam mit Labels in einer Transaktion. Der Wiederanlauf prüft Tabellendefinition und den neuen Elternindex; dies ersetzt keine umfassende Integritätsprüfung (W-21).

Eltern dürfen nur bei der Erstellung aus vorhandenen eigenen Aufgaben gewählt werden, nicht per PATCH geändert werden. Neue serverseitige IDs und unveränderliche Eltern verhindern API-Zyklen; beliebige direkte SQL-Änderungen können weiterhin Zyklen erzeugen. Keine zusätzliche fachliche Tiefenbeschränkung; die lokale Darstellung arbeitet iterativ und begrenzt nur die visuelle Einrückung.

Projekt und Abschnitt werden bei der Erstellung vom Elternteil kopiert; widersprüchliche explizite Angaben werden abgewiesen. Zum K08-Stand war eine dynamische Vererbung oder ein Verschiebevertrag noch nicht festgelegt. Q-05 ist inzwischen bestätigt; der gemeinsame Abschnittswechsel der ganzen Einheit wird durch ADR-016 ergänzt. Labels, Notiz und weitere Zusatzfelder werden nicht automatisch vererbt.

Abschluss und Wiederöffnung sind explizite Zielwerte, keine Toggle-Operationen. Sie ändern keine Eltern oder Kinder; die Hauptaufgabe darf der Nutzer auch bei offenen Kindern manuell abschließen. Ausgelassene PATCH-Felder bleiben unverändert, `null` und leere Updates sind ungültig. Titel und Status werden atomar geändert. Ein bestätigter PATCH aktualisiert den lokalen Status und verwirft früher gestartete Listensnapshots; ein verlorener Ausgang wird dagegen als unklar angezeigt und nicht automatisch wiederholt. Bisherige Kontobindung und W-22-Grenzen bleiben bestehen.

**Alternativen:** Erneuter Rebuild der Aufgabentabelle; automatische Elternabschlüsse; Begrenzung auf genau eine Kindebene; serverseitiges Toggle. **Folgen:** V3-Daten bleiben unverändert, aber Lesezugriffe benötigen einen kontogebundenen LEFT JOIN. Das optionale Zustandsmodell und die Erstellungskopie sind technische Zwischenverträge, kein fertiger Offline-/Abgleichvertrag. Aufgabenabschluss hat hier mangels Planung noch keine Blockfolgen; deren Umsetzung bleibt K11/K13.

**Prüfnachweis:** D-15 mit Go-Tests für drei Kinder, unabhängigen Abschluss und Wiederöffnung, Kontentrennung, Constraint-Ablehnungen, V3-Fixture, Persistenz und Rollback. Erweiterte Chromium-Fälle liefen nach den Testselektor-/PATCH-Pufferkorrekturen vollständig auf dem Nutzer-Host mit PASS durch (D-18); fünf ergänzende Node-Puffertests bestehen. D-16/D-17 halten die vorherigen Fehlläufe fest. Die Sandbox lehnt weiterhin den fremden `/tmp`-Eigentümer beim produktiven Serverstart ab; der erfolgreiche Hostlauf erforderte kein Abschwächen dieser Pfadprüfung. Der beim K08-Stand fehlende Boardnachweis folgte mit K09 (D-22).

## ADR-016 — Projektboard und atomarer Abschnittswechsel ganzer Aufgabengruppen

**Status:** Gruppenregel vom Nutzer mit Q-05 bestätigt; K09 lokal implementiert und im Backend sowie im vollständigen Host-Browserlauf geprüft (D-22). Keine Geräte- oder Produktivfreigabe. **Grundlage:** R-01/R-03/R-04/R-08; Teilbereiche A-01/A-03/A-04/A-16.

**Kontext:** K08 kopiert Projekt und Abschnitt beim Erstellen eines Kindes. Für Boardspalten und Verschieben musste entschieden werden, ob Kinder separat platziert werden. Der Nutzer hat die gemeinsame Einheit bestätigt; der Abschluss bleibt unabhängig.

**Entscheidung:** Ein Projektboard zeigt Abschnitte als Spalten plus „Ohne Abschnitt“. Hauptaufgaben sind Karten mit ihren Nachfahren. Nur eine Hauptkarte besitzt ein Abschnittsmenü und einen ausdrücklich ausgelösten Verschiebeknopf; kein Drag-and-drop ist erforderlich. Liste und Board lesen denselben lokalen Aufgabenstand. Eingang und Alle-Aufgaben-Liste sind zusätzliche Filter, keine künstlichen Projekte. Ein eigener Aufgabenabschluss bleibt an jeder Haupt-/Unteraufgabe möglich und ändert keinen anderen Abschluss.

Der vorläufige Online-Endpunkt `POST /api/v1/workspace/tasks/{id}/move` verlangt `project_id`, `from_section_id` und `section_id` als vorhandene Nicht-NULL-Strings; nur die beiden Abschnittsfelder dürfen leer sein. Der Server prüft Sitzung/Kontobindung, eigene Hauptaufgabe, erwartete Quelle und ein eigenes Ziel im selben Projekt. Kinder und Eingangsaufgaben können diesen Abschnittswechsel nicht einzeln auslösen. Geänderte Quelle ergibt 409, fremde/fehlende Aufgaben oder Zielabschnitte 404, unzulässige Eingabe beziehungsweise Kinderverschieben 400. Gleiches Ziel ist ein No-op erst nach vollständiger Quell-/Gruppenprüfung. Projektübergreifendes Verschieben und Eingangszuteilung sind nicht Teil dieses lokalen Schritts und wurden durch Q-05 nicht abschließend entschieden.

Eine Transaktion sammelt kontogebundene Nachfahren über eine rekursive, nur IDs deduplizierende UNION-CTE und aktualisiert dieselbe Menge direkt. Getrennte/inkonsistente Quellzuordnungen werden abgewiesen, nicht ungeprüft repariert. Die erwartete Anzahl geänderter Zeilen muss stimmen, sonst Rollback. Keine neue Migration und keine Änderung von IDs, Inhalt, Labels oder Erledigungszuständen. Das Anlegen eines Kindes liest die Elternzuordnung weiterhin innerhalb derselben Erstellungstransaktion; bei konkurrierenden SQLite-Schreibvorgängen kann ein klar gemeldeter Fehler auftreten, aber keine erfolgreich gespeicherte geteilte Gruppe.

Ein Move ist im Tab single-flight und schließt gleichzeitige Abschlussaktionen im selben Tab aus. Nach bestätigter Antwort darf ein unverändert gebliebener lokaler Snapshot umplatziert werden; bei zwischenzeitlich angewendetem Snapshot wird dessen Zuordnung nicht mit der alten Antwort überschrieben. Anwendungsreihenfolge beweist keine Datenfrische: Ein nicht abgeglichener bestätigter oder unklarer Ausgang sperrt die Gruppe bis zu einem erfolgreichen, nach der Antwort begonnenen Listenabruf. Ein früherer Snapshot entsperrt sie nicht. Dazu merkt sich die Oberfläche pro Gruppe die beim Antwortempfang zuletzt gestartete Abrufnummer. Eine verspätete Antwort aus der früheren Sitzungsgeneration verwirft keinen laufenden Recovery-Abruf: Er darf die Ansicht füllen, aber erst ein erfolgreich angewendeter Abruf mit höherer Nummer gibt die Gruppe wieder frei (D-21). Recovery desselben Kontos vor Empfang der Antwort bewahrt diese Sperre; alte Handler dürfen ihren Busy-Token freigeben, aber keine alten Meldungen veröffentlichen. Logout/Kontowechsel entfernt Token und private Boardauswahl. Keine automatische Wiederholung.

**Alternativen:** Kinder unabhängig verschieben (vom Nutzer nicht gewählt); nur die Hauptaufgabe aktualisieren; Vollumbau des Schemas; Drag-and-drop als einzige Bedienung; alte Erfolgsantworten immer lokal übernehmen. **Folgen:** Gemeinsame Zuordnung ist transaktional gesichert und per Menü bedienbar, die physische Speicherung der Zuordnung bleibt jedoch pro Aufgabe. Der erwartete Quellabschnitt ist kein vollständiger Versions-/Offline-Vertrag: zwischenzeitliches Hin-und-zurück-Verschieben (ABA) wird nicht generell erkannt; W-09 und W-22 bleiben offen.

**Prüfnachweis:** D-20 mit Go-Tests für Root/Kinder/Enkel, Inhalt-/Status-/Labelerhalt, genaue Antwort-ID-Menge, Quelle/Ziel/Kind-/Kontoprüfung, No-op/NULL-Fälle, Trigger- und Zeilenanzahl-Rollback, geänderte Zuordnung nach Wiederöffnung, V3-Altaufgabe und konkurrierende Kindererstellung über zwei DB-Pools. Browserfälle für Board/Liste, Menüs, verlorene/verspätete Antworten, beide Snapshotreihenfolgen, Quell-409 und Same-Account-Recovery bestanden im vollständigen Nutzer-Hostlauf (D-22). Der Desktop-Headless-Lauf ersetzt keine echte Touch-/iOS-Prüfung aus A-16.

## ADR-017 — Eigene Planungsfelder pro Aufgabe

**Status:** Lokaler K10-Persistenz-/API-Vertrag implementiert und automatisiert geprüft (D-23). Technische Konkretisierung von ADR-002 und `technik-v1.md`, keine zusätzliche Nutzerentscheidung. R-01/R-06/R-07, Teilbereiche A-01/A-05/A-06/A-08. Ansichten und Aufwandssumme sind lokal implementiert und in Chromium geprüft (D-24).

**Kontext und Alternativen:** Beim Vorziehen eines Wunschtags muss die Abgabefrist unverändert bleiben. Eine einzige Zeitangabe, ein einziger laufend überschriebener Minutenwert oder eine vorzeitige Umrechnung von Kalendertagen in UTC würden fachlich verschiedene Informationen vermischen. Statt V3-Aufgaben umzubauen, ergänzt V5 die optionale Tabelle `task_plans` mit kontogebundenem Aufgaben-Fremdschlüssel. Alte Aufgaben bleiben ohne Planzeile gültig.

**Vertrag:** POST und PATCH für Aufgaben akzeptieren dieselben optionalen Planfelder. Bei PATCH bedeutet ein fehlender Schlüssel „unverändert“, JSON `null` entfernt genau diesen Wert. Das Fristobjekt wird immer als Ganzes ersetzt. Liste, Detail und Erstellungsantwort liefern die vier Felder einschließlich `null`. Alle Änderungen einer Anfrage erfolgen in einer gemeinsamen Transaktion mit Aufgabe bzw. Abschluss. Es handelt sich noch nicht um einen versionierten Mehrgerätevertrag.

- `estimate_minutes` ist die separat gespeicherte Schätzung; nur eine ausdrückliche Korrektur dieser Schätzung ändert sie. Sie ist keine unveränderliche Historie sämtlicher Schätzungen. `remaining_minutes` enthält ausschließlich den manuellen **Restwert**, nicht die später berechnete Kindersumme. Beide sind optionale ganze Minuten von 0 bis 2147483647; `0` ist ein bekannter Wert. Ändern des Restwerts verändert die Schätzung nicht und umgekehrt.
- `wished_day` ist ein lokaler Kalendertag `YYYY-MM-DD` ohne Zeitzone. Er reserviert keine Zeit. Unabhängig davon ist `deadline` entweder eine Datumsfrist, z. B. `{"value":"2026-11-27"}`, oder eine Uhrzeit mit Offset und benannter Zeitzone, z. B. `{"value":"2026-11-27T18:00:00+01:00","zone":"Europe/Berlin"}`. Die API verlangt bei Uhrzeiten Sekundengenauigkeit und prüft die Rückumrechnung in die angegebene Zone. Dadurch sind beide Instanzen der doppelten Herbststunde unterscheidbar und nicht existente lokale Frühlingszeiten ungültig. Die Datumsfrist speichert keinen erfundenen UTC-Zeitpunkt.

**Folgen und Nachweis:** Das Betriebssystem muss die angegebene IANA-Zone auflösen können. Kein Block, keine Erinnerung und kein Google-Ereignis werden durch diesen Teilauftrag erzeugt. V4-Übernahme, unabhängige POST-/PATCH-/GET-Werte, Kontentrennung, Sommerzeitgrenzen, Rollback und Neuöffnung sind mit isolierten Daten geprüft (D-23). Der wirksame Restaufwand verwendet vorrangig den manuellen Wert. Sonst summieren Eltern offene Kinder rekursiv (keine offenen Kinder: 0; unbekannter Beitrag: unvollständig). Bei Blättern liefert die Schätzung den Ausgangswert. Heute vergleicht den lokalen Kalendertag des Browsers mit Wunschtag und Fristdatum. Kommende Tage zeigt offene Aufgaben mit zukünftigem Wunschtag oder Fristdatum. Für Fristen mit Uhrzeit bleibt die eingegebene Zone für das Fristdatum maßgeblich. Die Projektliste bleibt datumsoffen. D-24 belegt Bearbeitung, Summe und Ansichten.

## ADR-018 — Arbeitsblöcke im lokalen Tageskalender

**Status.** Lokal implementiert und mit D-25 geprüft (R-01/R-04/R-05/R-06, A-05 und Teile A-16).

**Entscheidung.** Eine Aufgabe kann mehrere unabhängig verschiebbare Reservierungen haben. Migration 6 ergänzt pro Block eine stabile ID, den kontogebundenen Aufgabenverweis, den Beginn als Unix-Sekunden, die verstrichene Dauer in ganzen Minuten, die IANA-Zone, eine Version und den Absagestatus. Ein einzelnes Zeitfenster an der Aufgabe könnte mehrere Reservierungen und ihre getrennten Absagen nicht abbilden. Ein separat änderbares Ende würde eine zusätzliche Konsistenzregel beim Verschieben benötigen.

**Folgen.** Der lokale Online-Endpunkt für Arbeitsblöcke liegt unter `/api/v1/workspace/blocks`. GET liefert die eigenen Blöcke nach Beginn, POST reserviert Zeit für eine eigene offene Aufgabe. PATCH auf die Block-ID verlangt die erwartete Version und entweder einen neuen Beginn oder eine Absage. Veraltete Änderungen ergeben 409. Aufgabenabschluss gibt künftige Reservierungen dieser Aufgabe in derselben Transaktion frei. Wiederöffnen erlaubt eine neue Planung. Die Darstellung verwendet die Browserzone und berücksichtigt die Überschneidung mit dem ausgewählten lokalen Kalendertag. Der Beginn wird mit Offset und Zone geprüft. Für mehrdeutige Eingaben bietet das Formular beide UTC-Offsets an. Der Offline-Abgleich und die vorläufige separate Blockbestätigung folgen in eigenen Checkpoints.

## ADR-019 — Bestätigung am Block und abgeleitete Neuplanung

R-09/R-22/R-23, A-07/A-18/A-19. Q-01 bleibt vorläufig. Migration 7 ergänzt den optionalen Unix-Zeitpunkt confirmed_at. NULL bedeutet ungeklärt. Ein PATCH mit Version und confirmed (boolesch) setzt oder widerruft die Bestätigung. Planung und Aufgabe bleiben unabhängig. Vor Verschieben oder Absage ist die Bestätigung zurückzunehmen. Der Aufgabenabschluss gibt nur unbestätigte künftige Reservierungen frei. Bestätigungen sind auch nach Abschluss widerrufbar.

Anstelle gespeicherter täglicher Kopien gruppiert Heute offene Aufgaben mit abgelaufenen ungeklärten Blöcken ab dem lokalen Tageswechsel. Wiederholte Anzeige schreibt keine Daten. Die Browserzone gilt wie in K10 bis zur Einführung der Profilzone. Nachweis D-28.

## ADR-020 — Wochenzuordnung und getrennte Blockänderungen

28.12.2026, R-05/R-06/R-10/R-22/R-23, A-05/A-07/A-08/A-18/A-19. Lokal umgesetzt, Q-01 weiterhin vorläufig. Die Woche läuft von Montag bis Montag in Browserortszeit, solange die Profilzone fehlt. Der geplante Beginn ordnet die gesamte geplante Dauer genau einer Woche zu. Eine anteilige Aufteilung und eine Zuordnung nach Bestätigungsdatum würden andere Ergebnisse liefern. Die Liste und Summe verwenden dieselben Block-IDs.

Zur Verlängerung gemäß A-08 nimmt PATCH alternativ duration_minutes mit positiver Minutenzahl an. Verschieben bleibt eine getrennte Aktion mit gleicher Dauer. Nach Aufgabenabschluss können vergangene Blöcke im Tageskalender erneut bestätigt werden. Widerruf bei einer geschlossenen Aufgabe gibt ein noch zukünftiges Zeitfenster frei, damit es bei Wiederöffnung nicht wieder aktiv wird. Randfälle und Browserlauf siehe D-29.

## ADR-021 — Projektboard mit lokalen Schriften und Symbolen

28.12.2026, UX-01, R-02/R-03/R-04/R-08/R-11. Der HTML-Entwurf nutzt externe Skripte und Schriften und zeigt statische Karten. Das lokale Board verwendet das vorhandene Aufgabenmodell, die kontogebundenen Schreibvorgänge und die bestehende Sitzungsprüfung. Ein Wechsel des Frontend-Frameworks ist für diesen Schritt entbehrlich.

Eigenes CSS, Navigationsskript, SVG-Symbole und drei lateinische WOFF2-Schriften sind in der Go-Binary enthalten. Die Richtlinie für Schriften erlaubt nur dieselbe Herkunft. Lokale Dateien vermeiden externe Anfragen und machen Aktualisierungen zum Bestandteil des Builds. Die Schriftdateien stammen aus den Fontsource-Variable-Paketen Rubik 6.0.0, Plus Jakarta Sans 6.0.1 und Geist Mono 6.0.1. Die SVG-Auswahl stammt aus lucide-static 1.96.0. Lizenzen liegen in internal/accounts/fonts und internal/accounts/lucide.LICENSE.

Desktop zeigt bis zu vier Module je Reihe, schmale Fenster zwei oder eins. Suchfeld und Filter arbeiten im geladenen Konto. Die überfällige Gruppe bleibt mit ihren Kindern sichtbar, sobald eine offene Aufgabe darin überfällig ist. Die Seitenleiste zählt offene Aufgaben einschließlich Kindern, der Boardkopf zählt Hauptaufgaben. „Heute“ bleibt die Startseite. Nachweis D-31, A-03/A-04 und Teile von A-06/A-16. Offlinebetrieb und echte Mobilgeräte offen.

## ADR-022 — Aufgabenänderungen im Dialog

28.12.2026, UX-02, R-01/R-03 bis R-08/R-11/R-19/R-23. Lokale Implementierung, Teilnachweise A-01/A-03 bis A-06/A-19. Ein eigener Speichervorgang pro Formularfeld könnte widersprüchliche Teilstände und unerwartete Zuordnungen erzeugen. Das Formular sendet daher die geöffneten Aufgabendaten und die bearbeiteten Werte per PUT an `/api/v1/workspace/tasks/{id}`. Die Transaktion prüft die Sitzung über die vorhandene Kontobindung, vergleicht den geladenen Stand einschließlich Labels und weist Änderungen bei Abweichung mit 409 ab. Projekt- und Abschnittswechsel einer Hauptaufgabe betreffen alle Nachfahren gemeinsam. Der vorhandene PATCH bleibt für eigenständige Abschlüsse verfügbar. Das Anlegen einer Unteraufgabe oder Reservierung ist eine eigene sofortige Aktion.

DELETE am gleichen Pfad verlangt den geöffneten Stand sowie die ID und Version jedes Blocks. Das Löschen ist endgültig. Die App fragt vorab nach und zeigt die Anzahl der mitbetroffenen Blöcke. Statt die gesamte Hierarchie oder bestätigte Wocheneinträge zu löschen, verweigert der Server das Entfernen bei vorhandenen Kindern oder bestätigten Blöcken. Neue oder geänderte Reservierungen machen eine alte Bestätigung ungültig. Diese Schutzregeln sind eine lokale Entwurfsentscheidung. Kein neues DB-Schema, kein vollständiger Offline-Konfliktvertrag. Testfälle siehe D-32.

## ADR-023 — Direkte Registrierung im Heimnetz

29.12.2026, UX-04, R-01, Teilbereich A-01. Die direkte Registrierung ohne Einladung oder Einzelgenehmigung ist vom Nutzer bestätigt. Sie ersetzt die vorgeschlagene ausschließliche Kontoanlage durch den Betreiber. Der bisherige Betreiber-Endpunkt bleibt geschützt.

Die Familie soll eigene Passwörter wählen können. Eine Genehmigung je Konto oder ein Einmalcode würde einen zusätzlichen Schritt beim Betreiber erfordern. Daher steht `POST /api/v1/register` nach der geschützten Ersteinrichtung ohne Anmeldung bereit. Die bisherige Validierung und die Kontoanlage mit fester Rolle `user` werden gemeinsam genutzt. Die Registrierung stellt keine Sitzung aus. Erst die Anmeldung setzt das Sitzungscookie. Die Datenbankstruktur bleibt unverändert.

Der Zugriff auf die App bestimmt den Kreis der möglichen Registrierungen. Auch Gäste im erreichbaren Netz können Konten anlegen. Es gibt keine E-Mail-Verifikation. Eine belegte Adresse ist an der Konfliktantwort erkennbar. Keine öffentliche Erreichbarkeit einrichten. Vor einer Erweiterung des Nutzerkreises erneut prüfen. Nachweise siehe D-34 und `TestDirectRegistration`.

Ergänzung am 29.12.2026 (R-01, A-01, D-35). Auf Nutzerwunsch gelten für neue Passwörter mindestens sechs Zeichen ohne Emojis. Statt der bisherigen Mindestzahl an UTF-8-Bytes zählt der Server Graphemcluster mit uniseg, der Browser nutzt bei Verfügbarkeit Intl.Segmenter. Die Emoji-Prüfung umfasst Extended_Pictographic, Regional_Indicator, Emoji_Modifier und den kombinierenden Tastenkappenmarker. Zahlen, # und * bleiben einzeln zulässig. Die Go-Tabelle wird mit `go generate ./internal/accounts` aus den Unicode-Eigenschaften von Node erzeugt. Die technische Obergrenze von bcrypt bleibt bei 72 UTF-8-Bytes, längere Eingaben werden abgelehnt. Die Anmeldung prüft vorhandene Passwörter unverändert, damit die neue Regel niemanden aussperrt.

## ADR-024 — Fristerinnerungen im geöffneten Arbeitsbereich

29.12.2026, K21/W-20, R-14, A-20. Lokaler Stand zu ADR-009. Die Vorlaufwerte sind veränderbare Startwerte aus dem technischen Entwurf. Die Erinnerung muss auch ohne Arbeitsblock, Google-Verbindung oder laufende Netzverbindung nach dem Laden erscheinen.

Die App berechnet aus dem aktuellen Kontodatenstand und der Browseruhr je offener Aufgabe mit Deadline einen Hinweis. Sie prüft beim Laden, bei Änderungen, bei Rückkehr zum Tab, minütlich sowie am nächsten innerhalb dieser Minute liegenden Übergang. Der Zeitstempel mit Offset bestimmt die genaue Frist, zunächst mit 24 Stunden Vorlauf. Für Datumsfristen gilt zunächst 9 Uhr am vorherigen lokalen Kalendertag. Der Folgetag beginnt auch beim Wechsel der Sommerzeit um lokale Mitternacht. Eine spätere Profilzeitzone ist noch offen.

Eine serverseitige Warteschlange würde für diese Anzeige eine Verbindung voraussetzen. Ein separater Eintrag pro Erinnerung müsste bei jeder Änderung der Aufgabe abgeglichen werden. Die direkte Berechnung holt Erinnerungen offener Aufgaben nach und entfernt sie bei Erledigung. Unter „Fristen“ bleiben alle aktiven Hinweise zugänglich. Die Leiste zeigt bei neu eintreffenden Hinweisen zuerst einen neuen, sonst die nächste Frist oder die zuletzt verpasste. Das Öffnen eines Hinweises verändert die Aufgabe nicht.

Nur die zwei Vorlaufwerte werden im Browser pro Konto gespeichert. Bei gesperrtem Speicher bleiben sie für die Sitzung wirksam. Die Einstellungen werden nicht zwischen Geräten synchronisiert. Die App sendet keine Systemmitteilungen. D-36 dokumentiert die lokale Prüfung. Google-Integration und Gerätemessungen bleiben offen.

## ADR-025 — Docker Compose als zusätzliche Betriebsvariante

29.12.2026, W-24, R-01/R-15/R-16/R-21, Teilbereiche A-01/A-15/A-17. Vom Nutzer gewünschte Option, lokal umgesetzt. Die Wahl der Betriebsart auf dem Pi bleibt offen.

**Kontext und Alternativen.** Der native Dienst bleibt verfügbar. Compose erlaubt ein vorgebautes Image ohne Go-Installation auf dem Zielgerät. Ein Bind-Mount erfordert passende Rechte auf dem Host. Ein einzelnes gemountetes SQLite-File würde die Begleitdateien auslassen.

**Entscheidung.** Der mehrstufige Build erzeugt ein statisches Linux-Programm für AMD64 oder ARM64 mit Zeitzonendaten. Das Laufzeitimage enthält den Dienst und ein vorbereitetes Datenverzeichnis. Der Prozess läuft mit UID/GID 10001, schreibgeschütztem Root-Dateisystem und einem benannten Volume für `/data`. Der Unterordner `store` hat Modus 0700. Compose bindet den Host-Port an 127.0.0.1. Die Ersteinrichtung verwendet lokal die bestehende Prüfung und Transaktion für das einzige Betreiberkonto. Der HTTP-Setup-Pfad bleibt ohne Freigabewert gesperrt.

**Folgen.** Der Healthcheck prüft HTTP und SQLite ohne Kontodaten. Die Neustartregel greift bei Prozessende, ein negativer Healthcheck allein löst keinen Neustart aus. Projektname und Image-Tag gehören zur Betriebskonfiguration. Vor einem Update wird das gestoppte Volume gesichert und in einem eigenen Projekt geprüft. Der [Rückweg](compose.md) verwendet diese Kopie mit dem bisherigen Image. Der Container enthält keine Shell und keine zusätzlichen Dienste.

**Nachweis.** D-39 dokumentiert den lokalen Compose-Test und die ARM64-Emulation. W-04 und W-13 klären Plattform und Ressourcenverbrauch am Gerät.
