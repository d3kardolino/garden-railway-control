# Darstellung des Stellwerks

Vorbild ist der Stelltisch eines Spurplanstellwerks der Bauform SpDrS60,
nach einer Abbildung aus eigenen Unterlagen und einer Recherche zu den
Farbregeln der Bauform (3. November 2026).

## Was übernommen ist

- **Graues Tischfeld** mit feinem Raster aus quadratischen Kacheln. Grau ist
  die Standardfarbe dieser Bauform.
- **Gleise als dünne schwarze Linien** mit hellem Kern, nicht als breite
  Bänder. Der erste Entwurf hatte ein dreimal so dickes Band auf dunklem
  Grund — das sah nach Spielzeug aus, nicht nach Stelltisch.
- **Gelb bzw. Cremeweiß** für den eingestellten Fahrweg.
- **Rot bleibt frei.** Am Vorbild bedeutet Rot „Gleis besetzt". Eine
  Gleisfreimeldung hat die MZS nicht, also wird Rot hier für nichts anderes
  verwendet, damit es später zur Verfügung steht.

## Wo bewusst abgewichen wird

Am Vorbild wird die **Weichenlage im Normalfall nicht dauerhaft angezeigt** —
darauf wurde verzichtet, damit das Gleisbild ruhiger bleibt; Gelb meldet
dort den Verschluss einer Weiche im Fahrweg, nicht ihre Lage.

Hier ist genau das Gegenteil gefordert: Die Anlage hat keine Fahrstraßen und
keine Rückmeldung, und der Bediener soll auf einen Blick sehen, wie eine
Weiche liegt. Deshalb trägt immer der eingestellte Strang den hellen Kern.

Eine Weiche, deren Lage niemand kennt — weil sie seit dem Start der App
nicht geschaltet wurde —, zeigt **beide Stränge dunkel**. Das Gleis bleibt
durchgezeichnet, es entsteht also keine Lücke, aber die App behauptet auch
nichts, was sie nicht weiß. Am Bus gibt es dafür keine Abfrage. Schaltet
ein Universalhandy eine Weiche, kommt das Telegramm aber beim Interface an,
und das Gleisbild zeigt die neue Lage (gemessen am 13. Dezember 2026).

## Geometrie des Rasters

Das SignalWiki beschreibt Bedienfelder, keinen Zeichensatz — Kachelmaße,
Diagonalen und Endpunkte stehen dort nicht. Die Geometrie ist deshalb aus
der Abbildung eines echten Stelltischs hergeleitet:

- Ein Gleis läuft auf der **Mittellinie** seiner Kachel.
- Der abzweigende Strang einer Weiche verlässt sie unter **45 Grad** und
  endet in einer **Ecke** — dort, wo vier Kacheln zusammenstoßen.
- Fortgesetzt wird er in der **diagonal benachbarten** Kachel: mit einer
  *Rampe* von der Ecke auf die Mittellinie der Nachbarzeile, oder mit einer
  *Schräge* von Ecke zu Ecke, wenn es eine Zeile weiter gehen soll.
- Eine Verbindung zwischen zwei benachbarten Gleisen braucht damit genau
  **zwei Kacheln**: Weiche, dann Rampe.

Der erste Entwurf kannte nur einen Viertelkreis als „Bogen". Damit endete
jeder Weichenabzweig im Nichts, und ein Bahnhof ließ sich nicht zeichnen.

## Drehung in 45-Grad-Schritten

Die Kachel um 45 Grad zu **drehen** funktioniert nicht: Die Ecken wandern
dabei aus dem Quadrat heraus, und aus einer Diagonale von Ecke zu Ecke
würde eine Linie, die über den Rand hinausragt.

Statt dessen hat jede Kachel **acht Anschlusspunkte** auf ihrem Rand — im
Uhrzeigersinn ab Osten die vier Kantenmitten und die vier Ecken. Eine
Drehung um 45 Grad heißt dann einfach, jeden Punkt um eins weiterzuzählen,
und bleibt dadurch im Quadrat. Die Geraden und Kreuzungen decken damit
nebenbei auch die Schrägen ab: Eine Gerade eine Stufe weitergedreht *ist*
die Diagonale.

