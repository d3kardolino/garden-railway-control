# Inbetriebnahme an einer Anlage

Was man prüft, wenn die App zum ersten Mal an einer MZS-Anlage hängt. Am
besten in dieser Reihenfolge, mit offener Bus-Debug-Seite. Die Messungen,
auf denen die Erwartungen beruhen, stehen im
[Messprotokoll](messprotokoll.md).

## Vorbereitung

1. Interface 55060 über den USB-Adapter anschließen, Zentrale einschalten.
2. Unter *Einrichtung · Interface* die Betriebsart **Interface** wählen,
   den Port wählen (macOS `/dev/cu.usbserial-…`, Linux `/dev/ttyUSB0`,
   Windows `COM…`), speichern.
3. Unter *Status* muss „verbunden“ und „Echtes LGB 55060“ stehen.

## Checkliste

| # | Prüfung | Erwartung |
|---|---|---|
| 1 | Verbinden | Echtheitsprüfung bestanden; im Mitschnitt `10 …` → `11 …` und `12 00 00 12` → `13 00 20 33`, kein `07` |
| 2 | Handy bedienen, nichts in der App tun | Telegramme erscheinen als empfangen und sind als „Handy“ markiert |
| 3 | Fahrstufen 1–14 vorwärts | Lok folgt, Telegramme `01 xx 22` … `01 xx 2F` |
| 4 | Fahrstufen rückwärts | Telegramme `01 xx 02` … `01 xx 0F` |
| 5 | Halt | Lok läuft aus, Telegramm dreifach |
| 6 | Nothalt | Lok steht sofort |
| 7 | Licht und F1–F8 | Decoder schaltet; sichtbar ist nur, was die App selbst schaltet |
| 8 | Weichen gerade und Abzweig in der App | Weiche schaltet; steht sie falsch herum, im Gleisplan „Lage umgedreht“ setzen |
| 9 | Weiche am Handy schalten | Telegramm `03 …` kommt an, das Gleisbild zeigt die neue Lage; rechts am Handy = Abzweig |
| 10 | Co-Pilot (Standard): Lok fahren, am Handy eingreifen | rote LED am Handy **an**, Handy übernimmt; Fahrpult meldet die Übernahme und sperrt den Regler |
| 11 | Handy gibt frei (Adresse wechseln) | Meldung verschwindet, Fahrpult fährt mit der Fahrstufe des Handys weiter |
| 12 | Doppeltraktion im Co-Pilot | beide Loks fahren |
| 13 | Zwei Loks mit gleicher Fahrstufe und Richtung, eine davon am Fahrpult; über „+“ die andere hinzufügen | nur sie ist wählbar, alle anderen ausgegraut; sie fährt ohne Halt weiter, danach folgen beide dem Regler |
| 14 | Exklusiv (in der Einrichtung umstellen): eine Lok fahren, am Handy versuchen | rote LED am Handy **aus**, Handy sendet für diese Lok nichts und kann nicht übernehmen |
| 15 | Verworfene Bytes nach 10 Minuten Betrieb | bleibt 0 |

## Wenn nichts passiert

Gehen Telegramme hinaus und nichts rührt sich, steht die Zentrale fast
immer auf **Stop**. Der Zustand steht auf der Startseite unter *Fahrstrom*.
