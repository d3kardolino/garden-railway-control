# Garden Railway Control unter Linux

Für Zorin OS, Ubuntu, Debian, Linux Mint und Raspberry Pi OS. Gebraucht
wird nur die fertige Programmdatei aus dem
[aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest).
Sonst ist nichts zu installieren.

> **Auf ARM nicht getestet:** Auf einem Linux-PC (x86-64) ist die App im
> Einsatz. Auf einem Raspberry Pi oder einem anderen ARM-Rechner ist sie
> **noch nie gelaufen**; diese Dateien werden nur mitgebaut.

## 1. Die richtige Datei

```bash
uname -m
```

| Ausgabe | Datei |
|---|---|
| `x86_64` (normaler PC, auch Zorin) | [`garden-railway-control-linux-amd64`](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-amd64) |
| `aarch64` (Raspberry Pi 4/5) | [`garden-railway-control-linux-arm64`](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-arm64) |
| `armv7l` (ältere Pi) | [`garden-railway-control-linux-armv7`](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-armv7) |

Die Datei herunterladen und in den Ordner **Dokumente** legen. Die Beispiele unten gehen
von `~/Dokumente/garden-railway-control-linux-amd64` aus.

## 2. Einmalig vorbereiten

Datei ausführbar machen:

```bash
chmod +x ~/Dokumente/garden-railway-control-linux-amd64
```

Zugriff auf den USB-Adapter erlauben:

```bash
sudo usermod -aG dialout "$USER"
```

Danach **einmal ab- und wieder anmelden**, sonst gilt das noch nicht.

## 3. Zum Ausprobieren von Hand starten

```bash
~/Dokumente/garden-railway-control-linux-amd64
```

Die App zeigt ihre Adresse, etwa `http://192.168.1.20:8099`. Beenden mit
Strg-C.

Beim ersten Start läuft der **Simulator**. Für die echte Anlage im
Browser *Einrichtung · Interface* öffnen, Betriebsart **Interface**, Port
`/dev/ttyUSB0`, speichern. Unter *Status* sollte dann „Echtes LGB 55060“
stehen. Sonst ist nichts einzustellen.

## 4. Autostart

Damit die App beim Hochfahren von selbst startet, auch ohne Anmeldung.

Falls die App noch von Hand läuft, beenden:

```bash
pkill -f garden-railway-control
```

Dienst anlegen:

```bash
mkdir -p ~/.config/systemd/user
cat > ~/.config/systemd/user/garden-railway-control.service <<'EOF'
[Unit]
Description=Garden Railway Control
After=network-online.target

[Service]
ExecStart=%h/Dokumente/garden-railway-control-linux-amd64
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
EOF
```

`%h` ersetzt systemd selbst durch den eigenen Home-Ordner, etwa
`/home/DEINNAME`. Liegt die Datei woanders oder heißt sie anders, diese
Zeile anpassen.

Einschalten:

```bash
systemctl --user daemon-reload
```

```bash
systemctl --user enable --now garden-railway-control
```

```bash
loginctl enable-linger "$USER"
```

Prüfen:

```bash
systemctl --user status garden-railway-control --no-pager
```

Dort muss `active (running)` stehen.

## 5. Neue Version einspielen

Die neue Datei muss **denselben Namen am selben Ort** bekommen, sonst
findet der Autostart sie nicht.

```bash
systemctl --user stop garden-railway-control
```

Neue Datei aus dem [aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest)
laden, nach `~/Dokumente` kopieren und dabei die alte ersetzen, dann:

```bash
chmod +x ~/Dokumente/garden-railway-control-linux-amd64
```

```bash
systemctl --user start garden-railway-control
```

Einstellungen, Loks und Gleispläne bleiben erhalten. Sie liegen in
`~/.config/garden-railway-control`.

## 6. Einrichtung vom Mac übernehmen

Am Mac *Einrichtung · Sicherung* herunterladen, hier wieder einlesen.
Dabei **„Verbindungseinstellungen mit einlesen“ aus** lassen: Der Port
heißt am Mac anders als hier.

## Wenn etwas nicht geht

| Meldung | Ursache und Abhilfe |
|---|---|
| `bad unit file setting` | In der Dienstdatei steht hinter `ExecStart=` kein Pfad. Mit `cat ~/.config/systemd/user/garden-railway-control.service` nachsehen, die Zeile korrigieren, dann `systemctl --user daemon-reload` und `systemctl --user restart garden-railway-control`. |
| `Keine Berechtigung` | `chmod +x` fehlt. |
| „kein Zugriff auf /dev/ttyUSB0“ | Gruppe `dialout` fehlt, oder nach `usermod` nicht neu angemeldet. Mit `groups` prüfen. |
| Kein `/dev/ttyUSB0` | Adapter nicht erkannt: `dmesg \| tail` direkt nach dem Einstecken. Manche USB-Kabel laden nur. |
| Dienst startet ständig neu | Eine von Hand gestartete App belegt schon den Port: `pkill -f garden-railway-control`, dann `systemctl --user restart garden-railway-control`. Details: `journalctl --user -u garden-railway-control -n 30`. |
| Im Netz nicht erreichbar | Nur wenn die Firewall an ist: `sudo ufw allow 8099/tcp`. |
| Telegramme gehen raus, nichts fährt | Die Zentrale steht auf Stop. Siehe *Fahrstrom* auf der Startseite. |
