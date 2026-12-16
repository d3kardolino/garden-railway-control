# Garden Railway Control

*Web control for LGB MTS II / MZS II via the 55060 PC interface*

[English version](README.md)

Web-App zur Steuerung einer LGB MZS II über das PC-Interface 55060.
Ein einzelnes Go-Binary bringt den seriellen Treiber und die komplette
Oberfläche mit; bedient wird sie von jedem Gerät im WLAN per Browser.

Quelltext: <https://github.com/d3kardolino/garden-railway-control>

## Stand

**Die Anwendung ist im Einsatz und an der echten Anlage verifiziert.** Bus,
Lokverwaltung, fünf Fahrpulte, Stellwerk mit Gleisplan-Editor und
Fahrstraßen laufen; gesichert und installiert wird sie ebenfalls aus der
Oberfläche heraus. Was noch offen ist, steht unter *Ausbaustufen* und im
[Messprotokoll](docs/messprotokoll.md).

## Schnellstart

**1. Herunterladen.** Die App ist eine einzige Datei, zu installieren ist
nichts. Die aktuelle Version:

| System | Datei | Anleitung | Getestet |
|---|---|---|---|
| Mac mit M-Prozessor | [macos-arm64](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-macos-arm64) | [macOS](docs/installation-macos.md) | ja |
| Linux-PC (x86-64) | [linux-amd64](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-amd64) | [Linux](docs/installation-linux.md) | ja |
| Raspberry Pi, 64 Bit | [linux-arm64](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-arm64) | [Linux](docs/installation-linux.md) | **nein** |
| Raspberry Pi, 32 Bit | [linux-armv7](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-armv7) | [Linux](docs/installation-linux.md) | **nein** |
| Windows 10 und 11 | [windows-amd64.exe](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-windows-amd64.exe) | [Windows](docs/installation-windows.md) | **nein** |

> **Nicht getestet:** Die App ist noch nie unter Windows und noch nie unter
> Linux auf ARM (Raspberry Pi) gelaufen. Diese Dateien werden nur
> mitgebaut. Rückmeldungen sind willkommen.

