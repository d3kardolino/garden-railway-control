# Das Protokoll der LGB MZS II am PC-Interface 55060

Vollständige Beschreibung des Telegrammformats, so wie es sich an einer
echten Anlage verhält. Entstanden beim Bau einer Steuerungssoftware im
November 2026.

**Woher das Wissen stammt.** Alles beruht auf eigenem
Mitschneiden des Busverkehrs, in zwei Schritten:

1. **Die Vorarbeit.** Verkehr zwischen PC-Interface
   und Zentrale selbst mitgeschnitten und daraus eine erste Beschreibung
   der Telegramme abgeleitet. Sie war die Grundlage der Software.
2. **Die Messungen im Projekt.** Am 3. bis 5. November 2026 wurde diese
   Beschreibung an der Anlage Punkt für Punkt nachgeprüft: Zentrale 55005
   mit Interface 55060 (Antwort auf `0x12`: `13 00 20 33`), gegen zwei
   Universalhandys 55015, Mitschnitt in beide Richtungen. Am 13. und
   14. Dezember 2026 kamen weitere Messungen hinzu.

Die einzige Quelle von LGB selbst ist die Bedienungsanleitung des
Universal-Handys 55015; sie beschreibt die Bedienung, nicht das Protokoll.

**Zur Belastbarkeit der Angaben.** Jede Aussage ist eingeordnet:

- **Vorarbeit, bestätigt** — stand schon in der ersten Beschreibung und
  hat sich bei den Messungen im Projekt bestätigt.
- **gemessen** — erst bei den Messungen im Projekt gefunden.
- **korrigiert** — in der Vorarbeit anders gedeutet; die Messungen im
  Projekt haben die Deutung richtiggestellt.
- **offen** — weder belegt noch ausgeschlossen.

## Physikalische Ebene

*Vorarbeit, bestätigt.* Serielle Schnittstelle, **9600 Baud, 8 Datenbits,
keine Parität, ein Stoppbit**, keine Flusssteuerung. Am Mac über einen
USB-Seriell-Adapter; der hier verwendete hat einen FTDI-Chip und braucht
unter macOS keinen Treiber.

## Rahmenformat

*Vorarbeit, bestätigt.* Jedes Telegramm ist **genau vier Bytes** lang:

| Byte | Inhalt |
|---|---|
| 0 | `CMD` — Befehl |
| 1 | `ADR` — Adresse, Bit 7 trägt bei Lokbefehlen die Sperre |
| 2 | `DATA` — Nutzdaten |
| 3 | `XOR` — Prüfsumme: `CMD ^ ADR ^ DATA` |

Beispiel: `01 05 27 23` — Lok 5, exklusiv, vorwärts, Fahrstufe 6.

### Synchronisieren auf den Datenstrom

*gemessen.* Die Leitung kennt **keine Start- oder Stoppmarke**. Die
Ausrichtung lässt sich nur über die Prüfsumme finden, und ein zufällig
stimmendes Viererpaket kommt etwa alle 256 Bytes vor. Wer sich neu
einklinkt, sollte deshalb **zwei aufeinanderfolgende gültige Telegramme**
abwarten, bevor er der Ausrichtung traut.

Unmittelbar nach dem Öffnen des Ports erscheint regelmäßig
`00 00 00 00` — ein Artefakt des Leitungsaufbaus, dessen Prüfsumme
zufällig stimmt. Es ist kein Befehl.

## Befehlsübersicht

| CMD | Richtung | Bedeutung |
|---|---|---|
| `0x01` | beide | Fahrbefehl |
| `0x02` | beide | Funktion schalten |
| `0x03` | beide | Magnetartikel (Weiche, Signal) |
| `0x06` | RX | Statusmeldung zu einer Lok |
| `0x07` | beide | **Go und Stop der Zentrale** |
| `0x10` / `0x11` | TX / RX | **Echtheitsprüfung** (Challenge-Response) |
| `0x12` / `0x13` | TX / RX | Hardware-Abfrage und Antwort |
| `0x14` | TX | ohne erkennbare Wirkung |
| `0x15` | beide | dauerhafter Speicher, Bedeutung unbekannt |
| `0x16` | TX | ohne erkennbare Wirkung |

