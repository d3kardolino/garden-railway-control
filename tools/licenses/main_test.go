package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Nach dem Ändern von Paketen muss die Datei neu erzeugt werden, sonst ginge
// ein Programm ohne die Lizenz einer Bibliothek hinaus.
func TestLicenseFileCoversEveryLibrary(t *testing.T) {
	root := filepath.Join("..", "..")
	text, err := os.ReadFile(filepath.Join(root, output))
	if err != nil {
		t.Fatal(err)
	}
	libs, err := libraries(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(libs) == 0 {
		t.Fatal("keine Bibliotheken gefunden")
	}
	for _, l := range libs {
		if !strings.Contains(string(text), "\n"+l.String()+"\n====") {
			t.Errorf("%s fehlt in %s, bitte „make licenses“ ausführen", l, output)
		}
	}
}
