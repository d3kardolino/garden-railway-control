# deploy

Hier liegt nur noch, was für den Betrieb **im Container** nötig ist.

Die Dienstdateien für Autostart — LaunchAgent für macOS, systemd-Unit für
Linux — standen bis November 2026 ebenfalls hier. Sie sind entfernt, weil
sie eine zweite Fassung neben den Anleitungen waren und damit
auseinanderliefen: Die Anleitung nannte einen anderen Pfad als die
Vorlage, und auf einem Zielgerät, auf das nur die Programmdatei kopiert
wurde, gab es diesen Ordner ohnehin nicht.

Die Anleitungen erzeugen die Dateien jetzt selbst und sind damit in sich
geschlossen:

- [../docs/installation-macos.md](../docs/installation-macos.md)
- [../docs/installation-linux.md](../docs/installation-linux.md)
- [../docs/installation-windows.md](../docs/installation-windows.md)
