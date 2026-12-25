#pragma once

#include "Controller.h"

namespace lighting {

// D-065..067. HIGH releases each relay under the active-LOW assumption.
// External hardware must also hold both inputs OFF before firmware runs.
template<class Pins>
class RelayOutputs final : public Outputs {
public:
    explicit RelayOutputs(Pins &pins) : pins_(pins) {}

    void begin() {
        // Preload both latches before enabling either output driver.
        pins_.level(plantPin, true);
        pins_.level(roomPin, true);
        pins_.enable(plantPin);
        pins_.enable(roomPin);
    }

    void write(Channel channel, bool on) override {
        pins_.level(channel == Channel::Plant ? plantPin : roomPin, !on);
    }

private:
    static constexpr int plantPin = 25;  // IN1
    static constexpr int roomPin = 26;   // IN2
    Pins &pins_;
};
}  // namespace lighting
