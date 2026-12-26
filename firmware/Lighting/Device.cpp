#include "Device.h"
#include "Link.h"
#include "RelayOutputs.h"
#include <driver/gpio.h>
#include "Controller.h"
#include "SerialInput.h"
#include "FaultTest.h"

#include <Arduino.h>
#include <HomeSpan.h>
#include <SRP.h>
#include <esp_sntp.h>
#include <esp_task_wdt.h>
#include <esp_timer.h>
#include <nvs.h>

namespace lighting {
namespace {

int64_t uptimeMs() { return esp_timer_get_time() / 1000; }

struct Flash : Store {
    nvs_handle_t handle{};

    bool load(Schedule &period, uint8_t &watchdogs) {
        if (nvs_open("lighting", NVS_READWRITE, &handle) != ESP_OK) return false;
        uint64_t value;
        auto err = nvs_get_u64(handle, "period", &value);
        if (err == ESP_OK) period = Schedule::decode(value);
        else if (err != ESP_ERR_NVS_NOT_FOUND) return false;
        err = nvs_get_u8(handle, "watchdogs", &watchdogs);
        return (err == ESP_OK || err == ESP_ERR_NVS_NOT_FOUND)
            && watchdogs <= 3 && period.valid();
    }

    bool saveSchedule(Schedule period) override {
        saveTestPoint(1);
        if (nvs_set_u64(handle, "period", period.encode()) != ESP_OK) return false;
        saveTestPoint(2);
        if (nvs_commit(handle) != ESP_OK) return false;
        saveTestPoint(3);
        return true;
    }

    bool saveWatchdogs(uint8_t count) override {
        return nvs_set_u8(handle, "watchdogs", count) == ESP_OK && nvs_commit(handle) == ESP_OK;
    }
};

#if defined(LIGHTING_BENCH_GPIO) && LIGHTING_BENCH_GPIO
constexpr char mode[] = "GPIO BENCH";
struct BoardPins {
    void level(int pin, bool high) {
        ESP_ERROR_CHECK(gpio_set_level(static_cast<gpio_num_t>(pin), high));
    }
    void enable(int pin) {
        ESP_ERROR_CHECK(gpio_set_direction(static_cast<gpio_num_t>(pin), GPIO_MODE_OUTPUT));
    }
};
BoardPins pins;
RelayOutputs<BoardPins> outputs(pins);
#else
constexpr char mode[] = "DRY RUN";
struct DryRun : Outputs {
    void begin() {}
    void write(Channel, bool) override {}
} outputs;
#endif

enum class Operation { Manual, Edit };
struct Request {
    Operation operation;
    Channel channel;
    bool on;
    Schedule period;
};

QueueHandle_t requests, replies, snapshots, syncTimes;
esp_reset_reason_t resetReason;
bool bridgeRunning = false;

// Only the Arduino loop calls this function (USB and HomeSpan callbacks).
// It waits for the controller, never the other way round.
bool submit(Request request) {
    if (xQueueSend(requests, &request, 0) != pdTRUE) return false;
    bool applied = false;
    return xQueueReceive(replies, &applied, portMAX_DELAY) == pdTRUE && applied;
}

void controlTask(void *) {
    Flash flash;
    Schedule saved;
    uint8_t count = 0;
    const bool watchdog = resetReason == ESP_RST_TASK_WDT || resetReason == ESP_RST_INT_WDT ||
                          resetReason == ESP_RST_WDT;
    if (!flash.load(saved, count) || !recordReset(flash, count, watchdog)) {
        Serial.println("Storage fault. Control disabled.");
        vTaskDelete(nullptr);
        return;
    }
    Controller controller(flash, outputs, saved, count, uptimeMs());
    ESP_ERROR_CHECK(esp_task_wdt_add(nullptr));
    RemoteControl remote(controller);
    State state = controller.state();
    xQueueOverwrite(snapshots, &state);
    while (true) {
#if defined(LIGHTING_FAULT_TEST) && LIGHTING_FAULT_TEST
        if (testStall.load()) {
            Serial.println("TEST CONTROL STALLED");
            while (true) vTaskDelay(pdMS_TO_TICKS(1000));
        }
#endif
        Request request{};
        bool pending = xQueueReceive(requests, &request, pdMS_TO_TICKS(50)) == pdTRUE;
        int64_t sync;
        if (xQueueReceive(syncTimes, &sync, 0) == pdTRUE) controller.synced(sync);
        controller.tick(uptimeMs(), time(nullptr));
        bool applied = false;
        if (pending) {
            applied = request.operation == Operation::Edit
                ? controller.edit(request.period)
                : controller.command(request.channel, request.on);
        }
        serviceLink(remote);
        state = controller.state();
        xQueueOverwrite(snapshots, &state);
        if (pending) xQueueOverwrite(replies, &applied);
        ESP_ERROR_CHECK(esp_task_wdt_reset());
    }
}

template<class ServiceType>
struct HomeLight : ServiceType {
    Channel channel;
    Characteristic::On *power = new Characteristic::On(false);

