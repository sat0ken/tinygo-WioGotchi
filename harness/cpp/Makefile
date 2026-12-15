# Host build of the original firmware for frame-by-frame comparison.
# ORIGINAL points at a WioGotchi checkout's Gopher/ directory.
ORIGINAL ?= ../../../WioGotchi/Gopher
BUILD ?= ../../build/harness
$(BUILD)/original: main.cpp $(wildcard fake/*.h) $(ORIGINAL)/Gopher.ino
	mkdir -p $(BUILD)/src
	cp fake/*.h $(BUILD)/src/
	cp $(ORIGINAL)/Gopher.ino $(BUILD)/src/Gopher.ino
	test -f $(ORIGINAL)/DotIcons.generated.h || python3 stub_icons.py $(ORIGINAL)/../tools/icons.json $(BUILD)/src/DotIcons.generated.h
	$(CXX) -std=c++17 -O2 -ffp-contract=off -w -I$(BUILD)/src -I$(ORIGINAL) -o $@ main.cpp

$(BUILD)/makesave: makesave.cpp
	$(CXX) -std=c++17 -O2 -w -I$(ORIGINAL) -o $@ makesave.cpp
