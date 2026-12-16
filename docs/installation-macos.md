# Garden Railway Control auf einem Mac einrichten

Für einen Mac mit **M-Prozessor** unter macOS 13 oder neuer. Gebraucht
wird allein die Datei
[`garden-railway-control-macos-arm64`](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-macos-arm64)
aus dem [aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest).

Auf dem Mac ist **nichts zu installieren** — kein Go, kein Node, keine
Laufzeitumgebung.

## 1. Ausführbar machen und starten

Das Programm läuft, wo es liegt. Im Ordner mit der Datei:

```bash
chmod +x garden-railway-control-macos-arm64
./garden-railway-control-macos-arm64
```

**macOS wird beim ersten Start meckern**, das Programm stamme von einem
unbekannten Entwickler — es ist nicht signiert. Einmalig freigeben:

```bash
xattr -d com.apple.quarantine garden-railway-control-macos-arm64
```

Ohne Terminal geht es auch: nach dem abgelehnten Start in
*Systemeinstellungen · Datenschutz & Sicherheit* auf *Dennoch öffnen*
klicken. Eine selbst gebaute Datei braucht das nicht.

Das Programm meldet:

```
Garden Railway Control v1.0.0 läuft auf http://localhost:8099 (Zentrale: Simulator)
  im Netzwerk erreichbar unter http://192.168.1.20:8099
```

Solange das Terminal offen ist, läuft die App. Beenden mit Strg-C.

**macOS fragt außerdem einmal**, ob das Programm eingehende Verbindungen
annehmen darf. Das muss erlaubt werden, sonst erreichen Telefon und Tablet
es nicht.

### Optional: als Befehl von überall

Nur, damit `garden-railway-control` ohne Pfadangabe funktioniert:

```bash
mkdir -p ~/.local/bin
cp garden-railway-control-macos-arm64 ~/.local/bin/garden-railway-control
```

`~/.local/bin` liegt auf dem Mac nicht automatisch im Suchpfad. Falls
nicht, in `~/.zshrc` ergänzen:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## 2. Wo die Daten liegen

```
~/Library/Application Support/garden-railway-control
```

Dort landen Datenbank und Lokbilder, und dort überstehen sie einen
Neustart. Ein anderes Verzeichnis ginge mit `-data`, ein anderer Port mit
`-addr :8100`.

> **Niemals ein Verzeichnis unter `/tmp`** angeben: macOS räumt das beim
> Systemstart auf, und die ganze Einrichtung wäre weg.

## 3. Auf das echte Interface umschalten

Beim ersten Start läuft die App im **Simulator** — ein virtuelles 55060
antwortet auf dem Bus, damit sich alles ohne Hardware ausprobieren lässt.

Für die echte Anlage: *Einrichtung · Interface* öffnen,

1. Betriebsart auf **Interface** stellen,
2. den seriellen Port wählen — unter macOS `/dev/cu.usbserial-…`,
3. speichern.

Die USB-Kennung des Adapters wird mitgespeichert, damit der Port nach
einem Neustart auch dann gefunden wird, wenn er anders heißt.

Unter *Status* sollte danach „Echtes LGB 55060“ stehen. Sonst ist nichts
einzustellen; eine Geräte-ID braucht das Interface nicht. Im
Standardbetrieb fährt die App als Co-Pilot und sperrt keine Lok gegen die
Handys. „Exklusiv“ taugt nur für eine Lok zugleich: Die Zentrale lässt das
Interface nicht mehr als eine sperren.

## 4. Auf dem Telefon

Die Startseite zeigt im Block *Anlage* die Adresse, unter der der Mac im
Heimnetz erreichbar ist. Ein Tipp darauf blendet sie als QR-Code ein — mit
der Kamera abscannen.

Im Browser dann **Zum Home-Bildschirm** hinzufügen: Danach startet die App
im Vollbild, ohne Adressleiste, mit dem App-Logo als Symbol.

## 5. Automatisch starten — optional

**Für den Normalbetrieb nicht nötig.** Terminal öffnen, Programm starten,
Fenster offen lassen. Lohnend wird ein Dienst nur, wenn der Mac die Anlage
dauerhaft bedient und niemand davor sitzt.

