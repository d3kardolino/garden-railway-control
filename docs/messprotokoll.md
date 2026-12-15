# Messprotokoll

Alle Messungen an der echten Anlage, in zeitlicher Reihenfolge, mit den
Telegrammen, wie sie auf dem Bus standen. Was daraus über das Protokoll
folgt, steht geordnet in [mzs2-protokoll.md](mzs2-protokoll.md). Die
Checkliste für eine neue Anlage steht in
[inbetriebnahme.md](inbetriebnahme.md).

Spätere Messungen haben einzelne frühere Aussagen widerlegt. Die alten
Abschnitte bleiben stehen, sind an diesen Stellen aber gekennzeichnet.

## Messung am echten System, 2026-11-03

Interface 55060 an einem FTDI-Adapter (`0403:6001`, unter macOS
`/dev/cu.usbserial-…`), Zentrale 55005.

Bestätigt:

- **Verbindung.** `10 CB 00 DB` → `11 00 28 39`,
  `12 00 00 12` → `13 00 20 33`. Die damalige Deutung „Firmware v4.0“ war
  falsch: `0x28` ist die Antwort auf die Herausforderung `0xCB`, siehe
  den Abschnitt vom 13. Dezember.
- **Kein Echo eigener Telegramme.** Vom PC gesendete Fahr-, Funktions- und
  Weichenbefehle tauchen nicht als RX wieder auf. Die Annahme „RX-Telegramme
  sind fremd" trägt also.
- **Leitungsqualität.** Nach dem Öffnen des Ports verwirft der Parser drei
  Bytes, danach über eine Viertelstunde Betrieb keines mehr.
- **Ruhiger Bus.** Im Leerlauf sendet die Zentrale nichts; es gibt kein
  zyklisches Polling, das der Scheduler einplanen müsste.
- **Mindestabstand 30 ms** reicht, nichts wurde verschluckt.

Mitschnitt eines Universal-Handys (16:53 Uhr), Lok 5:

- **Empfangsrichtung stimmt vollständig.** Fahrstufen 1–4 vorwärts
  (`01 05 22 26` … `01 05 25 21`), zurück bis Halt, dann rückwärts 1–5
  (`01 05 02 06` … `01 05 06 02`) und wieder bis `01 05 00 04`. Alle
  Telegramme tragen Adressbit 7 = 0 und werden korrekt als Handy-Verkehr
  erkannt.
- **Das Handy sendet rund alle 400 ms**, solange der Regler bewegt wird.
- **Automatische Freigabe nach 5,03 s Stillstand**, als `06 05 01 02`. Die
  Angabe „4–5 Sekunden" aus der Dokumentation ist damit bestätigt. Der
  Fallback in `state.Layout.HandheldIdleRelease` steht deshalb auf 8 s: er
  darf dem Freigabe-Telegramm nicht zuvorkommen.

Neu gegenüber der Dokumentation:

- **`0x07` ist Go und Stop der Zentrale.** Verifiziert am 2026-11-03 in
  beide Richtungen:

  | Telegramm | Bedeutung |
  |---|---|
  | `07 00 81 86` | Fahrbetrieb (Go) |
  | `07 00 80 87` | Stop |

  Drückt man STOP an der Zentrale, meldet sie das unaufgefordert. Sendet der
  PC eines der beiden, **quittiert die Zentrale nach 130 bis 190 ms mit
  demselben Telegramm — aber nur, wenn sich der Zustand wirklich ändert.**
  Ein Go an eine bereits fahrende Anlage bleibt unbeantwortet. Fahr-,
  Funktions- und Weichenbefehle quittiert sie nie.

  Beim ersten Test hat die App beim Verbinden `07 00 81 86` und direkt
  danach `07 00 80 87` gesendet und die Anlage damit jedes Mal
  stillgelegt. Seitdem sendet der Verbindungsaufbau kein `0x07` mehr; Go
  und Stop sind Bedienelemente.

  Da es kein Abfrage-Telegramm für den Zustand gibt und die Zentrale ihn nur
  bei Änderungen meldet, gilt er nach dem Verbinden als **unbekannt**, bis sie
  sich meldet. Die Oberfläche sagt das auch so.

