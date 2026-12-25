#include <HomeSpan.h>
#include "Device.h"

void setup() {
    lighting::startDevice();
}

void loop() {
    lighting::serviceInterfaces();
}