Als **LaunchAgent** unter dem eigenen Benutzer, nicht als Systemdienst —
nur so kommt das Programm an den USB-Seriellport.

Der Dienst braucht einen **festen Pfad** zur Programmdatei. Welcher, ist
gleich; er muss nur auf Dauer stimmen. Wird die Datei später verschoben
oder umbenannt, startet der Dienst stillschweigend nicht mehr.

```bash
pkill -f garden-railway-control      # laufende Fassung beenden
BIN=/Users/DEINNAME/Dokumente/garden-railway-control-macos-arm64
echo "$BIN"                          # muss den Pfad zeigen, nichts starten

mkdir -p ~/Library/LaunchAgents
cat > ~/Library/LaunchAgents/garden-railway-control.plist <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>garden-railway-control</string>
  <key>ProgramArguments</key>
  <array>
    <string>$BIN</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>/tmp/garden-railway-control.log</string>
  <key>StandardErrorPath</key>
  <string>/tmp/garden-railway-control.log</string>
</dict>
</plist>
EOF

launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/garden-railway-control.plist
```

Beachte `<<EOF` **ohne** Anführungszeichen: Nur so setzt die Shell `$BIN`
ein. Mit `<<'EOF'` stünde die Zeichenkette `$BIN` in der Datei.

Prüfen, anhalten, Protokoll:

```bash
launchctl print gui/$(id -u)/garden-railway-control | head -20
launchctl bootout gui/$(id -u)/garden-railway-control
tail -f /tmp/garden-railway-control.log
```

Der Agent startet bei jeder **Anmeldung**. Ohne angemeldeten Benutzer
liefe er nur als LaunchDaemon unter `root` — dann aber mit ausdrücklichen
Rechten auf das Gerät, weil Daemons keinen Zugriff auf die Geräte der
Benutzersitzung haben.

## 6. Aktualisieren

Die neue Datei aus dem [aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest)
laden. Erst anhalten, dann tauschen — eine laufende Datei lässt sich nicht
überschreiben.

```bash
pkill -f garden-railway-control
cp /pfad/zur/neuen/garden-railway-control-macos-arm64 .
chmod +x garden-railway-control-macos-arm64
xattr -d com.apple.quarantine garden-railway-control-macos-arm64
./garden-railway-control-macos-arm64
```

Mit eingerichtetem Autostart statt `pkill` und Neustart:

```bash
launchctl bootout gui/$(id -u)/garden-railway-control
# Datei tauschen, dann chmod und xattr wie oben
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/garden-railway-control.plist
```

Die Daten bleiben unberührt.

## 7. Sichern

*Einrichtung · Sicherung* lädt alles als ZIP herunter: Loks mit Bildern,
Doppeltraktionen, Namen der Steuerungen, Gleispläne, Bereiche und die
Belegung der Stellwerkstasten. Dieselbe Seite liest eine solche Datei
wieder ein.

Beim Umzug auf ein anderes Gerät die **Verbindungseinstellungen außen vor
lassen** — der serielle Port heißt dort anders.

## Wenn etwas nicht geht

**„… kann nicht geöffnet werden, da es von einem nicht verifizierten
Entwickler stammt"** — die Quarantäne-Markierung, siehe Abschnitt 1.

**`Keine Berechtigung`** beim Start — das Ausführungsrecht fehlt:
`chmod +x garden-railway-control-macos-arm64`.

**`Kommando nicht gefunden`**, obwohl die Datei daneben liegt — das `./`
davor fehlt.

**Der serielle Port taucht nicht auf** — `ls /dev/cu.*` zeigt, was da ist.
Fehlt der Adapter, hilft meist ein anderes Kabel; viele USB-Kabel
übertragen nur Strom.

**Telegramme gehen raus, nichts rührt sich** — die Zentrale steht
vermutlich auf STOP. Der Betriebszustand steht auf der Startseite unter
*Fahrstrom*.

**Das Telefon erreicht die App nicht** — beide müssen im selben Netz sein,
und macOS muss die eingehende Verbindung erlauben:
*Systemeinstellungen · Netzwerk · Firewall*.