- **Die Sperre greift nur mit eigener Geräte-ID — und dann zuverlässig.**
  *(Am 14. Dezember 2026 nicht bestätigt: Die Sperre griff auch mit
  `15 FF FF 15`. Siehe die Messung von dem Tag.)*
  Beim ersten Versuch blieb die rote LED am Universalhandy an und der
  Bediener konnte jederzeit eingreifen, obwohl die App exklusiv sendete
  (Adresse `05`, ohne Bit 7). Ursache war das leere ID-Register des
  Interfaces (`15 FF FF 15`). Nach dem Setzen auf ID 3 war die LED während
  einer 25-Sekunden-Fahrt aus und die Lok nicht übernehmbar.

  Später, am 9. Dezember 2026, zeigte sich die Grenze: **Das Interface kann
  nur eine Lok zugleich sperren.** Bei einer Doppeltraktion fuhr exklusiv
  nur die erste Lok, transparent beide. Seitdem fährt die App standardmäßig
  als Co-Pilot (transparent); siehe die Protokolldoku, Abschnitt „Ein Gerät
  sperrt höchstens eine Lok".

  Lehre fürs Vorgehen: Der Bus allein hatte die Sperre zunächst
  fälschlich bestätigt. In beiden frühen Durchläufen kam während der Fahrt
  kein Handy-Telegramm — das war aber nur die Stille eines Handys, das
  niemand bediente, kein Nachweis. Für so eine Aussage muss der Regler
  nachweislich bewegt worden sein.

- **Die Sperre wirkt in beide Richtungen.** Hält ein Universalhandy eine Lok,
  **verwirft die Zentrale alles, was das Interface für diese Lok sendet** —
  Fahrstufen wie Halt, ohne jede Rückmeldung. Nachgestellt am 2026-11-03:
  Handy übernimmt Lok 5 mit `01 05 22 26` (Fahrstufe 1), danach bleiben ein
  gesendetes `01 05 24 20` und ein `01 05 20 24` wirkungslos, die Lok kriecht
  unbeirrt weiter.

  **Ein `06 <Lok> 01` vom PC hilft dagegen nicht.** Es gibt nur den eigenen
  Anspruch frei, nicht den eines anderen Teilnehmers; ebenfalls ausprobiert,
  ohne jede Wirkung. Die Lok kommt erst zurück, wenn das Handy sie selbst
  freigibt: Regler auf Null und rund fünf Sekunden warten, oder am Handy
  eine andere Lok anwählen.

  **Die Falle dabei:** Fällt die Zentrale aus (Stop, Überlast), während der
  Regler am Handy auf einer Fahrstufe steht, bleibt die Lok stehen — das
  Handy meldet aber nie Stillstand und gibt sie folglich nie frei. Sie
  gehört ihm dann unbegrenzt weiter. Genau das ist am 3. November passiert:
  Um 19:47 übernahm ein Handy Lok 5 mit Fahrstufe 2 rückwärts, 351 ms später
  fiel die Zentrale ab, und von da an war die Lok für den PC tot — über
  mehrere Neustarts der App hinweg, ohne den geringsten Hinweis. Eine
  komplette Fahrprobe um 20:27 lief dadurch ins Leere, obwohl Fahrstrom
  anlag und jedes Telegramm stimmte.

  Dieser Besitz gehört der Zentrale und übersteht Neustarts der App. Der
  Server kann ihn nach einem Neustart nicht kennen und auch nicht erfragen —
  es gibt kein Telegramm dafür. Die App kann deshalb nur erklären, was los
  sein könnte, wenn eine Lok nicht reagiert.

- **Kurzschluss erkennt man am Zeitverhalten.** Bei einer Überlast schaltet
  die Zentrale selbsttätig ab und meldet das als ganz normales
  `07 00 80 87` — es gibt kein eigenes Störungstelegramm. Gemessen wurde:
  `07 00 81 86` um 19:45:32.872, `07 00 80 87` um 19:45:33.271, also 399 ms
  später. Ein Stop, der einem Go so dicht folgt, ist keine Bedienhandlung;
  die App markiert ihn deshalb als vermutliche Überlast
  (`state.PowerTripWindow`, 1,5 s).

