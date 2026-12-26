#pragma once
#include "RemoteControl.h"
#include <string>
#include <ArduinoJson.h>

namespace lighting {
enum class Action { Reset, Issue, Command, Edit };
struct Work {
    Action action;
    WriteContext context{};
    Channel channel{};
    bool on{};
    Schedule period{};
};
struct Result {
    Decision decision = Decision::Offline;
    uint64_t ticket = 0;
    uint32_t revision = 0;
};

struct Protocol {
    uint64_t session = 0;
    bool ready = false;
    State previous{};
    virtual bool sendFrame(char *frame, size_t n) = 0;
    virtual Result execute(const Work &work) = 0;
    virtual void snapshot(State &state) = 0;

    bool issue() {
        JsonDocument ticket;
        ticket["ticket"] = execute({Action::Issue}).ticket;
        return transmit(ticket, "ticket");
    }
    bool transmit(JsonDocument &doc, const char *type) {
        doc["version"] = 1;
        doc["type"] = type;
        doc["session"] = session;
        char frame[896];
        if (doc.overflowed() || measureJson(doc) >= sizeof(frame)) return false;
        size_t n = serializeJson(doc, frame);
        return sendFrame(frame, n);
    }

    void outputJson(JsonObject obj, const Output &out) {
        obj["on"] = out.on;
        obj["revision"] = out.revision;
        obj["changedAt"] = nullptr;
        if (out.changedUtc) {
            tm value{};
            char iso[24];
            if (gmtime_r(&out.changedUtc, &value) && strftime(iso, sizeof(iso), "%FT%TZ", &value))
                obj["changedAt"] = std::string(iso);
        }
    }
    std::string civil(uint16_t minutes) {
        char buf[8];
        snprintf(buf, sizeof(buf), "%02u:%02u", minutes / 60, minutes % 60);
        return std::string(buf);
    }
    bool publish(const State &state) {
        JsonDocument doc;
        auto s = doc["snapshot"].to<JsonObject>();
        outputJson(s["plant"].to<JsonObject>(), state.plant);
        outputJson(s["room"].to<JsonObject>(), state.room);
        s["schedule"]["start"] = civil(state.schedule.start);
        s["schedule"]["end"] = civil(state.schedule.end);
        s["schedule"]["revision"] = state.schedule.revision;
        s["override"] = state.manual;
        s["clockValid"] = state.timeValid;
        s["clockWarning"] = state.stale;
        s["safeMode"] = state.safe();
        previous = state;
        return transmit(doc, "snapshot");
    }
    bool receive(uint8_t *payload, size_t length) {
        JsonDocument doc;
        if (length > 1024 || deserializeJson(doc, payload, length) ||
            doc["version"] != 1 || !doc["session"].is<uint64_t>()) return false;
        uint64_t id = doc["session"];
        if (!session) {
            if (doc["type"] != "hello" || !id) return false;
            session = id;
            return true;
        }
        if (session != id) return false;
        if (doc["type"] == "state_request") {
            State state;
            snapshot(state);
            if (!publish(state)) return false;
            if (!ready) {
                execute({Action::Reset, {session, 0, 0}});
                ready = true;
            }
            return true;
        }
        if (!ready || !doc["id"].is<const char *>() || !doc["ticket"].is<uint64_t>() ||
            !doc["expectedRevision"].is<uint32_t>()) return false;
        const char *request = doc["id"];
        if (strlen(request) != 43) return false;
        Work w{Action::Command, {session, doc["ticket"].as<uint64_t>(), doc["expectedRevision"].as<uint32_t>()}};
        if (doc["type"] == "command") {
            if (!doc["on"].is<bool>()) return false;
            if (doc["channel"] == "plant") w.channel = Channel::Plant;
            else if (doc["channel"] == "room") w.channel = Channel::Room;
            else return false;
            w.on = doc["on"].as<bool>();
        } else if (doc["type"] == "schedule") {
            w.action = Action::Edit;
            const char *start = doc["schedule"]["start"] | "";
            const char *end = doc["schedule"]["end"] | "";
            if (strlen(start) != 5 || strlen(end) != 5) return false;
            char pair[12];
            snprintf(pair, sizeof(pair), "%s %s", start, end);
            if (!parsePeriod(pair, w.period)) return false;
        } else return false;
        const auto result = execute(w);
        const auto decision = result.decision;
        JsonDocument reply;
        reply["id"] = request;
        reply["currentRevision"] = result.revision;
        constexpr const char *reasons[] = {"applied","offline","expired","conflict","blocked","invalid","storage"};
        reply["reason"] = reasons[static_cast<unsigned>(decision)];
        return transmit(reply, decision == Decision::Applied ? "applied" : "rejected");
    }
};
}  // namespace lighting
