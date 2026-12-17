// Command licenses collects the license texts of everything that ends up in
// the finished program and writes them to web/public/licenses.txt. From there
// the file is built into the binary, so every copy of the program carries the
// notices its libraries ask for. Run it with "make licenses" after changing a
// dependency.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const output = "web/public/licenses.txt"

// targets are the platforms "make dist" builds for; some modules are linked
// on only one of them.
var targets = []string{"darwin/arm64", "linux/amd64", "linux/arm64", "linux/arm", "windows/amd64"}

// library is one third-party component and the directory its files lie in.
type library struct{ name, version, dir string }

func (l library) String() string { return strings.TrimSpace(l.name + " " + l.version) }

// withoutFile holds the notice of packages that ship none as a file. The one
// of qrcode-generator stands in the header of its dist/qrcode.js.
var withoutFile = map[string]string{
	"qrcode-generator": "The MIT License (MIT)\n\nCopyright (c) 2009 Kazuhiko Arase\n\n" + mitText,
}

const mitText = `Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.`

const header = `Garden Railway Control
Copyright (C) 2026 d3kardolino
GNU General Public License 3 (GPL-3.0-only)

Quelltext / source code:
https://github.com/d3kardolino/garden-railway-control

Eingebaute Bibliotheken / bundled libraries:

`

func main() {
	text, err := collect(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(output, []byte(text), 0o644); err != nil {
		log.Fatal(err)
	}
}

// collect builds the whole file: an overview, then the app's own license,
// then one section per library.
func collect(root string) (string, error) {
	libs, err := libraries(root)
	if err != nil {
		return "", err
	}
	goDir, err := goLicenseDir()
	if err != nil {
		return "", err
	}
	libs = append(libs, library{name: "Go (Standardbibliothek / standard library)", dir: goDir})

	own, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return "", err
	}

	var overview, body strings.Builder
	section(&body, "Garden Railway Control", string(own))
	for _, l := range libs {
		text, err := l.license()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&overview, "  - %s\n", l)
		section(&body, l.String(), text)
	}
	return header + overview.String() + body.String(), nil
}

func section(b *strings.Builder, title, text string) {
	line := strings.Repeat("=", 78)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	fmt.Fprintf(b, "\n%s\n%s\n%s\n\n%s\n", line, title, line, strings.Trim(text, "\n"))
}

// libraries lists what is linked into the program and bundled into the pages
// it serves, sorted by name within each group.
func libraries(root string) ([]library, error) {
	npm, err := npmPackages(root)
	if err != nil {
		return nil, err
	}
	modules, err := goModules(root)
	if err != nil {
		return nil, err
	}
	return append(npm, modules...), nil
}

func npmPackages(root string) ([]library, error) {
	raw, err := os.ReadFile(filepath.Join(root, "web", "package-lock.json"))
	if err != nil {
		return nil, err
	}
	var lock struct {
		Packages map[string]struct {
			Version string
			Dev     bool
		}
	}
	if err := json.Unmarshal(raw, &lock); err != nil {
		return nil, err
	}
	var libs []library
	for path, p := range lock.Packages {
		const dir = "node_modules/"
		at := strings.LastIndex(path, dir)
		if at < 0 {
			continue // the project itself
		}
		name := path[at+len(dir):]
		// Build tools stay behind, except for the base styles that Tailwind
		// writes into the finished CSS.
		if p.Dev && name != "tailwindcss" {
			continue
		}
		libs = append(libs, library{name, p.Version, filepath.Join(root, "web", path)})
	}
	return sorted(libs), nil
}

func goModules(root string) ([]library, error) {
	const format = `{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}`
	seen := map[string]bool{}
	var libs []library
	for _, target := range targets {
		goos, goarch, _ := strings.Cut(target, "/")
		cmd := exec.Command("go", "list", "-deps", "-f", format, "./cmd/garden-railway-control")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go list für %s: %w", target, err)
		}
		for line := range strings.Lines(string(out)) {
			f := strings.SplitN(strings.TrimSpace(line), " ", 3)
			if len(f) == 3 && !seen[f[0]] {
				seen[f[0]] = true
				libs = append(libs, library{f[0], f[1], f[2]})
			}
		}
	}
	return sorted(libs), nil
}

// goLicenseDir finds the license of Go itself. Homebrew keeps it one level
// above GOROOT.
func goLicenseDir() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(out))
	for _, dir := range []string{root, filepath.Dir(root)} {
		if _, err := os.Stat(filepath.Join(dir, "LICENSE")); err == nil {
			return dir, nil
		}
	}
	return "", fmt.Errorf("keine Lizenz von Go unter %s gefunden", root)
}

var licenseFile = regexp.MustCompile(`(?i)^(licen[sc]e|copying|notice)`)

// license returns the texts a library ships, one after the other. Finding
// none is an error: a library must not slip in without its notice.
func (l library) license() (string, error) {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return "", fmt.Errorf("%s: %w (npm install schon gelaufen?)", l, err)
	}
	var parts []string
	for _, e := range entries {
		if e.IsDir() || !licenseFile.MatchString(e.Name()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(l.dir, e.Name()))
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("[%s]\n\n%s", e.Name(), strings.TrimSpace(string(raw))))
	}
	if len(parts) == 0 {
		if text, ok := withoutFile[l.name]; ok {
			return text, nil
		}
		return "", fmt.Errorf("%s: keine Lizenzdatei in %s", l, l.dir)
	}
	return strings.Join(parts, "\n\n"), nil
}

func sorted(libs []library) []library {
	slices.SortFunc(libs, func(a, b library) int { return strings.Compare(a.name, b.name) })
	return libs
}