## Die Adresse und das Sperr-Bit

*Vorarbeit, bestätigt — und der wichtigste Punkt des ganzen Protokolls.*

Bei Lokbefehlen (`0x01`, `0x02`, `0x06`) tragen die **Bits 0 bis 6** die
Lokadresse, **Bit 7** entscheidet über den Besitz:

| Bit 7 | Wirkung |
|---|---|
| **0** — exklusiv | Die Zentrale belegt die Lok für den Absender. Am Universalhandy, das sie bedienen will, **erlischt die rote Kontrollleuchte**. Das Handy sendet dann für diese Lok gar nichts mehr, auch wenn der Regler bewegt wird (gemessen am 14. Dezember 2026). |
| **1** — transparent | Die Lok bleibt frei; jedes Handy kann sie jederzeit übernehmen. |

Bei Magnetartikeln (`0x03`) hat die Adresse diese Bedeutung nicht; dort
zählt das ganze Byte.

Exklusiv sperren kann ein Gerät **nur eine Lok zugleich** (siehe unten,
„Ein Gerät sperrt höchstens eine Lok"). Diese Software fährt deshalb
standardmäßig transparent.

### Besitz ist wechselseitig und absolut

*gemessen.* Hält ein **Universalhandy** eine Lok, so ist sie für das
Interface vollständig tot: Fahrbefehle gehen fehlerfrei auf die Leitung,
die Zentrale verwirft sie jedoch stillschweigend. Es gibt **keine
Fehlermeldung** und keine Möglichkeit, den Besitz abzufragen.

Umgekehrt genauso: Was das Interface exklusiv belegt hat, kann das Handy
nicht bedienen.

*gemessen am 9. Dezember 2026.* Universalhandys fahren **immer exklusiv**
(Bit 7 der Adresse gelöscht, `01 05 …`). Das gilt auch, wenn das Interface
dieselbe Lok gerade transparent fährt (`01 85 …`): Ein Handy kann jederzeit
eingreifen, etwa mitten in einer Fahrt der App einen Halt geben, und hält
die Lok von da an. Bis es sie mit `06 <adresse> 01` freigibt, sind auch
**transparente** Fahrbefehle des Interfaces für diese Lok wirkungslos.
Unmittelbar nach der Freigabe greifen sie wieder.

Eine Software erkennt den Eingriff an den Fahrtelegrammen des Handys, die
sie mitliest, und das Ende an seiner Freigabe. Dazwischen hat es keinen
Sinn, die Lok vom Interface aus zu steuern.

### Ein Gerät sperrt höchstens eine Lok

*gemessen.* Die Zentrale lässt jedes Gerät am Bus **nur eine Lok exklusiv
halten** — so, wie ein Universalhandy immer nur eine Adresse im Display
hat. Das Interface ist für die Zentrale ein einziges Gerät, gleich wie
viele Fahrpulte eine Software darüber anbietet.

Hält das Interface eine Lok exklusiv, verwirft die Zentrale den
exklusiven Fahrbefehl für jede weitere Lok stillschweigend, wie bei einer
fremd belegten Lok. Es gewinnt die zuerst belegte; sie bleibt es, bis das
Interface sie mit `06 <adresse> 01` freigibt.

Gemessen am 9. Dezember 2026 mit einer Doppeltraktion aus Lok 5 und
Lok 21, beide Fahrbefehle im Abstand von 31 ms:

| Sperr-Bit | Abstand | Ergebnis |
|---|---|---|
| exklusiv | 30 ms | nur Lok 5 fährt |
| exklusiv | 300 ms | nur Lok 5 fährt |
| transparent | 30 ms | beide fahren |
| transparent | 300 ms | beide fahren |

Am Takt liegt es damit nicht, sondern an der Sperre. Für eine Software
mit mehreren Fahrpulten heißt das: **Mehr als eine Lok gleichzeitig lässt
sich nur transparent fahren** — eine Doppeltraktion ebenso wie zwei
Fahrpulte mit zwei verschiedenen Loks.

Ob ein exklusiver Befehl für die eine Lok und transparente für alle
weiteren nebeneinander funktionieren, ist ungeprüft; gemessen sind nur
„alles exklusiv" und „alles transparent". Für diese Software spielt es
keine Rolle mehr: Sie fährt als Co-Pilot alles transparent.

### Wie eine Lok wieder frei wird

*Vorarbeit, bestätigt und nachgemessen; deckt sich mit der Anleitung des
55015.* Ein Handy gibt eine Lok
frei, wenn es

- auf eine **andere Lokadresse wechselt**, oder
- den Regler **auf null stellt und dort stehen lässt**.

**Die Freigabe wird angesagt.** Das Handy schickt dann von sich aus
`06 <adresse> 01`. Wer mitliest, braucht also keine Zeitmessung, um sie zu
bemerken — ein Zeitablauf taugt nur als Rückfallebene für den Fall, dass
das Telegramm verlorengeht.

Die Vorarbeit nannte dafür 4 bis 5 Sekunden; gemessen wurden im Projekt
**5,03 Sekunden** vom Stillstand bis zu diesem Telegramm.
Eine eigene Rückfallfrist muss **deutlich darüber** liegen, sonst gibt sie
die Lok frei, bevor das Handy es tut, und ein zweiter Teilnehmer greift
nach einer Lok, die noch jemandem gehört. In dieser Software sind es
8 Sekunden.

### Drei Fallstricke beim Besitz

*alle gemessen.*

**Ein Handy mit Regler auf Fahrstufe gibt nie frei.** Steht der Regler
nicht auf null, meldet das Handy keinen Stillstand — auch dann nicht, wenn
die Lok tatsächlich steht, etwa weil die Zentrale auf Stop steht. Die Lok
bleibt dann unbegrenzt belegt. Eine Software, die auf die Freigabe wartet,
wartet in diesem Fall ewig; sie sollte das sichtbar machen, statt es für
einen eigenen Fehler zu halten.

**Nach einer Freigabe gilt sofort die Reglerstellung des neuen Besitzers.**
504 ms nach `06 05 01 02` schickte das Handy `01 05 03 07` — Fahrstufe 2
rückwärts, während die Lok zuvor vorwärts gefahren war. Der Regler am Handy
stand eben dort. Wer eine **fahrende** Lok freigibt, muss damit rechnen,
dass sie augenblicklich auf eine andere Fahrstufe und womöglich die
Gegenrichtung springt. Bei einem dieser Versuche fiel die Zentrale 351 ms
später auf Stop — vermutlich Überlast durch den Richtungswechsel unter
Last.

**Genau das ist aber auch die Übergabe im Lauf.** Will man einen fahrenden
Zug an ein Handy übergeben, ist die Freigabe während der Fahrt der Weg
dazu — sofern der Regler des Handys vorher passend steht.

### Wie oft ein Handy sendet

*gemessen.* Solange der Regler bewegt wird, schickt ein Universalhandy
etwa **alle 400 ms** ein Fahrtelegramm. Steht er still, schweigt es, bis
die Freigabe fällig ist. Aus dem Ausbleiben von Telegrammen lässt sich
also **nicht** auf eine Freigabe schließen.

## `0x01` — Fahrbefehl

*Vorarbeit, bestätigt.*

```
01  ADR  DATA  XOR
```

Das Datenbyte:

| Bits | Bedeutung |
|---|---|
| 5 | gesetzt = **vorwärts**, gelöscht = rückwärts |
| 0–4 | Fahrstufe, siehe unten |

| Wert | Bedeutung |
|---|---|
| `0x00` | Halt mit Auslauf |
| `0x01` | **Nothalt** ohne Auslauf |
| `0x02` … `0x0F` | Fahrstufe **1 bis 14** |

Die Verschiebung um eins ist der Grund, warum Fahrstufe 1 als `0x02` auf
die Leitung geht: Der Wert `0x01` ist für den Nothalt belegt.

Beispiele:

| Telegramm | Bedeutung |
|---|---|
| `01 05 27 23` | Lok 5, exklusiv, vorwärts, Stufe 6 |
| `01 85 06 82` | Lok 5, transparent, rückwärts, Stufe 5 |
| `01 05 20 24` | Lok 5, exklusiv, Halt mit Auslauf |
| `01 05 21 25` | Lok 5, exklusiv, Nothalt |

## `0x02` — Funktionen

*Vorarbeit, bestätigt; die Zuordnung zu den Tasten des Handys stammt aus dessen
Anleitung.*

```
02  ADR  DATA  XOR
```

| DATA | Funktion |
|---|---|
| `0x80` | Lokbeleuchtung |
| `0x11` … `0x18` | F1 bis F8 |

Beispiele: `02 05 80 87` schaltet das Licht von Lok 5, `02 05 13 14`
deren F3.

Es sind **Umschaltbefehle**, kein Ein und Aus: Jedes Telegramm kippt den
Zustand. Die Zentrale meldet den Zustand nicht zurück, eine Software muss
ihn also mitführen und bleibt nach einem Neustart ahnungslos.

Am Universalhandy liegt die **Beleuchtung auf Taste 9**, die Tasten 1 bis 8
lösen F1 bis F8 aus.

## `0x03` — Magnetartikel

*Vorarbeit, bestätigt; die Benennung der Lagen ist am 13. Dezember 2026
korrigiert.*

```
03  ADR  DATA  XOR
```

`ADR` ist die Magnetartikeladresse **1 bis 128** (volles Byte, kein
Sperr-Bit). `DATA` wählt eine der beiden Spulen des Antriebs:

| DATA | Taste am Universalhandy | Anzeige am Handy |
|---|---|---|
| `0x00` | rechts | **Abzweig** |
| `0x01` | links | **gerade** |

Beispiele: `03 01 00 02` legt Weiche 1 auf Abzweig, `03 01 01 03`
zurück auf gerade.

Die Vorarbeit benennt es umgekehrt (`0x00` = gerade), und so hielt es
auch diese Software bis zum 13. Dezember.
Gemessen wurde dann an der Anlage, welches Byte welche Taste des Handys
sendet; die Grafik des Handys zeigt rechts den Abzweig. Die Software folgt
seitdem dem Handy.

Ob eine echte Weiche dabei tatsächlich gerade oder abzweigend steht, hängt
davon ab, wie ihr Antrieb angeschlossen ist. Dafür gibt es im Gleisplan je
Weiche die Einstellung *Lage umgedreht*. Beim Umstellen der Benennung wurde
sie an der eigenen Anlage für alle Weichen umgekehrt, sodass die Weichen
physisch so schalten wie vorher.

**Handys melden ihre Weichenbefehle.** *gemessen am 13. Dezember 2026.*
Schaltet ein Universalhandy eine Weiche, kommt beim PC dasselbe Telegramm
an, je Tastendruck genau eines, von beiden Handys gleich. Die Vorarbeit
hielt das für unsichtbar. Eine Rückmeldung der Zentrale selbst gibt es
dagegen nicht, und Weichen, die seit dem Start niemand geschaltet hat,
bleiben unbekannt.

Antriebe ziehen beim Umlaufen viel Strom. Mehrere Weichen sollten deshalb
**nacheinander mit Pause** geschaltet werden — bewährt haben sich 400 ms.
Das Universalhandy arbeitet eine Fahrstraße aus demselben Grund einzeln ab.

## `0x06` — Statusmeldung

*gemessen.* Kommt nur von der Zentrale.

| DATA | Bedeutung |
|---|---|
| `0x01` | Lok wurde **freigegeben** |
| sonst | Lok ist **belegt**; Bit 5 trägt die Fahrtrichtung |

Dasselbe Telegramm taugt zum Senden: `06 05 01 02` gibt Lok 5 frei.

### Eine Lok belegen, ohne sie zu bewegen

*gemessen.* Es gibt kein eigenes „Belege diese Lok"-Telegramm. Wer eine Lok
für sich beanspruchen will, schickt einen **Fahrbefehl mit Fahrstufe 0**
und gelöschtem Bit 7 — etwa `01 05 20 24`. Die Lok steht weiterhin still,
ist aber belegt, und am Handy erlischt die Kontrollleuchte.

Freigeben geht mit `0x06` und Datenbyte `0x01`.

## `0x07` — Go und Stop

*gemessen.* `0x07` schaltet den Fahrbetrieb der ganzen Anlage:

| Telegramm | Wirkung |
|---|---|
| `07 00 81 86` | **Go** — Fahrbetrieb ein |
| `07 00 80 87` | **Stop** — Fahrstrom der ganzen Anlage aus |

Beim Verbinden sendet die App deshalb kein `0x07`; ob die Anlage fährt,
entscheidet der Mensch.

Verhalten der Zentrale:

- Sendet der PC Go oder Stop, **quittiert die Zentrale nach 130 bis
  190 ms mit demselben Telegramm** — aber nur, wenn sich der Zustand
  wirklich ändert. Ein Go auf eine bereits fahrende Anlage bleibt
  unbeantwortet.
- Eigene Zustandswechsel meldet sie **von sich aus** — auch den, den der
  STOP-Knopf eines Handys auslöst.
- Es gibt **keine Abfrage** des Zustands. Wer sich neu verbindet, weiß ihn
  nicht und sollte das zugeben, statt zu raten.
- Fällt die Zentrale nach einem Go sofort wieder auf Stop, deutet das auf
  **Kurzschluss oder Überlast**.
- Stop schaltet nur den Fahrstrom ab. Die Zentrale **behält die
  Fahrstufen**, und nach Go fahren die Loks mit ihnen weiter. Eine
  Software darf sie bei Stop also nicht auf 0 setzen: Wer eine Lok während
  des Stops neu belegt und dabei Stufe 0 meldet, überschreibt die
  gemerkte Fahrstufe, und die Lok bleibt nach Go stehen.

**Wichtig für die Fehlersuche:** Solange die Zentrale auf Stop steht, gehen
alle Telegramme fehlerfrei raus, ohne dass sich etwas rührt. Bleibt eine
Reaktion aus, lohnt der erste Blick auf den Betriebszustand.

## `0x10` / `0x11` — Echtheitsprüfung

*korrigiert am 13. Dezember 2026; die Vorarbeit las die Antwort als
Firmware v4.0.*

Abfrage `10 C 00 XOR`, Antwort `11 00 R XOR`. Das zweite Byte der Abfrage
ist eine **Herausforderung** `C`, und das Interface antwortet mit einem
daraus berechneten Wert:

```
R = ((C + 1) XOR 0xB2) − 0x56     (mod 256)
```

An der Anlage gemessen mit acht Herausforderungen, darunter die Randwerte
`00` und `FF`. Alle Antworten folgen der Formel und kamen jeweils 10 bis
25 ms nach der Abfrage:

| Abfrage | Antwort |
|---|---|
| `10 CB 00 DB` | `11 00 28 39` |
| `10 01 00 11` | `11 00 5A 4B` |
| `10 2A 00 3A` | `11 00 43 52` |
| `10 7F 00 6F` | `11 00 DC CD` |
| `10 80 00 90` | `11 00 DD CC` |
| `10 FE 00 EE` | `11 00 F7 E6` |
| `10 00 00 10` | `11 00 5D 4C` |
| `10 FF 00 EF` | `11 00 5C 4D` |

Die bisher gemessene Antwort `0x28` ist also kein „v4.0“, sondern das
Ergebnis der fest gesendeten Herausforderung `0xCB`. Eine Versionsangabe
steckt in `0x11` nicht.

Die App sendet beim Verbinden eine zufällige Herausforderung, prüft die
Antwort und zeigt das Ergebnis auf der Einrichtungsseite unter *Status*
an. Gesperrt wird dabei nichts. Der Simulator antwortet nach derselben
Formel.

## `0x12` / `0x13` — Hardware

*Vorarbeit, bestätigt.* Abfrage `12 00 00 12`, Antwort `13 00 20 33`:
**Revision 0x20**.

## `0x15` — ein dauerhafter Speicher, keine Bedingung für die Sperre

*korrigiert am 14. Dezember 2026; bis dahin galt `0x15` als Geräte-ID, ohne
die die Sperre nicht greift.*

Nach jedem Verbindungsaufbau meldet das Interface ein Telegramm
`15 hi lo XOR`. Was man ihm als `0x15` schickt, übernimmt es dauerhaft —
der Wert übersteht einen Stromausfall — und meldet ihn danach zurück.
Quittiert wird nichts.

| Telegramm | gemessen |
|---|---|
| `15 FF FF 15` | Ausgangszustand des Geräts |
| `15 03 03 15` | nachdem `15 03 03` gesendet wurde |
| `15 00 03 16` | nachdem `15 00 03` gesendet wurde |

**Mit der Sperre hat dieser Speicher nichts zu tun.** Am
14. Dezember 2026 griff die Sperre mit `FF FF` genauso wie mit `03 03`:
in derselben Sitzung, nach dem Neuverbinden und nach dem Stromlos-Machen
des Interfaces. Wozu der Speicher dient, ist unbekannt.

Am 3. November 2026 sah es anders aus: Mit `FF FF` blieb die LED am
Handy an, nach `15 03 03` ging sie aus. Daraus entstand die Deutung als
Geräte-ID. Warum die Sperre damals erst nicht griff, ist offen. Ein
Kandidat ist die später gemessene Regel „ein Gerät sperrt höchstens eine
Lok“: Hielt das Interface schon eine andere Lok exklusiv, wäre genau
dieses Bild entstanden.

Jedes Gerät am LGB-Bus hat eine eigene Nummer von 1 bis 7, die
Universalhandys ab Werk 1 und 2 (Anleitung des 55015). Wo das Interface
seine eigene Nummer herhat, ist unbekannt. Nötig ist es für den Betrieb
nicht, sie zu kennen.

## `0x14` und `0x16`

*gemessen am 14. Dezember 2026.*

Die Vorarbeit führte `14 00 01 15` als „P-Software-Modus“ und deutete
`16 00 00 16` als ID-Zuweisung. An der Anlage zeigten `14 00 03 17` und
`16 00 00 16` **keine erkennbare Wirkung**: Das Interface antwortet
nicht, der `0x15`-Speicher bleibt unverändert. Nach
`16 00 00 16` kommen Handy-Telegramme weiter an, Fahrbefehle des PC
wirken, und die Sperre greift. Diese Software sendet keins von beiden.

## Kein Echo eigener Telegramme

*gemessen.* Das Interface **spiegelt nicht zurück**, was der PC gesendet
hat. Alles, was empfangen wird, stammt also von einem anderen Teilnehmer —
einem Handy oder der Zentrale. Darauf lässt sich die Unterscheidung
„eigen oder fremd" stützen, ohne das Sperr-Bit zu bemühen (das hilft dabei
ohnehin nicht, weil die eigene Software im exklusiven Modus genauso sendet
wie ein Handy).

