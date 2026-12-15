# Bedienkonzept des Universal-Handys 55015

Grundlage der Oberfläche. Alle Angaben aus der Original-Bedienungsanleitung
LGB 55015, nachgelesen am 2026-11-03:
<http://www.id4you.de/gartenbahn/manuale/LGB_55015_Bedienungsanleitung.pdf>

## Aufbau des Geräts

Von oben nach unten: schwarze **STOP**-Taste, darunter die Anzeige mit der
roten Kontrollleuchte darüber, dann das Tastenfeld mit runden, dunklen
Tasten, und ganz unten das Bedienfeld mit den beiden roten Pfeiltasten und
der roten runden Taste dazwischen. Gehäuse LGB-rot, Tastenfeld hellgrau.

## Tasten

| Taste | Funktion |
|---|---|
| 1–8 | Lokfunktionen F1–F8 |
| **9** | **Lokbeleuchtung** |
| 0 | Lokadresse wechseln, Anzeige springt auf `L--` |
| F | Funktionswechsel; `F` + `1` Weichen, `F` + `2` Loks |
| STOP | Nothalt: unterbricht die Stromversorgung der **ganzen Anlage** |

Wörtlich: „Drücken Sie die Taste 9, um die Lokbeleuchtung ein- und
auszuschalten" und „Über die Tasten 1 bis 8 können Sie Lokfunktionen
auslösen". Die frühere Annahme, Taste 1 sei das Licht, war damit falsch.

## Fahren

„Rechte Pfeiltaste: vorwärts/schneller, linke Pfeiltaste:
rückwärts/langsamer." Jeder Druck ändert die Geschwindigkeit um **eine**
Fahrstufe; Halten beschleunigt oder bremst fortlaufend. Der Regler ist also
eine durchgehende Achse von rückwärts über null nach vorwärts — genau so
zeichnet die App den Balken, rot nach links, grün nach rechts, die Mitte ist
Halt.

Die **runde Taste** zwischen den Pfeilen hält die Lok an. Erneutes Drücken
im Stillstand wechselt die Fahrtrichtung, ohne dass die Lok anfährt.

Nach dem Anhalten muss die Pfeiltaste einmal losgelassen werden, bevor es in
die Gegenrichtung geht — bei Tipp-Bedienung ohnehin gegeben.

## STOP ist nicht der Lok-Halt

Die STOP-Taste unterbricht die Stromversorgung der gesamten Anlage, alle
Loks halten sofort. Sie entspricht damit `07 00 80 87`, nicht einem
Fahrbefehl mit Fahrstufe 0. Nochmaliges Drücken nach mindestens vier
Sekunden hebt den Nothalt auf; danach fahren alle Loks mit ihrer vorherigen
Einstellung weiter.

In der App ist die schwarze STOP-Taste deshalb der Schalter für den
Betriebszustand der Zentrale, und die runde rote Taste der Halt der
gewählten Lok.

## Details vom Gerät selbst

Aus Fotos des Originals (3. November 2026), die über die Anleitung
hinausgehen:

- Die Tasten sind dunkle Scheiben mit einem **dünnen dunkelroten Ring**.
- Die STOP-Taste ist **anthrazit**, nicht schwarz, und sitzt in einer
  vertieften Fassung am Kopfende.
- Das Tastenfeld ist eine eigene **Silberfläche** im roten Gehäuse.
- Die Anzeige ist eine **rote Sieben-Segment-Anzeige**; die App verwendet
  stattdessen ein helles Display, weil das so gewünscht war.
- Die Richtungstasten sind **freistehende Dreiecke, die nach außen zeigen**,
  mit der runden Halt-Taste dazwischen. Daneben stehen als Symbole eine Lok
  mit Pfeil nach oben bzw. unten und ein Gleichheitszeichen für den Halt.
- In Benutzungslage lesen sich die Tastenreihen 1–4, 5–8, dann 9 mit dem
  Sonnensymbol — genau wie im Mockup.

## Besitz und rote Kontrollleuchte

„Falls die gewählte Lokadresse von einem Mitspieler bedient wird, erlischt
die rote Kontrollleuchte über der Anzeige. Der Mitspieler kann die Lok
freigeben, indem er an seinem Handy die Lokadresse wechselt oder den Regler
mindestens 4 Sekunden lang auf null stellt."

Das deckt sich mit der Messung am Bus (5,03 s) und ist die Vorlage für die
Freigabe-Regeln der App, siehe [messprotokoll.md](messprotokoll.md).