- **Nach einer Freigabe gilt sofort die Reglerstellung des Handys.** 504 ms
  nach `06 05 01 02` schickte das Handy `01 05 03 07`, also Fahrstufe 2
  rückwärts, während die Lok zuvor vorwärts gefahren war: Der Regler am Handy
  stand noch auf der Stellung der blockierten Übernahmeversuche.

  Die App hält eine Lok beim Abwählen trotzdem **nicht** an — das Abwählen
  im Lauf ist die Art, einen fahrenden Zug an ein Handy zu übergeben. Der
  Effekt gehört zum System und lässt sich nicht abstellen; das Fahrpult
  weist darauf hin.

- **`0x15` ist das ID-Register des Interfaces.** *(Am 14. Dezember 2026
  widerlegt, was die Sperre angeht; der Speicher selbst verhält sich wie hier
  beschrieben.)* Nach jedem Verbindungsaufbau
  meldet das Interface unaufgefordert ein Telegramm `15 <a> <d> <xor>`. Im
  Auslieferungs- bzw. Ausgangszustand stand dort `15 FF FF 15`, also „nicht
  gesetzt".

  Gefunden durch Probieren am 2026-11-03, jeweils mit anschließendem
  Neuverbinden, um die Meldung erneut abzurufen:

  | gesendet | Antwort | Meldung nach dem nächsten Verbinden |
  |---|---|---|
  | `16 00 03 15` | keine | unverändert `15 FF FF 15` |
  | `16 03 00 15` | keine | unverändert `15 FF FF 15` |
  | `15 00 03 16` | keine | **`15 00 03 16`** |
  | `15 03 03 15` | keine | **`15 03 03 15`** |

  Das Interface **übernimmt also den Inhalt eines gesendeten `0x15` und gibt
  ihn danach bei jeder Initialisierung zurück.** Quittiert wird nichts. Das
  in der Dokumentation als „Interface-Konfiguration / ID-Zuweisung" geführte
  `16 00 00 16` bewirkt dagegen nichts Sichtbares.

  **Mit `15 03 03 15` greift die Sperre.** Die App liest die Meldung aus,
  zeigt sie auf der Einrichtungsseite an und kann die ID dort setzen; von
  selbst schreibt sie nie hinein.

  **Die ID übersteht einen Stromausfall.** Am 4. November 2026 war das
  Interface kurz stromlos; beim Wiederanlauf um 22:11:01 meldete es
  unaufgefordert wieder `15 03 03 15`. Der Wert liegt also dauerhaft im
  Gerät und muss nicht bei jedem Start neu gesetzt werden.

  Offen bleibt: Welches der beiden Bytes die eigentliche Geräte-ID trägt,
  ist nicht auseinanderdividiert — derzeit steht in beiden eine 3.
- **`00 00 00 00`** direkt nach dem Öffnen des Ports, vermutlich ein Artefakt
  des Leitungsaufbaus (die Prüfsumme stimmt zufällig).

**Wichtig:** Solange die Zentrale auf STOP steht, gehen alle Telegramme
fehlerfrei raus, ohne dass sich auf der Anlage etwas rührt. Bleibt eine
Reaktion aus, lohnt der erste Blick auf den STOP-Taster.

### Die drei Stops vom 3. November, auseinandersortiert

Alle drei sahen auf dem Bus identisch aus (`07 00 80 87`), hatten aber
verschiedene Ursachen — ein Grund mehr, das Zeitverhalten mitzuschreiben.

| Zeit | Vorgeschichte | Deutung |
|---|---|---|
| 19:45:17 | 10 s in die Fahrt hinein, unaufgefordert | Kurzschluss auf der Anlage |
| 19:45:33 | 399 ms nach einem Go | derselbe Kurzschluss, Zentrale fiel beim Einschalten sofort wieder ab |
| 19:47:28 | 351 ms nachdem das Handy die freigegebene Lok rückwärts befahl | Überlast durch den Richtungswechsel — von Hand gestoppt wurde nicht |

