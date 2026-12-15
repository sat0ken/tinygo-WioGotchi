# WioGotchi for TinyGo.
#
#   make firmware   build build/wiogotchi.uf2 for the Wio Terminal
#   make flash      build and copy it to a Wio Terminal on USB
#   make review     the one-minute-lifecycle review build (QuickLifecycle)
#   make test       go vet + unit tests
#   make wasm       build the browser preview into web/
#   make serve      serve web/ on http://localhost:8080
#   make capture    run the preview headless and write PNGs to preview-out/
#   make compare    compare against the original firmware (see harness/README.md)
#   make data       regenerate the sprite/font tables from the original repository

ORIGINAL ?= ../WioGotchi
TAGS     ?=
NOW      := $(shell date +%s)
LDFLAGS  := -X wiogotchi/internal/wio.CompiledAt=$(NOW)
# The game loop needs about 6 KB of stack; the default for the main goroutine
# on Cortex-M is 2 KB, and an overflow freezes the board on its first loop.
STACK    := -stack-size=16KB

firmware:
	mkdir -p build
	tinygo build -target=wioterminal $(STACK) -tags "$(TAGS)" -ldflags "$(LDFLAGS)" -size short -o build/wiogotchi.uf2 ./cmd/wiogotchi

flash:
	tinygo flash -target=wioterminal $(STACK) -tags "$(TAGS)" -ldflags "$(LDFLAGS)" ./cmd/wiogotchi

review:
	$(MAKE) firmware TAGS="review $(TAGS)"

test:
	go vet ./...
	go test ./...

wasm:
	tinygo build -o web/main.wasm -target=wasm -tags "$(TAGS)" -no-debug ./cmd/wasm
	cp "$$(tinygo env TINYGOROOT)/targets/wasm_exec.js" web/

serve: wasm
	python3 -m http.server 8080 --directory web

capture: wasm
	node tools/capture.cjs web/main.wasm --duration 6000 --at 500,2500,5500 \
		--keys "800:x:80,1300:x:80,1800:x:80,2300:ArrowUp:80,2800:ArrowLeft:80,3300:x:80,3800:x:80,4300:x:80,4800:x:80"

compare:
	harness/run-all.sh $(ORIGINAL)/Gopher

data:
	go run ./tools/gendata -src $(ORIGINAL)/Gopher

.PHONY: firmware flash review test wasm serve capture compare data