    explicit HomeLight(Channel which) : channel(which) {}

    boolean update() override {
        return submit({Operation::Manual, channel, power->getNewVal<bool>(), {}});
    }

    void loop() override {
        State state;
        if (xQueuePeek(snapshots, &state, 0) != pdTRUE) return;
        bool on = channel == Channel::Plant ? state.plant.on : state.room.on;
        if (power->getVal<bool>() != on) power->setVal(on);
    }
};

void accessory(const char *name) {
    new SpanAccessory();
    new Service::AccessoryInformation();
    new Characteristic::Identify();
    new Characteristic::Name(name);
}

void startBridge() {
    esp_sntp_set_time_sync_notification_cb([](timeval *) {
        auto at = uptimeMs();
        xQueueOverwrite(syncTimes, &at);
    });
    homeSpan.setConnectionCallback([](int) {
        configTzTime(stockholm, "pool.ntp.org", "time.cloudflare.com");
    });
    homeSpan.begin(Category::Bridges, "Indoor lighting");
    accessory("Indoor lighting");
    accessory("Plants");
    new HomeLight<Service::Switch>(Channel::Plant);
    accessory("Room");
    new HomeLight<Service::LightBulb>(Channel::Room);
    bridgeRunning = true;
}

// HomeSpan 2.1.6 creates a public default code on first poll if no verifier
// exists. Only start with a verifier provisioned here and matching our marker.
bool readBlob(const char *space, const char *key, void *dest, size_t size) {
    nvs_handle_t handle;
    if (nvs_open(space, NVS_READONLY, &handle) != ESP_OK) return false;
    size_t actual = size;
    auto err = nvs_get_blob(handle, key, dest, &actual);
    nvs_close(handle);
    return err == ESP_OK && size == actual;
}

bool provisioned() {
    Verification verifier{};
    uint8_t marker[sizeof(verifier.salt)];
    return readBlob("SRP", "VERIFYDATA", &verifier, sizeof(verifier))
        && readBlob("lighting", "codeSalt", marker, sizeof(marker))
        && memcmp(marker, verifier.salt, sizeof(marker)) == 0;
}

bool setCode(const char *code) {
    if (!validCode(code) || !strcmp(code, DEFAULT_SETUP_CODE)) return false;
    Verification before{}, after{};
    readBlob("SRP", "VERIFYDATA", &before, sizeof(before));
    homeSpan.setPairingCode(code);
    if (!readBlob("SRP", "VERIFYDATA", &after, sizeof(after))
        || !memcmp(before.salt, after.salt, sizeof(after.salt))) return false;
    nvs_handle_t handle;
    if (nvs_open("lighting", NVS_READWRITE, &handle) != ESP_OK) return false;
    bool ok = nvs_set_blob(handle, "codeSalt", after.salt, sizeof(after.salt)) == ESP_OK
           && nvs_commit(handle) == ESP_OK;
    nvs_close(handle);
    return ok;
}

bool setWifi(char *args) {
    char *password = strchr(args, '\t');
    if (!password) return false;
    *password++ = 0;
    if (!*args || strlen(args) > MAX_SSID || strlen(password) < 8 ||
        strlen(password) > 63 || strchr(password, '\t')) return false;
    homeSpan.setWifiCredentials(args, password);
    struct { char ssid[MAX_SSID + 1], pwd[MAX_PWD + 1]; } saved{};
    bool ok = readBlob("WIFI", "WIFIDATA", &saved, sizeof(saved))
           && !strncmp(args, saved.ssid, sizeof(saved.ssid))
           && !strncmp(password, saved.pwd, sizeof(saved.pwd));
    explicit_bzero(&saved, sizeof(saved));
    return ok;
}

void status(const State &s) {
    Serial.printf("%s plant=%d room=%d override=%d time=%s safe=%d watchdogs=%u reset=%d "
                  "schedule=%02u:%02u %02u:%02u rev=%lu bridge=%d wifi=%d heap=%u wss=%d minHeap=%u\n",
                  mode, s.plant.on, s.room.on, s.manual, !s.timeValid ? "waiting" : s.stale ? "stale" : "synced",
                  s.safe(), s.watchdogs, resetReason, s.schedule.start / 60, s.schedule.start % 60,
                  s.schedule.end / 60, s.schedule.end % 60, (unsigned long)s.schedule.revision,
                  bridgeRunning, WiFi.isConnected(), ESP.getFreeHeap(), linkOnline(), ESP.getMinFreeHeap());
}

void handleLine(char *line) {
#if defined(LIGHTING_FAULT_TEST) && LIGHTING_FAULT_TEST

    if (line && (!strcmp(line, "test delay 2000") || !strcmp(line, "test delay 5500"))) {
        testDelayMs = !strcmp(line, "test delay 2000") ? 2000 : 5500;
        Serial.println("TEST DELAY ARMED");
        return;
    }
    if (line && (!strcmp(line, "test plant on") || !strcmp(line, "test plant off") ||
                 !strcmp(line, "test room on") || !strcmp(line, "test room off"))) {
        bool plant = !strncmp(line, "test plant ", 11);
        bool on = !strcmp(line + (plant ? 11 : 10), "on");
        Serial.println(submit({Operation::Manual, plant ? Channel::Plant : Channel::Room, on, {}}) ? "TEST APPLIED" : "TEST REJECTED");
        return;
    }
    if (line && !strcmp(line, "test stall")) {
        testStall = true;
        return;
    }
    if (line && !strncmp(line, "test savecut ", 13) &&
        line[13] >= '1' && line[13] <= '3' && line[14] == 0) {
        testSavePoint = line[13] - '0';
        Serial.println("TEST SAVE ARMED");
        return;
    }
#endif
    static int64_t confirmUntil = 0;
    bool confirm = confirmUntil > uptimeMs();
    confirmUntil = 0;
    State state;
    if (!line || xQueuePeek(snapshots, &state, 0) != pdTRUE) {
        Serial.println("Rejected");
        return;
    }
    Schedule period;
    if (!strcmp(line, "status")) {
        status(state);
    } else if (!strncmp(line, "schedule ", 9) && parsePeriod(line + 9, period)) {
        Serial.println(submit({Operation::Edit, {}, false, period}) ? "Saved" : "Rejected");
    } else if (!strncmp(line, "vps ", 4)) {
        Serial.println(configureLink(line + 4) ? "Saved. Restart to apply." : "Rejected");
    } else if (!strncmp(line, "wifi ", 5)) {
        Serial.println(setWifi(line + 5) ? "Saved. Restart to apply." : "Rejected");
    } else if (!strncmp(line, "code ", 5)) {
        Serial.println(setCode(line + 5) ? "Saved. Restart after setup." : "Rejected");
    } else if (bridgeRunning && !strcmp(line, "unpair")) {
        confirmUntil = uptimeMs() + 30000;
        Serial.println("Send CONFIRM within 30 s to clear HomeKit pairings. Any other line cancels.");
    } else if (bridgeRunning && confirm && !strcmp(line, "CONFIRM")) {
        homeSpan.processSerialCommand("U");
        Serial.println("Pairing reset requested");
    } else {
        Serial.println("Rejected");
    }
}
}  // namespace

void copyState(State &state) { xQueuePeek(snapshots, &state, portMAX_DELAY); }

void startDevice() {
    outputs.begin();  // OFF even if NVS or task startup fails.
    initLink();
    Serial.begin(115200);
    Serial.printf("%s. Disconnect mains for USB service.\n", mode);
    homeSpan.setLogLevel(-1).setSerialInputDisable(true);
    resetReason = esp_reset_reason();
    requests = xQueueCreate(1, sizeof(Request));
    replies = xQueueCreate(1, sizeof(bool));
    snapshots = xQueueCreate(1, sizeof(State));
    syncTimes = xQueueCreate(1, sizeof(int64_t));
    if (!requests || !replies || !snapshots || !syncTimes) abort();
    esp_task_wdt_config_t watchdog{5000, 0, true};
    ESP_ERROR_CHECK(esp_task_wdt_reconfigure(&watchdog));
    if (xTaskCreate(controlTask, "lighting", 6144, nullptr, 3, nullptr) != pdPASS) abort();
    State state;
    if (xQueuePeek(snapshots, &state, pdMS_TO_TICKS(2000)) != pdTRUE) return;
    if (provisioned()) { startBridge(); startLink(); }
    else Serial.println("Set Wi-Fi and unique HomeKit code over USB, then restart.");
}

void serviceInterfaces() {
    static SerialInput input;
    if (bridgeRunning) homeSpan.poll();
    for (int i = 0; i < 64 && Serial.available(); ++i) input.push(Serial.read(), handleLine);
    delay(5);
}
}  // namespace lighting