Alle Versionen stehen unter
[Releases](https://github.com/d3kardolino/garden-railway-control/releases).

**2. Starten.** Die Anleitung für dein System zeigt, wie. Die Programme
sind nicht signiert, deshalb warnen macOS und Windows beim ersten Mal.

**3. Im Browser öffnen:** <http://localhost:8099>, von anderen Geräten im
WLAN unter der Adresse, die das Programm beim Start nennt.

Ohne Hardware startet die App im **Simulator**: ein virtuelles 55060
besteht die Echtheitsprüfung, beantwortet die Hardware-Abfrage und schickt
ab und zu ein virtuelles Universalhandy auf den Bus, das sich eine Lok
greift und wieder freigibt. Auf der Seite *Einrichtung* lässt sich auf das
echte Interface und den seriellen Port umschalten.

Die Anleitungen beschreiben jeweils für ein System alles Weitere:
serieller Port, Telefon, Autostart, Aktualisieren und Fehlersuche.

## Warum nativ und nicht nur Docker

Docker Desktop auf macOS und Windows läuft in einer Linux-VM und kann keinen
USB-Seriell-Adapter durchreichen — genau den braucht das 55060. Deshalb ist
das native Binary die Grundlage; das Docker-Image (`deploy/`) ist zusätzlich
für den Dauerbetrieb auf einem Raspberry Pi oder Linux-Server gedacht, wo
`--device=/dev/ttyUSB0` funktioniert.

## Architektur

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
```

Zwei Regeln tragen das Ganze:

1. **Nur der Scheduler schreibt auf den Bus.** Jeder Befehl — aus dem Browser,
   aus einem HTTP-Handler, aus einem Timer — wandert in eine Warteschlange mit
   Priorität (Nothalt > Fahren > Weiche > Funktion > Abfrage) und festem
   Mindestabstand. Regler-Bewegungen werden pro Lok zusammengefasst, damit die
   Zentrale nicht einen Rückstau abarbeitet, nachdem der Finger längst weg ist.
2. **Der Server ist die einzige Wahrheit.** Browser halten keinen eigenen
   Zustand, sie senden Absichten und rendern, was zurückkommt.

## Fahrpulte

Fünf Steuerungen, erreichbar unter `/c/1` bis `/c/5`, nachgebaut nach dem
Universal-Handy 55015 (siehe `docs/universalhandy.md`): oben die schwarze
STOP-Taste, darunter mittig die Übernahme-LED, dann das Display, die runden
Funktionstasten und ganz unten die roten Richtungstasten mit der runden
Halt-Taste dazwischen — in Daumenreichweite, alles auf einem Bildschirm ohne
Scrollen.

Der Regler ist eine durchgehende Achse: Jeder Druck auf eine Pfeiltaste
ändert die Fahrstufe um eins, nach rechts vorwärts (grün), nach links
rückwärts (rot), die Mitte ist Halt. Die runde Taste hält an; im Stillstand
noch einmal gedrückt wechselt sie die Fahrtrichtung, ohne anzufahren.

Die **Tasten 1 bis 8 lösen F1 bis F8 aus, Taste 9 schaltet das Licht** — so
steht es in der Anleitung des Originals. Ein Tipp auf das Display wählt die
Lok, das × gibt sie frei, das + hängt eine zweite an.

Die schwarze STOP-Taste ist wie am Original der Nothalt der ganzen Anlage,
also der Betriebszustand der Zentrale, nicht der Halt einer einzelnen Lok.

Jede Steuerung hält ihre eigene Auswahl; der Server weiß, wer was fährt, und
verweigert eine Lok, die schon jemand anderem gehört.

Eine **Doppeltraktion** entsteht im Fahrpult über „+": die zweite Lok hängt
sich an, kann einzeln als umgekehrt eingekuppelt markiert werden, und beide
bekommen von da an denselben Regler. Gefahren wird in Software — die App
schickt jeder Lok ihr eigenes Telegramm, ein Limit der Zentrale gibt es
dabei nicht. Trägt man die in der Zentrale fest hinterlegten Kombinationen
unter *Einrichtung · Traktionen* ein, erkennt das Fahrpult sie und sagt es.

**Angehängt wird nur, was im selben Zustand ist wie der Zug.** Steht der
Zug, lässt sich jede stehende Lok anhängen; sie übernimmt seine Richtung.
Fährt er, nur eine Lok mit genau seiner Fahrstufe und Richtung — etwa die
zweite Lok einer Handy-Doppeltraktion, nachdem das Handy sie freigegeben
hat. Sie wird dabei mit ihrer Fahrstufe angemeldet und fährt unverändert
weiter. Alle anderen Loks sind im „+" ausgegraut, mit dem Grund
daneben: Eine Lok mit anderer Stufe an einen rollenden Zug zu kuppeln
hieße, sie mitzuschleppen oder springen zu lassen, und eine fahrende an
einen stehenden, sie anzuhalten. Rückwärts eingekuppelte Loks kommen im
Stillstand dazu und werden dort mit ⇄ markiert. Eine Lok, die gerade ein
anderes Fahrpult oder ein Handy fährt, lässt sich wie bisher wählen, wenn
sie passt; fahren lässt sich die Traktion erst, wenn sie frei ist.

**Doppeltraktion nur im Co-Pilot-Modus.** Im Modus „exklusiv" ist das „+"
ausgeschaltet, weil die Zentrale das Interface nur eine Lok sperren lässt
und die zweite stumm bliebe. Eine Traktion, die beim Umstellen schon
besteht, bleibt bestehen — dann fährt nur ihre erste Lok.

## Lokverwaltung

`Einrichtung · Loks` führt eine Zeile je Adresse. Bilder kommen entweder aus
der **Katalogbibliothek** — den Lok-Silhouetten der LGB Central Station, 48
Pixel hoch, eine Datei je Artikelnummer, die sich aus einem Ordner
importieren lassen — oder als eigenes Foto per Upload. Die kleinen
Silhouetten werden pixelgenau skaliert statt weichgezeichnet, sonst wird
Matsch daraus.

Eine geschlossene Beschreibung des Protokolls — Rahmenformat, alle
Befehle, Besitzregeln, Zeitverhalten und was in den Unterlagen falsch
steht — liegt in [docs/mzs2-protokoll.md](docs/mzs2-protokoll.md).

## Betriebszustand der Zentrale

`0x07` ist Go (`07 00 81 86`) und Stop (`07 00 80 87`) der ganzen Anlage.
Die Zentrale quittiert ein solches Telegramm nur, wenn sich der Zustand
tatsächlich ändert, und meldet eigene Zustandswechsel von sich aus. Beim
Verbinden sendet die App kein `0x07`. Bis sich die Zentrale meldet, zeigt
die Oberfläche „Zustand unbekannt".

## Besitz und Sperre

Bit 7 der Adresse entscheidet, ob eine Lok gegen die Universalhandys
gesperrt wird: ohne Bit 7 ist sie **exklusiv** belegt und am Handy erlischt
die rote LED, mit Bit 7 fährt man **transparent** und jedes Handy kann sie
übernehmen.

**Die App fährt standardmäßig transparent (Co-Pilot).** Die Zentrale lässt
das Interface nur **eine** Lok exklusiv sperren, so wie ein Handy nur eine
Adresse hält; jede weitere bliebe stumm stehen. Eine Doppeltraktion oder
zwei Fahrpulte mit zwei Loks gehen deshalb nur transparent. „Exklusiv"
lässt sich auf der Einrichtungsseite einstellen, taugt aber nur, wenn
höchstens eine Lok zugleich fährt.

**Zwischen den Fahrpulten der App gilt die Sperre immer**, unabhängig
davon. Eine Lok gehört keinem, einem der Fahrpulte oder einem Handy. Wer
eine fahrende Lok von einem anderen Fahrpult übernimmt, übernimmt sie mit
ihrer Fahrstufe; sie hält dabei nicht an. Verliert ein Fahrpult die
Verbindung, **fährt die Lok weiter**. Ein WLAN-Aussetzer bremst keinen Zug.

**Freigegeben wird wie am Universalhandy.** Abwählen gibt die Lok sofort
frei, auch im Lauf — so wird ein fahrender Zug an ein anderes Fahrpult oder
ein Handy übergeben. Eine Lok, die steht, geht nach fünf Sekunden von
selbst zurück. Eine fahrende Lok behält ihr Fahrpult unbegrenzt, auch wenn
es die Verbindung verliert.

**Greift ein Handy ein**, gehört die Lok ihm, bis es sie wieder freigibt.
So lange verwirft die Zentrale wortlos alles, was die App für diese Lok
sendet, auch transparent. Das Fahrpult zeigt dann „Handy hat Lok X
übernommen – Steuerung erst nach Freigabe" und sperrt Regler und
Richtungstasten. Das Handy gibt frei, indem es die Adresse wechselt oder
den Regler fünf Sekunden auf null lässt, und sagt das mit `06 <Lok> 01` an.
Dann gehört die Lok wieder dem Fahrpult, mit der Fahrstufe, die das Handy
ihr gelassen hat. Ein `06 <Lok> 01` vom PC nützt nichts, es betrifft nur
den eigenen Anspruch.

Beim Übergeben an ein Handy gilt: Es legt sofort die Stellung seines
eigenen Reglers an. An der Anlage gemessen griff ein Handy eine
freigegebene Lok binnen einer halben Sekunde und schickte sie rückwärts,
während sie vorwärts rollte. Das gehört zum MZS — das Fahrpult weist
darauf hin.

**Stop behält die Fahrstufen.** Die Zentrale merkt sich bei Stop jede
Fahrstufe und fährt nach Go damit weiter; die App ebenso.

Ein **Richtungswechsel läuft über einen Halt**; das ist Vorbildtreue, keine
Notwendigkeit der Hardware.

**Keine Geräte-ID nötig.** Lange galt der Speicher `0x15` des Interfaces als
Geräte-ID, ohne die die Sperre nicht greift. Gemessen am 14. Dezember 2026
sperrt das Interface auch mit leerem Speicher. Die Einrichtungsseite zeigt
den Wert noch an, mit dem Hinweis, dass seine Funktion unklar ist.
`0x14` und `0x16` zeigen keine erkennbare Wirkung.

Funktionen sind Impulse ohne Rückmeldung. Die App führt einen *vermuteten*
Zustand, den man auf der Bus-Seite zurücksetzen kann.

## Entwicklung

Nur nötig, wenn du am Code arbeiten oder die App selbst bauen willst.

### Selbst bauen

Gebraucht werden Go ab 1.27 und Node.js ab 20.

```bash
make build                  # nur für diesen Rechner
./garden-railway-control    # läuft auf http://localhost:8099
make dist                   # alle Plattformen, landet in dist/
```

`make dist` muss auf einem Mac laufen, weil die macOS-Fassung sich nur
dort bauen lässt. Einzelheiten und das Veröffentlichen einer neuen
Version stehen in [docs/bauen.md](docs/bauen.md).

### Oberfläche mit Hot Reload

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

### Tests

```bash
make test
```

Die Telegramm-Tests prüfen jedes Beispiel aus der Protokolldokumentation
(`01 05 2F 2B`, `02 85 11 96`, `03 01 00 02`, `11 00 28 39` …). Dazu kommen
Tests für Pacing und Priorität des Schedulers, für den Resync des
Stream-Parsers und für die Besitz-Zustandsmaschine, sowie Integrationstests
gegen den Simulator.

## Ausbaustufen

| Stufe | Inhalt | Stand |
|---|---|---|
| 1 | Bus, Treiber, Simulator, Einrichtung, Bus-Debug | ✅ fertig |
| 2 | Lokverwaltung, Fahrpult im Universalhandy-Look, Doppeltraktion | ✅ fertig |
| 3 | Stellwerk: Gleisplan-Editor, Bereiche, Weichen schalten, Fahrstraßen | ✅ fertig |
| 4 | Steuerungen 1–5 mit Namen, Bereichszuordnung, Sicherung, Paketierung | ✅ fertig |

Aus Stufe 4 fehlt nur das ursprünglich angedachte eigene Dashboard. Der
Block *Anlage* auf der Startseite deckt ab, wofür es gedacht war:
Betriebszustand, Verbindung, Adresse mit QR-Code und wer gerade welche Lok
fährt.

Offen sind damit keine Ausbaustufen mehr, sondern einzelne Punkte:

- **Signale** lassen sich nur einzeln antippen oder als Teil einer
  Fahrstraße stellen; eine eigene Bedienung haben sie nicht.
- **Rote Ausleuchtung für besetzte Gleise** ist vorgesehen, aber ungenutzt:
  Die App hat keine Gleisfreimeldung.
- **Protokollfragen** im [Messprotokoll](docs/messprotokoll.md)

## An der Anlage prüfen

Die Checkliste für eine neue Anlage steht in
[docs/inbetriebnahme.md](docs/inbetriebnahme.md).

## Lizenz

Copyright (C) 2026 d3kardolino

GNU General Public License Version 3 (GPL-3.0), Text in [LICENSE](LICENSE).
Jeder darf die App nutzen, verändern und weitergeben; wer sie weitergibt,
muss den Quellcode mitliefern und dieselbe Lizenz verwenden.

LGB ist eine eingetragene Marke der Gebr. Märklin & Cie. GmbH. Dieses
Projekt ist unabhängig und steht in keiner Verbindung zu Märklin;
Produktnamen und Artikelnummern dienen nur dazu, die passende Hardware zu
benennen.
