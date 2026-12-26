#include "Link.h"
#include "Trust.h"
#include <Arduino.h>
#include <WiFi.h>
#include <WebSocketsClient.h>
#include "Protocol.h"
#include "FaultTest.h"
#include <esp_timer.h>
#include <nvs.h>
#include <atomic>

#if defined(DEBUG_ESP_PORT) && !defined(NODEBUG_WEBSOCKETS)
#error WebSocket debug logging may disclose credentials
#endif

namespace lighting {
namespace {
constexpr char host[] = "lighting.mintech64.pro";
struct Config { char address[64]; char token[44]; };
QueueHandle_t incoming, outgoing;
std::atomic<bool> online{false};
int64_t nowMs() { return esp_timer_get_time() / 1000; }

// Only the network task waits for a response. No socket or TLS operations
// run in the control loop. There is at most one outstanding request.
Result submitWork(const Work &work) {
    Result result;
    xQueueSend(incoming, &work, portMAX_DELAY);
    xQueueReceive(outgoing, &result, portMAX_DELAY);
    return result;
}
bool validConfig(const Config &cfg) {
    return !strncmp(cfg.address, host, sizeof(cfg.address)) && cfg.token[43] == 0 &&
        strspn(cfg.token, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") == 43;
}
}
void initLink() {
    incoming = xQueueCreate(1, sizeof(Work));
    outgoing = xQueueCreate(1, sizeof(Result));
    if (!incoming || !outgoing) abort();
}
bool linkOnline() { return online.load(); }

bool configureLink(char *args) {
    char *token = strchr(args, ' ');
    if (!token) return false;
    *token++ = 0;
    if (strcmp(args, host) || strlen(token) != 43) return false;
    Config cfg{};
    strcpy(cfg.address, args);
    strcpy(cfg.token, token);
    nvs_handle_t h;
    bool ok = false;
    if (validConfig(cfg) && nvs_open("lighting", NVS_READWRITE, &h) == ESP_OK) {
        ok = nvs_set_blob(h, "wss", &cfg, sizeof(cfg)) == ESP_OK && nvs_commit(h) == ESP_OK;
        nvs_close(h);
    }
    explicit_bzero(&cfg, sizeof(cfg));
    return ok;
}

void serviceLink(RemoteControl &remote) {
    Work w{};
    if (!xQueueReceive(incoming, &w, 0)) return;
    Result r;
    switch (w.action) {
        case Action::Reset: remote.reset(w.context.session); break;
        case Action::Issue: r.ticket = remote.issue(nowMs()); break;
        case Action::Command:
            r.decision = remote.command(w.context, w.channel, w.on, nowMs(), time(nullptr));
            break;
        case Action::Edit:
            r.decision = remote.edit(w.context, w.period, nowMs(), time(nullptr));
            break;
    }
    // Capture on the controller task after applying/rejecting the request.
    // A queued snapshot can lag this decision.
    r.revision = w.action == Action::Edit ? remote.scheduleRevision() : remote.revision(w.channel);
    xQueueOverwrite(outgoing, &r);
}
namespace {
// The library does not emit a disconnect event on a failed TCP/TLS dial.
struct Client : WebSocketsClient {
    bool dialFailed() const { return _lastConnectionFail != 0 && _client.status == WSC_NOT_CONNECTED; }
} ws;
int64_t nextTicket = 0, lastPing = 0;
uint32_t retry = 1000;
bool failed = false;

struct DeviceProtocol : Protocol {
    bool sendFrame(char *frame, size_t n) override { return ws.sendTXT(frame, n); }
    Result execute(const Work &work) override {
#if defined(LIGHTING_FAULT_TEST) && LIGHTING_FAULT_TEST
        if (work.action == Action::Command || work.action == Action::Edit) {
            int delay = testDelayMs.exchange(0);
            if (delay) {
                Serial.println("TEST REMOTE DELAY");
                vTaskDelay(pdMS_TO_TICKS(delay));
            }
        }
#endif
        auto result = submitWork(work);
#if defined(LIGHTING_FAULT_TEST) && LIGHTING_FAULT_TEST
        if (work.action == Action::Command || work.action == Action::Edit)
            Serial.printf("TEST DECISION %u revision=%lu\n", static_cast<unsigned>(result.decision),
                          static_cast<unsigned long>(result.revision));
#endif
        return result;
    }
    void snapshot(State &state) override { copyState(state); }
} protocol;
void event(WStype_t type, uint8_t *payload, size_t n) {
    switch (type) {
        case WStype_CONNECTED: case WStype_PING: lastPing = nowMs(); break;
        case WStype_TEXT:
            if (!protocol.receive(payload, n)) failed = true;
            if (protocol.ready && !online && !failed) {
                nextTicket = 0;
                retry = 1000;
                online = true;
            }
            break;
        case WStype_PONG: break;
        default: failed = true; break;
    }
}
void networkTask(void *) {
    for (;;) {
        State state;
        copyState(state);
        if (!WiFi.isConnected() || !state.timeValid) {
            delay(500);
            continue;
        }
        failed = false;
        const auto started = nowMs();
        lastPing = started;
        while (!failed && WiFi.isConnected() && nowMs() - lastPing < 16000 &&
               (online || nowMs() - started < 20000)) {
            ws.loop();
            if (ws.dialFailed()) failed = true;
            if (online && !failed) {
                if (nowMs() >= nextTicket) {
                    nextTicket = nowMs() + 1000;
                    if (!protocol.issue()) failed = true;
                }
                copyState(state);
                if (state.plant.revision != protocol.previous.plant.revision ||
                    state.room.revision != protocol.previous.room.revision ||
                    state.schedule.revision != protocol.previous.schedule.revision ||
                    state.timeValid != protocol.previous.timeValid || state.stale != protocol.previous.stale ||
                    state.safe() != protocol.previous.safe()) {
                    if (!protocol.publish(state)) failed = true;
                }
            }
            delay(10);
        }
        online = false;
        protocol.session = 0;
        protocol.ready = false;
        submitWork({Action::Reset});
        ws.disconnect();
        delay(retry + esp_random() % 501);
        retry = retry >= 15000 ? 30000 : retry * 2;
    }
}
}
void startLink() {
    Config cfg{};
    size_t n = sizeof(cfg);
    nvs_handle_t h;
    if (nvs_open("lighting", NVS_READONLY, &h) != ESP_OK) return;
    bool ok = nvs_get_blob(h, "wss", &cfg, &n) == ESP_OK && n == sizeof(cfg) && validConfig(cfg);
    nvs_close(h);
    if (ok) {
        ws.beginSslWithCA(host, 443, "/ws/device", trustRoot, "");
        ws.setExtraHeaders("");  // Remove the default browser Origin header.
        ws.setAuthorization((String("Bearer ") + cfg.token).c_str());
        ws.setReconnectInterval(500);
        ws.onEvent(event);
        if (xTaskCreate(networkTask, "device-wss", 12288, nullptr, 1, nullptr) != pdPASS)
            Serial.println("WSS task unavailable");
    }
    explicit_bzero(&cfg, sizeof(cfg));
}
}