Der dritte Fall wurde am selben Abend zweimal gegengeprüft:

1. Dieselbe Abfolge noch einmal, aber mit acht Sekunden bis zum sicheren
   Stillstand und einem Handy-Regler auf Null: Das Handy übernahm mit
   `01 05 00 04`, die Zentrale blieb oben.
2. Der Richtungswechsel gezielt nachgestellt — Lok 5 acht Sekunden auf
   Fahrstufe 4 vorwärts, dann per Rohtelegramm `01 05 05 01` direkt auf
   Fahrstufe 4 rückwärts, ohne Halt dazwischen: **Die Zentrale blieb oben.**

Damit ist die naheliegende Erklärung widerlegt. Ein Richtungswechsel unter
Last allein wirft die Zentrale nicht ab. Warum sie es um 19:47:28 tat, ist
weiter offen; am wahrscheinlichsten ist ein Kurzschluss an einer bestimmten
Stelle des Gleises, den die Lok zufällig in diesem Moment erreichte.

Die App führt einen Richtungswechsel trotzdem über einen Halt. Das ist eine
Entscheidung fürs Vorbild — der Regler am Universalhandy muss ebenfalls durch
die Null — und keine Notwendigkeit der Hardware. Sie lässt sich gefahrlos
wieder entfernen.

### Freigabe-Regeln, am Bus bestätigt (2026-11-03)

Diese Tabelle misst die Freigabe **durch die App**, nicht durch ein Handy.
Die Zahlen sind deshalb andere als die 5,03 s weiter oben, wo es um die
automatische Freigabe eines Universalhandys ging.

| Regel | Messung |
|---|---|
| Stehende Lok geht von selbst zurück | App gibt 5,16 s nach ihrem Halt-Telegramm frei (eingestellt sind 5 s) |
| Abwählen im Lauf gibt sofort frei | `06 05 01 02` ohne vorangehenden Halt |
| Fahrende Lok bleibt bei ihrer Steuerung | kein Verfall, solange eine Fahrstufe > 0 anliegt |

Die beiden Fristen stehen in `state.Layout`: `ControllerIdleRelease` mit
5 s für die eigenen Fahrpulte, `HandheldIdleRelease` mit 8 s als
Rückfallebene für ein Handy, das seine Freigabe nicht angesagt hat.

Die erste dieser Freigaben wurde 371 ms später mit demselben Telegramm
beantwortet, die beiden folgenden nicht. Ob die Zentrale eine Freigabe
quittiert, die tatsächlich etwas ändert — analog zu `0x07` —, ist damit
**nicht** belegt; ein einzelner Datenpunkt reicht dafür nicht.

## Messung am echten System, 2026-12-13: Echtheitsprüfung

Geprüft wurde die Vermutung, dass das zweite Byte von `0x10` eine
Herausforderung `C` ist und das Interface mit `((C + 1) XOR 0xB2) − 0x56`
antwortet. Über die Rohtelegramm-Eingabe der Bus-Debug-Seite (23:31 bis
23:33 Uhr) acht Herausforderungen gesendet:

| gesendet | erwartet | empfangen |
|---|---|---|
| `10 CB 00 DB` | `11 00 28 39` | `11 00 28 39` |
| `10 01 00 11` | `11 00 5A 4B` | `11 00 5A 4B` |
| `10 2A 00 3A` | `11 00 43 52` | `11 00 43 52` |
| `10 7F 00 6F` | `11 00 DC CD` | `11 00 DC CD` |
| `10 80 00 90` | `11 00 DD CC` | `11 00 DD CC` |
| `10 FE 00 EE` | `11 00 F7 E6` | `11 00 F7 E6` |
| `10 00 00 10` | `11 00 5D 4C` | `11 00 5D 4C` |
| `10 FF 00 EF` | `11 00 5C 4D` | `11 00 5C 4D` |

Alle acht stimmen, die Antwort kam jeweils nach 10 bis 25 ms. `0x11` ist
damit eine Echtheitsprüfung und keine Firmware-Version; die Bus-Debug-Seite
zeigte dazu Werte von „v4.0“ bis „v24.7“.

