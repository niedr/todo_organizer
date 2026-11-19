# Erste Umsetzungsrunde mit Pi

Ein gemeinsamer Git-Stand, zwei getrennte Implementierungsbranches und eine frische Review-Sitzung. Der Betreiber koordiniert die Runde, führt die unabhängigen Checks aus und übernimmt die geprüften Commits.

| Rolle | Auftrag | Überprüfbares Ergebnis |
|---|---|---|
| Agent A | K06 aus den [Agentenaufträgen](agentenauftraege.md). Go-/SQLite-Grundgerüst, erste Migration, Betreiber-Kontoanlage und lokale Anmeldung. A besitzt das Go-Modul und die Serverdateien. | Lokaler Start aus einer leeren Datenbank. Tests für richtige und falsche Zugangsdaten, geschützten Zugriff und Isolation zweier Konten an einer vorhandenen kontogebundenen Ressource. Falls eine solche Ressource erst in K07 existiert, bleibt dieser Teil von A-01 ausdrücklich offen. |
| Agent B | Lokaler Teil von K04. Eigenständige Offline-Probe unter `probes/offline/` mit statischen Dateien. Ein Testwert lässt sich nach Erstladung offline ändern und nach Neustart wieder lesen. | Reproduzierbarer Browserablauf mit Service Worker und IndexedDB. Einen tatsächlich ausgeführten Desktop-Test belegen. K04/G-02 bleiben bis zum Test auf iPhone und iPad offen. |
| Review-Agent | Mit einem stärkeren verfügbaren Modell beide Commits jeweils gegen ihre Aufgabenbeschreibung prüfen. Neue Sitzung ohne den Chat der Implementierung. | Befunde mit Schweregrad, Datei und Zeile, beobachtbarem Fehler und betroffenem Abnahmefall. Prüfgrenzen und offene Gerätefälle benennen. |

## Git-Basis und Worktrees

Das lokale Git-Repository liegt in `app/`. Darin liegen auch die projektspezifische `AGENTS.md` und die Unterlagen für die Agents. Führe den folgenden Block im Repository auf einem sauberen `main` aus, um die beiden Worktrees einzurichten.

```powershell
git worktree add -b agent/k06-accounts ../wt-k06-accounts main
git worktree add -b agent/k04-offline-probe ../wt-k04-offline main
git worktree list
```

Öffne je ein Terminal in den beiden Worktree-Verzeichnissen und starte darin `pi`. Der Arbeitsordner bestimmt den Projektkontext. Die beiden Worktrees trennen Dateien und Branches. Testdatenbanken und lokale Ports je Agent getrennt halten. [Git Worktrees](https://git-scm.com/docs/git-worktree) · [Pi im Terminal](https://docs.pi.dev/latest/usage)

## Aufträge zum Einfügen

**Agent A**

> Lies AGENTS.md und den Auftrag K06. Prüfe A-01 und gehe von einer leeren lokalen Datenbank aus. Liefere das kleinste nutzbare Go-/SQLite-Grundgerüst mit Erstmigration, Betreiber-Kontoanlage, Anmeldung und einem prüfbaren kontogebundenen Zugriff. Führe die Tests aus und belege erwartete sowie beobachtete Ergebnisse. Wenn ein Teil von A-01 auf K07 warten muss, benenne ihn. Committe auf deinem Branch. Übergib Base-SHA, Commit-SHA, Startbefehl, Testbefehle mit Ergebnis und offene Punkte. Bearbeite Server, Tests und die zugehörige Anleitung. Die gemeinsame Statuspflege übernimmt der Betreiber beim Integrieren.

**Agent B**

> Lies AGENTS.md, K04 und G-02. Implementiere unter probes/offline/ eine eigenständige Probe für Service Worker und IndexedDB. Serviere sie für den Desktop-Test auf localhost. Erkläre die Erstladung, den Wechsel in den Offline-Modus, die Änderung eines Testwerts und den Neustart der Seite. Führe einen Desktop-Browserlauf aus, wenn die Umgebung es erlaubt. Dokumentiere Browser und Ergebnis sowie den separat ausstehenden Heimnetzlauf auf iPhone und iPad. Committe auf deinem Branch und gib Base-SHA, Commit-SHA sowie genaue Prüfschritte an. Die gemeinsame Statuspflege übernimmt der Betreiber beim Integrieren.

**Review-Agent**

> Prüfe den angegebenen Diff vom Basiscommit zum Zielcommit im Verhältnis zum Auftrag und den Abnahmefällen. Gehe vom Verhalten aus, das der Code tatsächlich ausführt. Suche beim Kontenauftrag besonders nach fehlender Kontentrennung und beim Offline-Auftrag nach Fällen, in denen die scheinbar erfolgreiche Offline-Probe noch vom Netz abhängt oder Daten beim Neustart verliert. Prüfe, ob die Tests die Anforderungen absichern. Berichte pro Befund Schweregrad, Datei und Zeile, Auslöser, Folge und Anforderung. Benenne fehlende Nachweise getrennt. Entscheide am Ende zwischen „Änderungen nötig“ und „keine blockierenden Befunde“ und ändere keine Dateien.

## Review und Integration

1. Je Zweig den Zielcommit und den gemeinsamen Basiscommit festhalten. Prüfe mit `git status --short`, dass der jeweilige Worktree dem Zielcommit entspricht. Gib Diff, Auftrag und Testprotokoll an eine frische Pi-Sitzung. Falls der Reviewer beide Commits auf einmal beurteilt, gib ihm zwei getrennte Diffs und die jeweiligen Abnahmekriterien.
2. Pi für die Review mit Lesewerkzeugen starten. Die aktuellen CLI-Optionen unten anhand von `pi --help` mit deiner Installation abgleichen. `ANBIETER/MODELL` durch ein stärkeres verfügbares Modell ersetzen. Die Testbefehle führst du im jeweiligen Worktree aus und gibst das Ergebnis an den Reviewer. [Pi-CLI](https://docs.pi.dev/latest/cli#tools)

   ```powershell
   git diff "BASE-SHA..HEAD-SHA" | pi --print --no-extensions --no-mcp --tools "read,grep,find,ls" --model "ANBIETER/MODELL" "@PFAD-ZUM-TESTPROTOKOLL" "Review K06 am angegebenen Diff gegen A-01. Lies den Review-Auftrag in docs/pi-start.md."
   ```

   Ersetze die Platzhalter durch die konkreten SHAs und den Pfad zum Testprotokoll. Für die Offline-Probe K04/G-02 im Prompt angeben.

3. Blockierende Befunde im jeweiligen Branch beheben und den neuen Commit prüfen. Integriere danach auf `main` einen Branch nach dem anderen. Führe die betroffenen Tests erneut auf dem integrierten Stand aus. Der Betreiber trägt in `DONE.md` die geprüften SHAs und Befunde ein und hält in `TODO.md` fest, welche Geräte- oder Funktionsnachweise noch ausstehen.
