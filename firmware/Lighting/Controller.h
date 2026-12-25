#pragma once

#include <cstdint>
#include <ctime>

namespace lighting {

constexpr char stockholm[] = "CET-1CEST,M3.5.0/2,M10.5.0/3";
constexpr int64_t healthyMs = 300'000;
constexpr int64_t staleMs = 24 * 60 * 60 * 1000;

struct Schedule {
    uint16_t start = 420;
    uint16_t end = 1020;
    uint32_t revision = 0;

    bool valid() const { return start < end && end < 1440; }
    // One NVS scalar. Never commit the two boundaries separately.
    uint64_t encode() const { return (uint64_t(revision) << 32) | (uint32_t(start) << 16) | end; }
    static Schedule decode(uint64_t value);
};

bool parsePeriod(const char *text, Schedule &result);

enum class Channel { Plant, Room };

struct Output {
    bool on = false;
    uint32_t revision = 0;
    time_t changedUtc = 0;  // zero means unknown
};

struct State {
    Schedule schedule;
    Output plant;
    Output room;
    bool manual = false;
    bool timeValid = false;
    bool stale = false;
    uint8_t watchdogs = 0;

    bool safe() const { return watchdogs >= 3; }
};

struct Store {
    virtual bool saveSchedule(Schedule schedule) = 0;
    virtual bool saveWatchdogs(uint8_t count) = 0;
};

// Retain the streak across resets until a complete healthy interval.
inline bool recordReset(Store &store, uint8_t &count, bool watchdog) {
    if (!watchdog || count >= 3) return true;
    return store.saveWatchdogs(++count);
}

struct Outputs {
    virtual void write(Channel channel, bool on) = 0;
};

// One owner. Call tick before each request, with UTC from the synchronized
// system clock and uptime from a separate monotonic source.
class Controller {
public:
    Controller(Store &store, Outputs &outputs, Schedule saved, uint8_t watchdogs,
               int64_t startedMs);
    const State &state() const { return state_; }
    void synced(int64_t atMs) { lastSyncMs_ = atMs; }
    void tick(int64_t nowMs, time_t utc);
    bool command(Channel channel, bool on);
    bool edit(Schedule period);

private:
    void apply(Channel channel, bool on);
    void evaluate(bool rebase);

    Store &store_;
    Outputs &outputs_;
    State state_{};
    int64_t startedMs_;
    int64_t lastSyncMs_ = -1;
    int64_t lastBoundary_ = -1;
    time_t utc_ = 0;
};

}  // namespace lighting
