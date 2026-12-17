# Entwicklung

**Zum Benutzen der App nicht nötig.** Fertige Programme gibt es unter
[Releases](https://github.com/d3kardolino/garden-railway-control/releases/latest);
hier geht es um die Entwicklung. Die Schritte gelten für einen Mac, denn
nur dort lassen sich alle Plattformen auf einmal bauen.

Für das Einrichten auf einem Gerät siehe
[macOS](installation-macos.md), [Linux](installation-linux.md) oder
[Windows](installation-windows.md).

## 1. Werkzeuge

Einmalig. `git` und `make` liefert Apple mit den Command Line Tools:

```bash
xcode-select --install
```

Homebrew, falls noch nicht vorhanden:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

Zum Schluss nennt das Skript zwei Zeilen, die Homebrew in den Suchpfad
legen — die müssen ausgeführt werden. Dann:

```bash
brew install go node
go version      # 1.27 oder neuer
node --version  # 20.19 oder neuer
```

## 2. Quelltext holen

```bash
git clone https://github.com/d3kardolino/garden-railway-control.git
cd garden-railway-control
```

## 3. Bauen

Für **diesen** Mac:

```bash
make build        # erzeugt ./garden-railway-control
```

Für **alle** Zielplattformen:

```bash
make dist
```

Beides baut zuerst die Oberfläche und bettet sie in das Programm ein. Beim
ersten Mal lädt npm einige hundert Pakete, danach geht es in Sekunden.

Heraus kommt je Plattform **eine einzige Datei** von 17 bis 18 MB. Darin
stecken Oberfläche, Protokolltreiber, Simulator und Datenbankmotor.

| Datei in `dist/` | Für | Anleitung |
|---|---|---|
| `garden-railway-control-macos-arm64` | Mac mit M-Prozessor | [macOS](installation-macos.md) |
| `garden-railway-control-linux-amd64` | Linux-PC (x86-64) | [Linux](installation-linux.md) |
| `garden-railway-control-linux-arm64` | Raspberry Pi 4/5, 64-Bit-System | [Linux](installation-linux.md) |
| `garden-railway-control-linux-armv7` | ältere Pi, 32-Bit-System | [Linux](installation-linux.md) |
| `garden-railway-control-windows-amd64.exe` | Windows | [Windows](installation-windows.md) |

**Über Plattformgrenzen hinweg lässt sich eine Datei nicht verwenden** —
jedes System braucht die seine. Welche das ist, steht am Anfang der
jeweiligen Einrichtungsanleitung.

Dass alles funktioniert, zeigt:

```bash
make test
```

**Pakete geändert?** Dann einmal `make licenses` ausführen und die neue
`web/public/licenses.txt` mit einchecken. Darin stehen die Lizenztexte aller
eingebauten Bibliotheken; fehlt eine, schlägt `make test` fehl.

> **macOS Intel fehlt bewusst.** Auf Darwin braucht das Auflisten der
> seriellen Ports cgo, und beim Übersetzen auf eine andere Architektur
> schaltet Go cgo ab. Wird es gebraucht, geht es mit
> `CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 CC="clang -arch x86_64" go build`.

## 4. Eine Version veröffentlichen

Das übernimmt GitHub (`.github/workflows/release.yml`). Es genügt, den
gewünschten Stand mit einer Versionsnummer zu versehen:

```bash
git tag v1.0.0
git push origin v1.0.0
```

GitHub testet, baut alle fünf Programme und legt ein Release mit den
Dateien, Prüfsummen und der Liste der Änderungen an. Das Mac-Programm
steckt dort in einem ZIP, damit es sich per Doppelklick starten lässt.
Schlägt ein Test oder Bau fehl, entsteht kein Release. Den festen Text
dazu enthält `.github/release-notes.md`.

- **Nummern:** `v1.0.1` für Fehlerbehebungen, `v1.1.0` für neue
  Funktionen, `v2.0.0`, wenn etwas Bestehendes nicht mehr passt.
- **Vorabversion:** Mit Bindestrich, etwa `v1.1.0-beta1`, wird das Release
  als Vorabversion markiert. Die Download-Links der README zeigen weiter
  auf die letzte fertige Version.
- **Probelauf:** Auf GitHub unter *Actions · Release · Run workflow*. Die
  Dateien hängen dann nur am Lauf, veröffentlicht wird nichts.

Welche Version läuft, zeigen die Startseite im Block *Anlage*, die
Startmeldung und `-version`. Zwischen zwei Versionen steht dort der
letzte Tag mit angehängtem Commit.

## 5. Einen eigenen Bau auf ein Gerät bringen

Über das Netz, wenn dort SSH läuft:

```bash
scp dist/garden-railway-control-linux-amd64 DEINNAME@192.168.1.20:garden-railway-control
```

`DEINNAME` und die Adresse durch Benutzer und IP-Adresse des Zielgeräts
ersetzen.

Sonst über einen USB-Stick oder eine Freigabe. Zwei Dinge gehen dabei
gern verloren:

- **Das Ausführungsrecht**, je nach Weg. Auf dem Zielgerät mit `chmod +x`
  wiederherstellen; die Anleitungen sagen, wo.
- **Nichts weiter.** Die Datei ist in sich geschlossen; Konfiguration und
  Daten entstehen auf dem Zielgerät neu.

## 6. Eigenen Bau aktualisieren

```bash
cd garden-railway-control
git pull
make dist
```

Dann die neue Datei auf die Zielgeräte kopieren. Dort muss das Programm
**vorher beendet** werden — eine laufende Datei lässt sich nicht
überschreiben. Wie, steht in der jeweiligen Anleitung unter
*Aktualisieren*.

Die Daten auf den Zielgeräten bleiben unberührt; nötige Änderungen an der
Datenbank führt das Programm beim Start selbst durch.

## 7. Oberfläche mit Hot Reload

Für Arbeiten an der Oberfläche: Mit zwei Programmen nebeneinander
erscheint jede gespeicherte Änderung sofort im Browser, ohne neu zu bauen.

```bash
make run                                # Terminal 1 – Server auf :8099
cd web && npm install && npm run dev    # Terminal 2 – Oberfläche auf :5173
```

Im Browser dann <http://localhost:5173> öffnen. Alles, was die Oberfläche
vom Server braucht, reicht Vite an Port 8099 weiter. Nach Änderungen am
Go-Code Terminal 1 neu starten.

`make run` legt seine Daten in `./data` ab, getrennt von der eigenen
Einrichtung, und beginnt dort im Simulator.

## 8. Tests

```bash
make test
```

Die Telegramm-Tests prüfen jedes Beispiel aus der Protokolldokumentation
(`01 05 2F 2B`, `02 85 11 96`, `03 01 00 02`, `11 00 28 39` …). Dazu kommen
Tests für Pacing und Priorität des Schedulers, für den Resync des
Stream-Parsers und für die Besitz-Zustandsmaschine, sowie Integrationstests
gegen den Simulator.

## 9. Aufbau des Codes

```
cmd/garden-railway-control   Einstiegspunkt
internal/bus                 4-Byte-Telegramme, XOR, Stream-Parser mit Resync,
                             serieller Port, Reconnect, Sende-Scheduler
internal/bus/sim             virtuelles 55060 inklusive virtueller Handys
internal/station             Treiber-Interface CommandStation (herstellerneutral)
internal/station/mzs         LGB-MZS-Treiber: Telegramme kodieren und deuten
internal/state               Loks, Besitz/Sperre, Weichenlagen
internal/app                 Verbindungs-Lebenszyklus, Befehle, Bus-Log
internal/api                 REST + WebSocket
internal/web                 eingebettetes Frontend
web/                         React + TypeScript + Vite + Tailwind
tools/licenses               sammelt die Lizenztexte der Bibliotheken ein
```

Zwei Regeln tragen das Ganze:

1. **Nur der Scheduler schreibt auf den Bus.** Jeder Befehl — aus dem Browser,
   aus einem HTTP-Handler, aus einem Timer — wandert in eine Warteschlange mit
   Priorität (Nothalt > Fahren > Weiche > Funktion > Abfrage) und festem
   Mindestabstand. Regler-Bewegungen werden pro Lok zusammengefasst, damit die
   Zentrale nicht einen Rückstau abarbeitet, nachdem der Finger längst weg ist.
2. **Der Server ist die einzige Wahrheit.** Browser halten keinen eigenen
   Zustand, sie senden Absichten und rendern, was zurückkommt.

Das Protokoll des Interfaces ist in
[mzs2-protokoll.md](mzs2-protokoll.md) beschrieben.