Bahnsteig und Beschriftung sind Flächen, keine Gleise; sie rasten auf
Vierteldrehungen ein.

## Weichen mit zwei Antrieben

Dreiwegweichen und Kreuzungsweichen haben **zwei Antriebe und damit zwei
Adressen** auf einer Kachel. Beide lassen sich einzeln zuordnen und im
Stellwerk einzeln schalten; ein Tipp auf eine solche Weiche fragt erst,
welcher Antrieb gemeint ist.

## Farben der Gleise

Nach dem SignalWiki, Abschnitt Gleisabschnitte:

| Zustand | Stelltisch | Hier |
|---|---|---|
| Gleis ohne Gleisfreimeldung | unterbrochene Linie | **grau gestrichelt** — unser Normalfall |
| Fahrstraße eingestellt | gelb | **gelb gestrichelt** |
| Gleis besetzt | rot | nicht verwendet, es fehlt die Rückmeldung |

Die Anlage hat keine Gleisfreimeldung, also ist die unterbrochene Linie
hier nicht der Sonderfall, sondern der Normalzustand. Der Strich bleibt
gestrichelt und wechselt nur die Farbe, wenn eine Fahrstraße darüberliegt.

Gezeichnet wird der ganze Plan **in Lagen**, nicht Kachel für Kachel:
erst alle Hintergründe, dann alle Bänder, dann alle Innenlinien, zuletzt
Signale, Prellböcke und Beschriftungen.

Beides hat einen Grund. Male man Band und Linie je Kachel nacheinander,
frisst sich das Band eines abzweigenden Strangs in die Linie des geraden.
Und male man Kachel für Kachel vollständig, übermalt der Hintergrund der
nächsten Kachel das Band der vorigen dort, wo es an einer Ecke übersteht —
an den 45-Grad-Übergängen riss das Schwarz dadurch auf.

Der abzweigende Strang einer Weiche ist ein **durchgehender Bogen** von der
Einfahrt durch die Kachelmitte zur Ecke, kein Stummel ab der Mitte. Als
Stummel entstand dort eine Ecke im Schwarz, und die Strichelung brach an
der Nahtstelle ab. Nebenbei stimmt die Zeichnung damit genau mit dem
überein, was die Wegsuche über dieselbe Kachel annimmt.

Jede Straße wird über `pathLength` auf dieselbe Länge normiert. Ohne das
ist eine Schräge das 1,4-fache einer Geraden lang, und die Striche geraten
gegeneinander aus dem Takt.

Das Muster muss außerdem auf **beiden Seiten bündig mit einem Strich**
abschließen. Sonst endet jede Straße mit einer Lücke und die nächste
beginnt mit einer — an jeder Kachelgrenze stoßen zwei Lücken aufeinander,
und die Linie wirkt zerhackt. `10 an, 5 aus` geht genau auf: sechs volle
Perioden zu 15 sind 90, der siebte Strich zu 10 füllt auf 100. An der Naht
trifft damit Strich auf Strich. Dass die beiden dort zu einem doppelt
langen verschmelzen, ist der Preis; eine über den ganzen Plan
durchlaufende Strichfolge gäbe es nur ohne Schrägen, weil deren Länge
nicht ins Raster passt.

## Kreuzungsweichen

Eine Kreuzungsweiche kreuzt **flach unter 45 Grad**, nicht rechtwinklig.
Die beiden durchgehenden Stränge sind deshalb die Waagerechte und die
Schräge; die Verbindungen dazwischen knicken in der Kachelmitte. Die
rechtwinklige Kreuzung gibt es weiterhin als eigene Kachel, aber sie ist
eine Kreuzung ohne Weiche.

## Entkuppler

