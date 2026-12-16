# Installation auf dem Mac

Für Macs mit M-Prozessor ab macOS 13.

## 1. Starten

1. **[Herunterladen](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-macos-arm64.zip)**
   und die ZIP-Datei per Doppelklick entpacken.
2. `garden-railway-control` in den Ordner **Programme** ziehen und
   doppelklicken. macOS blockiert die App beim ersten Mal, weil sie nicht
   signiert ist. Die Meldung schließen.
3. *Systemeinstellungen · Datenschutz & Sicherheit* öffnen, nach unten
   scrollen und **Dennoch öffnen** klicken.
4. Fragt macOS nach eingehenden Verbindungen: **Erlauben**. Sonst
   erreicht das Telefon die App nicht.
5. Im Browser <http://localhost:8099> öffnen. Anschließend kann in der Webapp unter **Anlage** > **Adresse** ein QR-Code geöffnet werden zum Scannen für das Smartphone.

Es öffnet sich ein Terminalfenster. Solange es offen ist, läuft die App;
zum Beenden das Fenster schließen oder "Control & C".

## 2. Mit der Anlage verbinden

Die App startet im **Simulator**, du kannst also alles gefahrlos
ausprobieren. Für die echte Anlage:

1. Das Interface 55060 per USB-Adapter anschließen.
2. In der App *Einrichtung · Interface* öffnen und **Interface** wählen.
3. Als Port `/dev/cu.usbserial-…` wählen und speichern.

Unter *Status* steht dann „Echtes LGB 55060“.

## 3. Aufs Telefon holen

1. Auf der Startseite im Block *Anlage* die Adresse antippen und den
   QR-Code mit dem Telefon scannen.
2. Im Browser des Telefons **Zum Home-Bildschirm** wählen.

Das Telefon muss im selben WLAN sein.

## Automatisch starten

*Systemeinstellungen · Allgemein · Anmeldeobjekte*: bei *Bei der Anmeldung
öffnen* auf **+** klicken und `garden-railway-control` auswählen.

## Aktualisieren

Terminalfenster schließen, die neue Version herunterladen und die alte
Datei im Ordner *Programme* ersetzen. Dann wie beim ersten Mal starten.
Loks, Gleispläne und Einstellungen bleiben erhalten.

**Sichern oder auf ein anderes Gerät umziehen:** *Einrichtung · Sicherung*.
Beim Einlesen auf einem anderen Gerät die Verbindungseinstellungen
weglassen, der Port heißt dort anders.

## Wenn etwas nicht geht

| Problem | Lösung |
|---|---|
| *Dennoch öffnen* erscheint nicht | Im Terminal: `xattr -d com.apple.quarantine /Applications/garden-railway-control` |
| Kein Port in der Liste | Anderes USB-Kabel probieren, viele laden nur. |
| Telefon erreicht die App nicht | Gleiches WLAN? Sonst *Systemeinstellungen · Netzwerk · Firewall* prüfen. |
| Nichts fährt | Die Zentrale steht auf Stop, siehe *Fahrstrom* auf der Startseite. |

Die Daten liegen in `~/Library/Application Support/garden-railway-control`.