## Fahrstraßen

*aus der Anleitung des 55015.* Fahrstraßen sind „eine Reihe von
Magnetartikeln, die zusammen geschaltet werden". Sie liegen **im Handy**,
nicht in der Zentrale, und werden als einzelne Stellbefehle nacheinander
abgespielt. Es gibt **kein eigenes Protokoll** dafür: Wer Fahrstraßen
anbieten will, speichert die Liste selbst und sendet ganz normale
`0x03`-Telegramme.

## Grenzen der MZS II

*Vorarbeit, bestätigt.*

| | |
|---|---|
| Lokadressen | 0 bis 22 |
| Fahrstufen | 14 |
| Funktionen | Licht und F1 bis F8 |
| Magnetartikel | 1 bis 128 |
| Geräte am Bus | 7 |

## Zeitverhalten

*gemessen.* Zwischen Telegrammen genügen **30 ms** Pause; die Zentrale
verschluckt dabei nichts. Für aufeinanderfolgende Magnetartikel sind
**400 ms** angemessen, damit nicht mehrere Antriebe gleichzeitig Strom
ziehen.

Ein **zyklischer Refresh** fahrender Loks kam in keinem Mitschnitt vor
und war nicht nötig: Eine Lok behält ihre Fahrstufe ohne Auffrischung. Ob das über
sehr lange Zeiträume gilt, ist **offen**.

