# Garden Railway Control

*Web control for LGB MTS II / MZS II via the 55060 PC interface*

[English version](README.md)

Web-App zur Steuerung einer LGB MZS II über das PC-Interface 55060.
Sie läuft als ein einziges Programm auf einem Rechner an der Anlage;
bedient wird sie per Browser von jedem Telefon, Tablet oder Computer im
WLAN.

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
| <img src="docs/bilder/fahrpult.png" alt="Fahrpult" width="300"> | <img src="docs/bilder/stellwerk.png" alt="Stellwerk" width="300"> |

Die App ist im Einsatz und an einer echten Anlage erprobt.

> **Anmerkung:** Getestet ist die App mit der Zentrale 55005 (MZS II). Mit der
> 55006 (MZS III) sollte sie auch laufen, das habe ich aber nicht ausprobiert.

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
ARM) ist die App noch nie gelaufen, da ich diese Hardware aktuell nicht habe.

## Kein Passwort

Die App hat absichtlich kein Passwort, denn sie soll einfach und
unkompliziert bleiben: Telefon nehmen, Lok wählen, losfahren.

Dafür kann jeder in deinem Netzwerk Züge steuern und Einstellungen ändern.
Achte deshalb darauf, dass es sicher ist:

- **WLAN schützen:** Nimm ein gutes WLAN-Passwort und gib es nur Leuten,
  die auch fahren dürfen. Für andere Besucher eignet sich ein Gast-WLAN.
- **Nicht ins Internet stellen:** Richte im Router keine Portfreigabe für
  die App ein.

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

## Noch offen

- **Signale** lassen sich nur einzeln oder über eine Fahrstraße stellen.
- **Besetzte Gleise** zeigt das Stellwerk nicht an.

## Mehr dazu

- [Checkliste für eine neue Anlage](docs/inbetriebnahme.md)
- [Protokoll des Interfaces 55060](docs/mzs2-protokoll.md)
- [Entwicklung](docs/entwicklung.md): App selbst bauen, Aufbau des Codes,
  neue Versionen veröffentlichen

## Wie die App entstanden ist

Den Code hat größtenteils eine KI (Claude) geschrieben. Idee, Vorgaben und
Messungen stammen von mir, und ich betreibe die App an meiner eigenen
Anlage. Es ist ein Hobbyprojekt ohne Gewähr: Probiere Neues erst im
Simulator aus und behalte deine Züge im Blick.

## Lizenz

Copyright (C) 2026 d3kardolino

GNU General Public License Version 3 (GPL-3.0), Text in [LICENSE](LICENSE).
Jeder darf die App nutzen, verändern und weitergeben; wer sie weitergibt,
muss den Quellcode mitliefern und dieselbe Lizenz verwenden.

Die eingebauten Bibliotheken haben eigene freie Lizenzen. Die App zeigt sie
auf der Startseite unter *Einrichtung · Lizenzen*, im Repo stehen sie in
[licenses.txt](web/public/licenses.txt).

LGB ist eine eingetragene Marke der Gebr. Märklin & Cie. GmbH. Dieses
Projekt ist unabhängig und steht in keiner Verbindung zu Märklin;
Produktnamen und Artikelnummern dienen nur dazu, die passende Hardware zu
benennen.
