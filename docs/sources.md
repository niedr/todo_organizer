# Quellen und Aussagegrenzen

Dokumentationsstand: 19.11.2026.

## Produktgrundlage

Die bestätigten Anforderungen stammen aus dem Interview dieses Chats und den zwei vom Nutzer erläuterten Screenshots. Der fachliche Inhalt wurde in requirements.md übertragen, damit die spätere Umsetzung nicht vom Chatverlauf abhängt.

Die vorhandene Todoist-Pro-Entwicklerdokumentation im übergeordneten Verzeichnis ist Referenzmaterial. Ihre umfassenden Funktions- und Architekturvorschläge sind nicht pauschal Anforderungen für diese App.

## Gelesene Primärquellen

- [W3C Service Workers](https://www.w3.org/TR/service-workers/#secure-context): sichere Kontexte als Voraussetzung für Service Worker. Das beweist noch keine funktionierende Offline-App auf einem konkreten Apple-Gerät.
- [Google OAuth für Webserver](https://developers.google.com/identity/protocols/oauth2/web-server): Kontofreigabe, Rücksprungadressen und Aktualisierung von Zugriffstokens.
- [Google OAuth-Richtlinien](https://developers.google.com/identity/protocols/oauth2/policies): Anforderungen an verwendete Adressen und persönliche Nutzung. Tatsächliche Cloud-Projektkonfiguration ist G-01.
- [Google OAuth-Appstatus](https://developers.google.com/identity/protocols/oauth2/production-readiness/overview): Testbetrieb, Nutzergrenzen und begrenzte Token-Laufzeiten berücksichtigen; dauerhaften persönlichen Betrieb nicht mit beliebig haltbaren Test-Tokens voraussetzen.
- [Google Calendar: inkrementeller Abgleich](https://developers.google.com/workspace/calendar/api/guides/sync): vollständiger und fortsetzbarer Abgleich sowie ungültige Sync-Tokens.
- [Google Calendar: Push-Benachrichtigungen](https://developers.google.com/workspace/calendar/api/guides/push): Anforderungen an einen HTTPS-Empfänger. Der Entwurf setzt für Version 1 auf ausgehende Abfragen.
- [Google Calendar: Quoten](https://developers.google.com/workspace/calendar/api/guides/quota): Quoten und Kostenbedingungen vor Implementierung erneut prüfen; keine unbegrenzte kostenlose Nutzung zusagen.
- [DuckDNS-Spezifikation](https://www.duckdns.org/spec.jsp): kostenloser DNS-Dienst mit Aktualisierungs- und TXT-Schnittstelle.
- [Caddy Automatic HTTPS](https://caddyserver.com/docs/automatic-https#dns-challenge): DNS-Zertifikatsprüfung ohne öffentlich erreichbaren App-Server.
- [Caddy-DuckDNS-Modul](https://github.com/caddy-dns/duckdns): benötigtes Anbietermodul; Kompatibilität und gepinnte Version im Prototyp prüfen.
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite): Go-SQLite-Treiber und unterstützte Plattformen einschließlich Linux ARM und ARM64.
- [FullCalendar-Lizenz](https://fullcalendar.io/license): Standard-Komponenten unter MIT; kostenpflichtige Premium-Komponenten nicht als kostenlose Grundlage voraussetzen. Ein konkretes Kalenderpaket ist noch nicht entschieden.

Quellenaussagen, Architekturvorschläge und ausgeführte Tests sind verschiedene Arten von Nachweisen. Versionsabhängige Aussagen müssen bei der Umsetzung anhand der dann konkret verwendeten Version geprüft werden.