## Was die Messungen an der Vorarbeit geändert haben

Die erste Beschreibung hat sich fast vollständig bestätigt: Rahmenformat,
Prüfsumme, Fahrbefehle, Magnetartikel und das Format der Abfragen
`0x10` und `0x12`. (Die Antwort auf `0x10` ist allerdings keine
Firmware-Version, sondern eine Echtheitsprüfung, siehe dort.)
Das als ID-Zuweisung gedeutete `16 00 00 16` bewirkt nichts. Die
zwischenzeitliche Deutung von `0x15` als Geräte-ID, ohne die die Sperre
nicht greift, hat sich am 14. Dezember 2026 nicht bestätigt.

Neu hinzugekommen sind im Projekt: dass ein Gerät nur eine Lok zugleich
sperren kann; dass der Besitz
absolut ist und wie eine Lok ohne Fahrt belegt wird; die drei Fallstricke
bei der Freigabe; das fehlende Echo eigener Telegramme; und das
Zeitverhalten. Das Sperr-Bit selbst und die Freigabe nach einigen
Sekunden Stillstand standen schon in der Vorarbeit.

## Offene Fragen

1. Warum die Sperre am 3. November 2026 zunächst nicht griff (siehe
   `0x15`).
2. Ob fahrende Loks über Stunden einen Refresh brauchen. Am
   12. Dezember 2026 lief Lok 21 72 Minuten ohne einen einzigen
   Fahrbefehl; ob sie dabei durchfuhr, zeigt der Mitschnitt nicht. Ein
   eigener Dauerlauf dazu wird nach Entscheidung vom 14. Dezember 2026
   nicht gemacht; die Frage bleibt offen, bis eine Lok tatsächlich stehen
   bleibt.
3. Ob andere Interface-Stände sich anders verhalten. Geprüft ist nur ein
   55060 mit der Antwort `13 00 20 33` auf `0x12`.

## Prüfbarkeit

Die Beispieltelegramme in diesem Dokument stehen als Test im Quelltext
(`internal/station/mzs/doc_example_test.go`) und werden bei jedem
Testlauf gegen den Kodierer gehalten. Beim Schreiben waren zwei davon von
Hand ausgerechnet — und beide falsch.

## Quellen

- Vorarbeit: eigene Mitschnitte des Busverkehrs und die daraus abgeleitete
  erste Telegrammbeschreibung von d3kardolino.
- Messungen im Projekt, November und Dezember 2026, Mitschnitte in
  [messprotokoll.md](messprotokoll.md).
- LGB, Bedienungsanleitung Universal-Handy 55015:
  <http://www.id4you.de/gartenbahn/manuale/LGB_55015_Bedienungsanleitung.pdf>