Danach mit der App, die beim Verbinden selbst eine zufällige
Herausforderung sendet und die Antwort prüft (23:45 Uhr), dreimal
verbunden: `10 9E 00` → `11 00 D7`, `10 F0 00` → `11 00 ED`,
`10 7D 00` → `11 00 76`. Alle drei bestanden, die Antwort kam nach rund
50 ms, die Einrichtungsseite zeigte jeweils „Echtes LGB 55060“.

## Messung am echten System, 2026-12-13: Weichen vom Handy

Rohaufzeichnung des seriellen Ports (23:50 bis 23:52 Uhr), dazu
Mitschnitte der App, während an beiden Universalhandys die Weichen 1 und 2
hin und her geschaltet wurden:

- Jeder Tastendruck erscheint als genau ein Telegramm `03 ADR DATA XOR`,
  ohne Zusatzbytes. Die Annahme „was ein Handy stellt, bleibt unsichtbar“
  ist damit widerlegt.
- Die **rechte** Taste sendet `DATA = 0x00`, die **linke** `0x01`. Die
  Grafik des Handys zeigt rechts den Abzweig, links gerade. Die App hatte
  `0x00` bisher als „gerade“ gelesen und folgt seitdem dem Handy. Damit
  sich an den echten Weichen nichts ändert, wurde im Gleisplan „Lage
  umgedreht“ für die Weichen 1 bis 4 umgekehrt (vorher nur bei Weiche 2
  gesetzt).
- Der USB-Adapter liefert ein Telegramm manchmal in zwei Stücken, 53 und
  56 ms auseinander.
- Beim ersten Versuch (23:49 Uhr) las die App die beiden Telegramme eines
  Handys als „Weiche 3“, „Lok 1“ und „Lok 0“: Drei Bytes eines
  abgebrochenen Telegramms lagen noch im Puffer und verschoben alles
  Folgende. Weil zwei Telegramme mit gleichem Befehl auch um ein Byte
  versetzt die Prüfsumme bestehen, fiel das nicht auf. Seitdem verwirft
  der Parser Reste nach 200 ms Stille; danach kamen alle Telegramme sauber
  an, ohne ein verworfenes Byte.

## Messung am echten System, 2026-12-14: Geräte-ID, `0x14` und `0x16`

Geprüft wurde, ob die Sperre am `0x15`-Speicher hängt und ob `0x14` oder
`0x16` etwas bewirken. Geprüft mit Lok 5 und Handy 1. Die
Fahrbefehle gingen als Rohtelegramme hinaus, die Sperrprobe war jedes Mal
gleich: Lok 5 exklusiv mit `01 05 24 20` auf Fahrstufe 3, dann am Handy
Lok 5 anwählen und den Regler deutlich bewegen.

| Zustand | `0x15`-Meldung | LED am Handy | Lok folgt dem Handy |
|---|---|---|---|
| Ausgangszustand | `15 03 03 15` | aus | nein |
| `15 FF FF` gesendet, neu verbunden | `15 FF FF 15` | aus | nein |
| danach Interface stromlos (Buskabel 5 s gezogen) | `15 FF FF 15` | aus | nein |
| `15 03 03` gesendet, neu verbunden | `15 03 03 15` | – | – |

- **Die Sperre hängt nicht am `0x15`-Speicher.** Sie griff mit `FF FF`
  genauso wie mit `03 03`. Der Speicher übersteht den Stromausfall und
  meldet zurück, was man hineinschreibt; nach dem Test steht er wieder auf
  `03 03`.
- **Ein gesperrtes Handy schweigt.** In allen drei Proben kam bei bewegtem
  Regler kein einziges Telegramm des Handys für Lok 5. Ohne Sperre sendet
  es etwa alle 400 ms. Das ist ein besserer Nachweis der Sperre als die LED
  allein.
- Nach dem Stromlos-Machen meldete sich das Interface diesmal **nicht** von
  sich aus, erst beim Neuverbinden der App. Ob es wirklich stromlos war,
  zeigt der Bus nicht.
