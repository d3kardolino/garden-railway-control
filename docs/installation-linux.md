# Installation unter Linux

Für Ubuntu, Zorin OS, Debian, Linux Mint und Raspberry Pi OS.

> **Auf ARM nicht getestet:** Auf einem Raspberry Pi oder einem anderen
> ARM-Rechner ist die App noch nie gelaufen. Auf einem normalen Linux-PC
> ist sie im Einsatz.

## 1. Starten

Ein Terminal öffnen und herunterladen. **Normaler PC:**

```bash
wget -O ~/garden-railway-control https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-amd64
```

**Raspberry Pi:** am Ende statt `amd64` je nach System `arm64` (64 Bit)
oder `armv7` (32 Bit) schreiben. `getconf LONG_BIT` zeigt, welches es ist.

Ausführbar machen und den USB-Adapter freigeben:

```bash
chmod +x ~/garden-railway-control
sudo usermod -aG dialout "$USER"
```

**Einmal ab- und wieder anmelden**, dann starten:

```bash
~/garden-railway-control
```

Im Browser <http://localhost:8099> öffnen. Beenden mit Strg-C.

## 2. Mit der Anlage verbinden

Die App startet im **Simulator**, du kannst also alles gefahrlos
ausprobieren. Für die echte Anlage:

1. Das Interface 55060 per USB-Adapter anschließen.
2. In der App *Einrichtung · Interface* öffnen und **Interface** wählen.
3. Als Port `/dev/ttyUSB0` wählen und speichern.

Unter *Status* steht dann „Echtes LGB 55060“.

## 3. Aufs Telefon holen

1. Auf der Startseite im Block *Anlage* die Adresse antippen und den
   QR-Code mit dem Telefon scannen.
2. Im Browser des Telefons **Zum Home-Bildschirm** wählen.

Das Telefon muss im selben WLAN sein.

## Automatisch starten

Die App mit Strg-C beenden, dann diesen Block kopieren. Sie startet danach
bei jedem Hochfahren, auch ohne Anmeldung.

```bash
mkdir -p ~/.config/systemd/user
cat > ~/.config/systemd/user/garden-railway-control.service <<'EOF'
[Unit]
Description=Garden Railway Control

[Service]
ExecStart=%h/garden-railway-control
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
EOF
systemctl --user daemon-reload
systemctl --user enable --now garden-railway-control
loginctl enable-linger "$USER"
```

Läuft sie? Hier muss `active (running)` stehen:

```bash
systemctl --user status garden-railway-control --no-pager
```

## Aktualisieren

```bash
systemctl --user stop garden-railway-control
```

Herunterladen und `chmod` wie oben, dann:

```bash
systemctl --user start garden-railway-control
```

Ohne Autostart die App mit Strg-C beenden und danach neu starten. Loks,
Gleispläne und Einstellungen bleiben erhalten.

**Sichern oder auf ein anderes Gerät umziehen:** *Einrichtung · Sicherung*.
Beim Einlesen auf einem anderen Gerät die Verbindungseinstellungen
weglassen, der Port heißt dort anders.

## Wenn etwas nicht geht

| Problem | Lösung |
|---|---|
| Kein Zugriff auf `/dev/ttyUSB0` | Nach `usermod` ab- und wieder angemeldet? |
| Kein Port in der Liste | Anderes USB-Kabel probieren, viele laden nur. |
| Autostart läuft nicht | Oft läuft die App noch von Hand. Meldungen zeigt `journalctl --user -u garden-railway-control -n 30`. |
| Telefon erreicht die App nicht | Gleiches WLAN? Bei aktiver Firewall: `sudo ufw allow 8099/tcp` |
| Nichts fährt | Die Zentrale steht auf Stop, siehe *Fahrstrom* auf der Startseite. |

Die Daten liegen in `~/.config/garden-railway-control`.
