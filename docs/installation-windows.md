# Installation unter Windows

Für Windows 10 und 11.

> **Nicht getestet:** Die App ist noch nie auf einem Windows-Rechner
> gelaufen, auch diese Anleitung ist nicht durchgespielt. Rückmeldungen
> sind willkommen.

## 1. Starten

1. **[Herunterladen](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-windows-amd64.exe)**
   und die Datei in einen festen Ordner legen, etwa *Dokumente*.
2. Doppelklicken. Windows warnt beim ersten Mal, weil die App nicht
   signiert ist: **Weitere Informationen**, dann **Trotzdem ausführen**.
3. Fragt die Firewall, private Netzwerke **zulassen**. Sonst erreicht das
   Telefon die App nicht.
4. Im Browser <http://localhost:8099> öffnen.

Es öffnet sich ein schwarzes Fenster. Solange es offen ist, läuft die App;
zum Beenden das Fenster schließen.

## 2. Mit der Anlage verbinden

Die App startet im **Simulator**, du kannst also alles gefahrlos
ausprobieren. Für die echte Anlage:

1. Das Interface 55060 per USB-Adapter anschließen.
2. In der App *Einrichtung · Interface* öffnen und **Interface** wählen.
3. Als Port den COM-Anschluss, etwa `COM3`, wählen und speichern.

Unter *Status* steht dann „Echtes LGB 55060“.

## 3. Aufs Telefon holen

1. Auf der Startseite im Block *Anlage* die Adresse antippen und den
   QR-Code mit dem Telefon scannen.
2. Im Browser des Telefons **Zum Home-Bildschirm** wählen.

Das Telefon muss im selben WLAN sein.

## Automatisch starten

1. `Windows`+`R` drücken, `shell:startup` eingeben, Enter.
2. Die Datei mit der **rechten** Maustaste in den geöffneten Ordner ziehen
   und **Verknüpfungen hier erstellen** wählen.

## Aktualisieren

Das schwarze Fenster schließen, die neue Version herunterladen, die alte
Datei ersetzen und wieder starten. Loks, Gleispläne und Einstellungen
bleiben erhalten.

**Sichern oder auf ein anderes Gerät umziehen:** *Einrichtung · Sicherung*.
Beim Einlesen auf einem anderen Gerät die Verbindungseinstellungen
weglassen, der Port heißt dort anders.

## Wenn etwas nicht geht

| Problem | Lösung |
|---|---|
| Kein COM-Anschluss in der Liste | Im *Geräte-Manager* nachsehen. Ein unbekanntes Gerät braucht einen Treiber, bei FTDI-Adaptern [diesen](https://ftdichip.com/drivers/vcp-drivers/). |
| Zugriff auf COM-Anschluss verweigert | Ein anderes Programm nutzt ihn gerade. |
| Fenster schließt sich sofort | Meist läuft die App schon. |
| Telefon erreicht die App nicht | Gleiches WLAN? Sonst *Windows-Sicherheit · Firewall- und Netzwerkschutz · Zugriff von App durch Firewall zulassen*. |
| Nichts fährt | Die Zentrale steht auf Stop, siehe *Fahrstrom* auf der Startseite. |

Die Daten liegen in `%AppData%\garden-railway-control`.
