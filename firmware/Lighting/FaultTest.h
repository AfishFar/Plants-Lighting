#pragma once

// Explicit test build only. USB faults must never coexist with GPIO outputs.
#if defined(LIGHTING_FAULT_TEST) && LIGHTING_FAULT_TEST
#if defined(LIGHTING_BENCH_GPIO) && LIGHTING_BENCH_GPIO
#error Fault testing requires relay outputs disabled
#endif
#include <atomic>
#include <Arduino.h>
namespace lighting {
inline std::atomic<bool> testStall{false};
inline std::atomic<int> testSavePoint{0};
inline std::atomic<int> testDelayMs{0};
inline void saveTestPoint(int stage) {
    if (testSavePoint.load() == stage) {
        Serial.printf("TEST SAVE POINT %d\n", stage);
        vTaskDelay(pdMS_TO_TICKS(3000));
    }
}
}
#else
namespace lighting { inline void saveTestPoint(int) {} }
#endif