- **`14 00 03 17`**: keine Antwort, die `0x15`-Meldung danach unverändert.
- **`16 00 00 16`**: keine Antwort. Danach kamen die Telegramme einer
  Handyfahrt mit Lok 21 vollständig an, `01 85 24` (transparent) ließ Lok 5
  anfahren, und die Sperrprobe mit `01 05 24` griff. Keine erkennbare
  Wirkung.

Warum die Sperre am 3. November erst nicht griff, bleibt offen; siehe die
Protokolldoku.

## Offene Fragen, die nur die Hardware beantwortet

1. **Refresh fahrender Loks.** Die App frischt Fahrstufen nicht auf. Ein
   starker Hinweis, dass das nicht nötig ist: Im Mitschnitt vom 12. Dezember
   2026 lief Lok 21 ab 17:55 mit Stufe 5 72 Minuten lang ohne einen
   einzigen Fahrbefehl, ohne Stop und ohne Freigabe. Ob sie dabei wirklich
   durchgefahren ist, zeigt der Mitschnitt nicht. Bleibt eine Lok nach
   langer Fahrt ohne neuen Befehl stehen, braucht der Scheduler einen
   Refresh-Job. Ein eigener Dauerlauf dazu wird nach Entscheidung vom
   14. Dezember 2026 nicht gemacht.
2. **Sperre am 3. November.** Warum sie mit `15 FF FF 15` zunächst nicht
   griff, ist nach der Messung vom 14. Dezember offen.
3. **Interface-Varianten.** Geprüft ist nur ein 55060, das auf `0x12` mit
   `13 00 20 33` antwortet. Relevant wird das erst mit einem anderen
   Interface; dann die Antwort bitte notieren.

## Erledigte Fragen

- **Mindestabstand zwischen Telegrammen?** 30 ms reichen, die Zentrale
  verschluckt nichts. Bestätigt am 9. Dezember 2026 mit einer
  Doppeltraktion: 30 und 300 ms verhielten sich gleich, die zweite Lok
  stand wegen der Sperre, nicht wegen des Takts.
- **Echo eigener Telegramme?** Nein. Gemessen am 3. November 2026: Das
  Interface spiegelt nichts zurück, alles Empfangene ist fremd. Darauf
  baut die Zustandslogik. Ein Go oder Stop der App beantwortet die
  Zentrale mit demselben Telegramm; das ist ihre Quittung eines
  Zustandswechsels, kein Echo.
- **Freigabe-Timing der Handys?** Ein Handy gibt eine stehende Lok nach
  5,03 s frei und sagt das mit `06 <adresse> 01` an. Die App reagiert auf
  dieses Telegramm; `state.Layout.HandheldIdleRelease` mit 8 s ist nur die
  Rückfallebene, falls es verlorengeht.
- **Adressmodus der Funktionsbefehle?** Funktionen gehen transparent
  hinaus (`02 85 …`), wie in der Vorarbeit. Seit Co-Pilot die Vorgabe ist
  (9. Dezember 2026), fährt die App ohnehin alles transparent. Die
  Einstellung auf der Einrichtungsseite bleibt, ist aber keine offene
  Frage mehr.
- **Exklusiv und transparent nebeneinander?** Nicht mehr relevant. Getestet
  sind am 9. Dezember 2026 nur „alles exklusiv" und „alles transparent";
  den gemischten Fall kann die App gar nicht erzeugen, und seit Co-Pilot
  die Vorgabe ist, wird er nicht gebraucht.
- **`0x14` und `0x16`?** Ohne erkennbare Wirkung, gemessen am
  14. Dezember 2026. Die App sendet keins von beiden.
- **Übersteht der `0x15`-Speicher einen Stromausfall?** Ja. Geprüft am
  4. November und am 14. Dezember 2026.
- **Braucht die Sperre einen Wert in `0x15`?** Nein, gemessen am
  14. Dezember 2026.
- **Hält die Pause zwischen den Stellbefehlen einer Fahrstraße?** Ja. Eine
  vierteilige Fahrstraße ging (damals noch mit `0x01` = Abzweig benannt)
  als `03 01 01 03`, `03 04 01 06`,
  `03 03 01 01`, `03 02 00 01` raus, mit jeweils 401 ms Abstand bei
  eingestellten 400 ms.
