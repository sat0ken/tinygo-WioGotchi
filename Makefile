# WioGotchi for TinyGo.
#
#   make firmware   build build/wiogotchi.uf2 for the Wio Terminal
#   make flash      build and copy it to a Wio Terminal on USB
#   make stackcheck check that the main goroutine's stack cannot overflow
#                   (firmware and flash run it first)
#   make m5stack    build build/wiogotchi-m5stack.bin for the M5Stack Basic / Gray
#   make flash-m5stack PORT=/dev/ttyUSB0
#                   build and write it to an M5Stack on USB
#   make stackcheck-m5stack  the stack check for the M5Stack build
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
# Stack of the main goroutine. TinyGo's default on Cortex-M is 2 KB, which
# froze the board on its first loop; `make stackcheck` (run before every
# firmware build) checks that the deepest call path fits.
STACK_SIZE := 16KB
STACK    := -stack-size=$(STACK_SIZE)
TINYGO_FW := tinygo build -target=wioterminal $(STACK) -tags "$(TAGS)" -ldflags "$(LDFLAGS)"

firmware: stackcheck
	$(TINYGO_FW) -size short -o build/wiogotchi.uf2 ./cmd/wiogotchi

# Fails when the main goroutine's stack can overflow, or when the check cannot
# bound it (see tools/stackcheck/indirect.txt).
stackcheck:
	mkdir -p build
	$(TINYGO_FW) -o build/wiogotchi.elf ./cmd/wiogotchi
	$(TINYGO_FW) -o build/wiogotchi.ll ./cmd/wiogotchi
	go run ./tools/stackcheck -elf build/wiogotchi.elf -ll build/wiogotchi.ll -limit $(STACK_SIZE)

flash: stackcheck
	tinygo flash -target=wioterminal $(STACK) -tags "$(TAGS)" -ldflags "$(LDFLAGS)" ./cmd/wiogotchi

# M5Stack Basic / Gray (ESP32). Same game, same save layout; see PORTING.md.
PORT     ?=
TINYGO_M5 := tinygo build -target=m5stack $(STACK) -tags "$(TAGS)" -ldflags "-X wiogotchi/internal/m5stack.CompiledAt=$(NOW)"

m5stack: stackcheck-m5stack
	$(TINYGO_M5) -size short -o build/wiogotchi-m5stack.bin ./cmd/m5stack

stackcheck-m5stack:
	mkdir -p build
	$(TINYGO_M5) -o build/wiogotchi-m5stack.elf ./cmd/m5stack
	$(TINYGO_M5) -o build/wiogotchi-m5stack.ll ./cmd/m5stack
	go run ./tools/stackcheck -elf build/wiogotchi-m5stack.elf -ll build/wiogotchi-m5stack.ll -limit $(STACK_SIZE)

flash-m5stack: stackcheck-m5stack
	tinygo flash -target=m5stack $(STACK) -tags "$(TAGS)" -ldflags "-X wiogotchi/internal/m5stack.CompiledAt=$(NOW)" $(if $(PORT),-port $(PORT)) ./cmd/m5stack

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

.PHONY: firmware flash stackcheck m5stack stackcheck-m5stack flash-m5stack review test wasm serve capture compare data
