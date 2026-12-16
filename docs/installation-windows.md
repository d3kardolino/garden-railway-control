# Garden Railway Control unter Windows einrichten

Für Windows 10 und 11 auf x86-64. Gebraucht wird allein die Datei
[`garden-railway-control-windows-amd64.exe`](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-windows-amd64.exe)
aus dem [aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest).

Auf dem Windows-Rechner ist **nichts zu installieren** — kein Go, kein
Node, keine Laufzeitumgebung.

> **Nicht getestet:** Die App ist **noch nie auf einem Windows-Rechner
> gelaufen**, die Datei wird nur mitgebaut. Auch diese Anleitung ist
> nicht durchgespielt. Sollte etwas abweichen, bitte melden.

## 1. Starten

Die Datei an einen Ort legen, an dem sie bleiben darf — etwa
`C:\GardenRailway\garden-railway-control-windows-amd64.exe`. Ein
Installationsverzeichnis braucht es nicht.

Ein Doppelklick genügt. Es öffnet sich ein Konsolenfenster mit der
Startmeldung:

```
Garden Railway Control v1.0.0 läuft auf http://localhost:8099 (Zentrale: Simulator)
  im Netzwerk erreichbar unter http://192.168.1.20:8099
```

Solange dieses Fenster offen ist, läuft die App. Beenden mit Strg-C oder
durch Schließen des Fensters.

**Zwei Meldungen erwarten dich beim ersten Mal:**

**SmartScreen** — „Der Computer wurde durch Windows geschützt". Das
Programm ist nicht signiert. Auf *Weitere Informationen* klicken, dann
*Trotzdem ausführen*.

**Die Windows-Firewall** fragt, ob das Programm Verbindungen annehmen
darf. **Erlauben** für private Netzwerke, sonst erreichen Telefon und
Tablet es nicht.

Lieber aus der PowerShell, dann sieht man die Meldungen besser:

```powershell
cd C:\GardenRailway
.\garden-railway-control-windows-amd64.exe
```

## 2. Wo die Daten liegen

```
%AppData%\garden-railway-control
```

Also etwa `C:\Users\DEINNAME\AppData\Roaming\garden-railway-control`.
Dort landen Datenbank und Lokbilder, und dort überstehen sie einen
Neustart. Ein anderes Verzeichnis ginge mit `-data`, ein anderer Port mit
`-addr :8100`:

```powershell
.\garden-railway-control-windows-amd64.exe -addr :8100
```

## 3. Auf das echte Interface umschalten

Beim ersten Start läuft die App im **Simulator**. Für die echte Anlage:
*Einrichtung · Interface* öffnen,

1. Betriebsart auf **Interface** stellen,
2. den seriellen Port wählen — unter Windows heißt er `COM3` oder
   ähnlich,
3. speichern.

Welcher es ist, zeigt der Geräte-Manager unter *Anschlüsse (COM & LPT)*.
Braucht der USB-Adapter einen Treiber, ist es bei einem FTDI-Chip der von
[ftdichip.com](https://ftdichip.com/drivers/vcp-drivers/); Windows 10 und
11 bringen ihn meist schon mit.

Unter *Status* sollte danach „Echtes LGB 55060“ stehen. Sonst ist nichts
einzustellen; eine Geräte-ID braucht das Interface nicht. Im
Standardbetrieb fährt die App als Co-Pilot und sperrt keine Lok gegen die
Handys. „Exklusiv“ taugt nur für eine Lok zugleich: Die Zentrale lässt das
Interface nicht mehr als eine sperren.

## 4. Auf dem Telefon

Die Startseite zeigt im Block *Anlage* die Adresse samt QR-Code zum
Abscannen. Im Browser des Telefons dann zum Startbildschirm hinzufügen.

Erreicht das Telefon die App nicht, liegt es fast immer an der Firewall:
*Windows-Sicherheit · Firewall- und Netzwerkschutz · Zugriff von App durch
Firewall zulassen*, dort den Eintrag für private Netzwerke setzen.

## 5. Automatisch starten — optional

**Für den Normalbetrieb nicht nötig.** Programm starten, Fenster offen
lassen.

Windows kennt keinen Dienst von der Stange für ein einzelnes Programm.
Zwei Wege ohne Zusatzsoftware:

### Aufgabenplanung

Startet die App bei der Anmeldung, ohne sichtbares Fenster:

```powershell
schtasks /create /tn "Garden Railway Control" /tr "C:\GardenRailway\garden-railway-control-windows-amd64.exe" /sc onlogon /rl highest
```

Der Pfad in `/tr` muss **vollständig** sein und auf Dauer stimmen; wird
die Datei verschoben, startet die Aufgabe ins Leere.

Prüfen, von Hand starten, entfernen:

```powershell
schtasks /query /tn "Garden Railway Control"
schtasks /run   /tn "Garden Railway Control"
schtasks /delete /tn "Garden Railway Control" /f
```

### Autostart-Ordner

Einfacher, zeigt aber ein Konsolenfenster. `Win`+`R`, dann:

```
shell:startup
```

In den Ordner, der sich öffnet, eine Verknüpfung auf die `.exe` legen.

## 6. Aktualisieren

Erst beenden, dann tauschen — eine laufende Datei lässt sich unter
Windows nicht überschreiben; der Explorer meldet sonst, die Datei sei in
Benutzung.

1. Konsolenfenster schließen, oder bei Aufgabenplanung:
   `schtasks /end /tn "Garden Railway Control"`
2. neue `.exe` aus dem [aktuellen Release](https://github.com/d3kardolino/garden-railway-control/releases/latest)
   an denselben Ort kopieren
3. wieder starten

Die Daten bleiben unberührt.

## 7. Sichern

*Einrichtung · Sicherung* lädt alles als ZIP herunter und liest es wieder
ein — so kommt die Einrichtung vom Mac auf diesen Rechner. Die
**Verbindungseinstellungen dabei außen vor lassen**: Der Port heißt dort
`/dev/cu.usbserial-…`, hier `COM3`.

## Wenn etwas nicht geht

**SmartScreen lässt nicht zu** — *Weitere Informationen*, dann *Trotzdem
ausführen*. Alternativ in den Dateieigenschaften unten *Zulassen*
ankreuzen.

**Das Fenster blitzt auf und schließt sich sofort** — dann ist das
Programm mit einem Fehler beendet. Aus der PowerShell starten, dann bleibt
die Meldung stehen.

**Kein COM-Anschluss in der Liste** — Geräte-Manager öffnen. Steht dort
ein unbekanntes Gerät, fehlt der Treiber des USB-Adapters.

**`Zugriff verweigert` auf den COM-Anschluss** — ein anderes Programm hat
ihn offen, etwa eine Terminalsoftware oder eine zweite laufende Fassung
der App.

**Das Telefon erreicht die App nicht** — Firewall, siehe Abschnitt 4.

**Telegramme gehen raus, nichts rührt sich** — die Zentrale steht
vermutlich auf STOP. Der Betriebszustand steht auf der Startseite unter
*Fahrstrom*.
