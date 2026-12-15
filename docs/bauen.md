# Bauen auf dem Mac

Gebaut wird **nur hier**, auf dem Entwicklungsrechner. Die fertigen
Programmdateien werden danach auf die Zielgeräte kopiert; dort ist weder
Go noch Node noch sonst etwas nötig.

Für das Einrichten auf einem Zielgerät siehe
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
node --version  # 20 oder neuer
```

## 2. Quelltext holen

Das Projekt liegt in einem privaten Repository:

```bash
gh auth login                                           # einmalig je Rechner
git clone https://github.com/d3kardolino/garden-railway-control.git
cd garden-railway-control
```

Ohne das GitHub-Werkzeug tut es auch ein Personal Access Token oder ein
hinterlegter SSH-Schlüssel.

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

> **macOS Intel fehlt bewusst.** Auf Darwin braucht das Auflisten der
> seriellen Ports cgo, und beim Übersetzen auf eine andere Architektur
> schaltet Go cgo ab. Wird es gebraucht, geht es mit
> `CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 CC="clang -arch x86_64" go build`.

## 4. Auf die Zielgeräte bringen

Über das Netz, wenn dort SSH läuft:

```bash
scp dist/garden-railway-control-linux-amd64 DEINNAME@192.168.1.20:~/Dokumente/
```

`DEINNAME` und die Adresse durch Benutzer und IP-Adresse des Zielgeräts
ersetzen.

Sonst über einen USB-Stick oder eine Freigabe. Zwei Dinge gehen dabei
gern verloren:

- **Das Ausführungsrecht**, je nach Weg. Auf dem Zielgerät mit `chmod +x`
  wiederherstellen; die Anleitungen sagen, wo.
- **Nichts weiter.** Die Datei ist in sich geschlossen; Konfiguration und
  Daten entstehen auf dem Zielgerät neu.

## 5. Aktualisieren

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
