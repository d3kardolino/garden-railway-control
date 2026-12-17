BINARY := garden-railway-control
PKG    := ./cmd/garden-railway-control
DIST   := dist

# Die Version kommt aus dem Git-Tag, etwa v1.0.0; zwischen zwei Tags hängt
# Git den Commit an.
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -ldflags "-X main.version=$(VERSION)"
# "ci" nimmt exakt die Pakete aus package-lock.json (so baut GitHub).
NPM_INSTALL ?= install

# Ab dieser macOS-Version läuft das Programm, egal auf welchem Mac gebaut.
export MACOSX_DEPLOYMENT_TARGET := 13.0

.PHONY: help web build run test fmt licenses dist clean

help:
	@echo "make web       Frontend bauen (nötig vor build)"
	@echo "make build     Server bauen (bettet das Frontend ein)"
	@echo "make run       Server mit Simulator starten"
	@echo "make test      Go-Tests"
	@echo "make licenses  Lizenztexte der Bibliotheken neu einsammeln"
	@echo "make dist      Binaries für macOS, Linux und Windows"

web:
	cd web && npm $(NPM_INSTALL) && npm run build

build: web
	go build $(LDFLAGS) -o $(BINARY) $(PKG)

run:
	go run $(PKG) -addr :8099 -data ./data

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal ./tools

# Nach dem Ändern von Paketen nötig, sonst schlägt "make test" fehl.
licenses:
	cd web && npm $(NPM_INSTALL)
	go run ./tools/licenses

# Nach Linux und Windows laesst sich einfach uebersetzen: Dort kommt die
# serielle Bibliothek ohne cgo aus, der SQLite-Treiber ohnehin.
#
# macOS Intel ist bewusst nicht dabei. Auf Darwin braucht das Auflisten der
# seriellen Ports cgo, und beim Uebersetzen auf eine andere Architektur
# schaltet Go cgo von sich aus ab; das Ziel scheiterte deshalb. Wird es
# wieder gebraucht, geht es mit
#   CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 CC="clang -arch x86_64" go build
dist: web
	@mkdir -p $(DIST)
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-macos-arm64     $(PKG)
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-linux-amd64     $(PKG)
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-linux-arm64     $(PKG)
	GOOS=linux   GOARCH=arm   GOARM=7 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-linux-armv7 $(PKG)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-windows-amd64.exe $(PKG)
	@ls -lh $(DIST)

clean:
	rm -rf $(DIST) $(BINARY) internal/web/dist/assets internal/web/dist/index.html