Ein LGB-Elektroentkuppler hat einen Magnetantrieb wie eine Weiche. Er hängt
an einem Weichen- oder Magnetartikeldecoder, wird mit demselben Telegramm
gestellt (`03 <adresse> 00/01`) und bleibt in seiner Stellung stehen, bis
man ihn zurückstellt.

Im Gleisbild ist er eine Gerade mit Mast und rundem Kopf wie das Signal,
im Kopf ein **E**: gelb heißt entkuppeln, grau Ruhe, dunkel unbekannt.
Antippen schaltet um. Welche Decoderlage „entkuppeln" ist, hängt von der
Verdrahtung ab; zeigt es verkehrt herum, hilft „Lage umgedreht" wie bei
Weiche und Signal.

Eine Fahrstraße führt über einen Entkuppler hinweg wie über eine Gerade,
stellt ihn aber nie.

**Automatisch zurückstellen.** Je Entkuppler lässt sich im Gleisplan
einstellen, dass er nach einigen Sekunden (Vorgabe 30) von selbst in Ruhe
geht, damit keine angehobene Rampe einen durchfahrenden Zug erwischt. Den
Zeitgeber führt der **Server**, nicht der Browser: Er greift auch, wenn
kein Stellwerk offen ist, und auch dann, wenn ein Handy den Entkuppler
gestellt hat, denn dessen Weichentelegramm liest die App mit. Erneutes
Stellen auf Entkuppeln startet die Zeit neu, Zurückstellen von Hand bricht
sie ab.

## Fahrstraßen

Die MZS kennt Fahrstraßen schon: „Fahrstraßen sind eine Reihe von
Magnetartikeln (meistens Weichen), die zusammen geschaltet werden." Sie
liegen aber **im Handy**, nicht in der Zentrale, und werden als einzelne
Stellbefehle nacheinander abgespielt. Ein eigenes Protokoll braucht es
also nicht.

### Wie der Weg gefunden wird

Jede Kachel beschreibt ihre Fahrwege als Paare von Anschlusspunkten —
dieselben acht Punkte, mit denen auch gezeichnet wird. Zwei benachbarte
Kacheln teilen sich einen Punkt genau dann, wenn er in Weltkoordinaten auf
derselben Stelle liegt. Damit ist der Gleisplan ein Graph, und eine
Fahrstraße ist eine Breitensuche darin.

Jeder Fahrweg trägt seine Bedingungen: „Antrieb 1 muss abzweigend liegen".
Die Summe entlang des Weges ergibt die Stellbefehle. Verlangt ein Weg
dieselbe Weiche in beiden Lagen, wird er abgelehnt statt halb gestellt.

### Bedienung

Gleistaster sind eine eigene Kachel und werden in den Plan gesetzt. Im
Stellwerk tippt man zwei davon an — weitere dazwischen lenken den Weg,
wenn es mehrere gibt; sonst gewinnt der kürzeste. Vor dem Stellen zeigt
die App den Weg als Vorschau, denn auf dieser Anlage bewegt ein Fehltipp
echte Weichen.

Gestellt wird **eine Weiche nach der anderen**, mit einer Pause dazwischen
(Vorgabe 400 ms, einstellbar). Alle Antriebe gleichzeitig anzuwerfen zöge
zu viel Strom; das Handy arbeitet eine Fahrstraße aus demselben Grund
einzeln ab.

Signale auf dem Weg gehen mit auf Fahrt und beim Auflösen zurück auf Halt.

### Auflösen

Es gibt keine Gleisfreimeldung, die App erfährt also nie, wann ein Zug
durch ist. Eine Fahrstraße bleibt deshalb stehen, bis jemand sie auflöst
oder eine neue über dieselben Gleise legt. Im zweiten Fall gibt die
abgelöste zuerst ihre Signale zurück, sonst bliebe eines auf Fahrt stehen.

## Quellen

- <https://wiki.railsignalling.org/index.php?title=Der_Stelltisch_des_Sp_Dr_S_60>
- <http://stellwerke.de/formen/seite2_l.html>
