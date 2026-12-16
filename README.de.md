# Garden Railway Control

*Web control for LGB MTS II / MZS II via the 55060 PC interface*

[English version](README.md)

Web-App zur Steuerung einer LGB MZS II über das PC-Interface 55060.
Ein einzelnes Go-Binary bringt den seriellen Treiber und die komplette
Oberfläche mit; bedient wird sie von jedem Gerät im WLAN per Browser.

Quelltext: <https://github.com/d3kardolino/garden-railway-control>

## Funktionen

- **Fünf Fahrpulte** nach dem Vorbild des Universal-Handys 55015: Stop,
  Übernahme-LED, Display, F1 bis F8, Licht und Richtungstasten auf einem
  Bildschirm.
- **Fahren neben den Handys:** Jedes Handy kann eine Lok übernehmen, die
  App zeigt, wer gerade fährt. Fällt das WLAN am Telefon aus, fährt die Lok
  weiter.
- **Doppeltraktion**, auch wenn eine Lok andersherum steht.
- **Lokverwaltung** mit Namen und eigenen Bildern.
- **Stellwerk** mit Gleisplan-Editor, Bereichen, Weichen und Fahrstraßen.
  Auch am Universal-Handy gestellte Weichen werden angezeigt.
- **Startseite** mit Betriebszustand, Verbindung und QR-Code fürs Telefon.
- **Simulator**, um alles ohne Anlage auszuprobieren.
- **Sicherung** der ganzen Einrichtung, eigenes App-Logo und Mitschnitt des
  Busverkehrs.

| Fahrpult | Stellwerk |
|---|---|
| <img src="docs/bilder/fahrpult.png" alt="Fahrpult" width="400"> | <img src="docs/bilder/stellwerk.png" alt="Stellwerk" width="400"> |

Die App ist im Einsatz und an einer echten Anlage erprobt.

## Schnellstart

1. **Herunterladen** und nach der Anleitung starten:

   | System | Download | Anleitung |
   |---|---|---|
   | Mac (M-Prozessor) | [herunterladen](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-macos-arm64.zip) | [Mac](docs/installation-macos.md) |
   | Windows 10/11 \* | [herunterladen](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-windows-amd64.exe) | [Windows](docs/installation-windows.md) |
   | Linux-PC | [herunterladen](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-amd64) | [Linux](docs/installation-linux.md) |
   | Raspberry Pi \* | [64 Bit](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-arm64) · [32 Bit](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-armv7) | [Linux](docs/installation-linux.md) |

2. **Im Browser öffnen:** <http://localhost:8099>

3. **Ausprobieren.** Die App startet im Simulator, eine Anlage ist dafür
   nicht nötig.

\* **Nicht getestet:** Unter Windows und auf dem Raspberry Pi (Linux auf
ARM) ist die App noch nie gelaufen da ich aktuell diese Hardware nicht habe.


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

Das Protokoll des Interfaces ist in
[docs/mzs2-protokoll.md](docs/mzs2-protokoll.md) beschrieben.

## Fahrpulte

Es gibt fünf Fahrpulte, eines je Telefon oder Tablet. Sie sind dem
Universal-Handy 55015 nachempfunden:

| Taste | Wirkung |
|---|---|
| Display antippen | Lok wählen |
| **×** neben dem Display | Lok freigeben |
| **+** | weitere Lok hinzufügen (Doppeltraktion) |
| Pfeil rechts / links | eine Fahrstufe mehr vorwärts / rückwärts |
| runde rote Taste | Lok anhalten; im Stand: Fahrtrichtung wechseln |
| 1 bis 8 | Funktionen F1 bis F8 |
| Lichtsymbol | Licht ein und aus |
| Weichensymbole | zum Stellwerk |
| schwarze STOP-Taste | Nothalt der **ganzen Anlage** |

### Doppeltraktion

Über **+** steuert ein Regler mehrere Loks gemeinsam. Das geschieht nur in
der App, kuppeln musst du die Loks selbst.

- **Im Stand** lässt sich jede stehende Lok hinzufügen. Steht sie
  andersherum auf dem Gleis, markiere sie mit ⇄.
- **Während der Fahrt** geht nur eine Lok, die genauso schnell in dieselbe
  Richtung fährt.

Alle anderen Loks sind ausgegraut, der Grund steht daneben. Im Modus
„Exklusiv“ gibt es keine Doppeltraktion.

## Lokverwaltung

Unter *Einrichtung · Loks* gibst du jeder Lok einen Namen und lädst ein
Bild hoch, zum Beispiel ein eigenes Foto.

**Tipp:** Passende Bilder vieler Modelle bietet LGB als
[Lokbilder für die Central Station](https://www.lgb.de/service/technische-informationen/lokbilder)
zum Herunterladen an.

## Stop und Go

Die schwarze STOP-Taste im Fahrpult hält die ganze Anlage an, ein weiterer
Druck gibt sie wieder frei. **Alle Loks fahren dann mit ihrer vorherigen
Geschwindigkeit weiter.** Ob die Anlage gerade läuft, steht auf der
Startseite unter *Fahrstrom*.

Nach dem Start kennt die App den Zustand noch nicht, denn die Zentrale
meldet ihn erst beim nächsten Wechsel. Von selbst schaltet die App die
Anlage weder ein noch aus.

## Wer steuert welche Lok?

Eine Lok wird immer nur von einer Stelle gesteuert: von einem Fahrpult der
App oder von einem Handy.

- **Lok abgeben:** Wähle sie mit × ab, auch während der Fahrt. Sie fährt
  weiter, und ein anderes Fahrpult oder Handy kann sie übernehmen. Eine
  stehende Lok wird nach fünf Sekunden von selbst frei.
- **Ein Handy übernimmt:** Das geht jederzeit. Dein Fahrpult zeigt es an und
  ist gesperrt, bis das Handy die Lok freigibt. Dazu dort eine andere Lok
  wählen oder den Regler fünf Sekunden auf null lassen.
- **Vorsicht beim Übergeben an ein Handy:** Es gilt sofort die
  Reglerstellung des Handys. Die Lok kann dadurch plötzlich schneller
  werden oder die Richtung wechseln.
- **Verbindung weg:** Verliert das Telefon das WLAN, **fährt die Lok
  weiter**.

**Co-Pilot oder Exklusiv?** Normalerweise fährt die App als Co-Pilot, und
Handys dürfen Loks übernehmen. Unter *Einrichtung · Interface* lässt sich
das mit „Exklusiv“ verhindern. Das klappt aber nur mit einer einzigen Lok,
jede weitere bleibt stehen.

Die technischen Einzelheiten stehen in der
[Protokolldoku](docs/mzs2-protokoll.md).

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
