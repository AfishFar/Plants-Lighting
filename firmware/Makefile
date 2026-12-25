CXX ?= g++
FQBN := esp32:esp32:esp32:PartitionScheme=huge_app
.PHONY: test build

test: build/controller-tests
	./build/controller-tests

build/controller-tests: Lighting/Controller.cpp tests/controller.cpp Lighting/Controller.h Lighting/SerialInput.h Lighting/RelayOutputs.h Lighting/RemoteControl.h
	mkdir -p build
	$(CXX) -std=c++17 -Wall -Wextra -Wpedantic -Werror $(CXXFLAGS) -ILighting $(filter %.cpp,$^) -o $@

build:
	arduino-cli compile --fqbn $(FQBN) --output-dir build/esp32 Lighting

.PHONY: bench
bench:
	arduino-cli compile --fqbn $(FQBN) --build-path build/bench-cache --build-property compiler.cpp.extra_flags=-DLIGHTING_BENCH_GPIO=1 --output-dir build/bench Lighting

.PHONY: emulator
emulator:
	arduino-cli compile --fqbn $(FQBN),FlashMode=dio --build-path build/dio-cache --output-dir build/dio Lighting
	python3 tests/emulator.py
