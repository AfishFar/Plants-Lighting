#include "Controller.h"
#include <cstring>
#include <initializer_list>

namespace lighting {

Schedule Schedule::decode(uint64_t value) {
    return {uint16_t(value >> 16), uint16_t(value), uint32_t(value >> 32)};
}

static int minuteOfDay(const char *s) {
    for (int i : {0, 1, 3, 4}) {
        if (s[i] < '0' || s[i] > '9') return -1;
    }
    const int hour = 10 * (s[0] - '0') + s[1] - '0';
    const int minute = 10 * (s[3] - '0') + s[4] - '0';
    if (s[2] != ':' || hour >= 24 || minute >= 60) return -1;
    return hour * 60 + minute;
}

bool parsePeriod(const char *text, Schedule &result) {
    if (std::strlen(text) != 11 || text[5] != ' ') return false;
    int start = minuteOfDay(text);
    int end = minuteOfDay(text + 6);
    if (start < 0 || start >= end) return false;
    result = {uint16_t(start), uint16_t(end)};
    return true;
}

Controller::Controller(Store &store, Outputs &outputs, Schedule saved, uint8_t watchdogs,
                       int64_t startedMs)
    : store_(store), outputs_(outputs), startedMs_(startedMs) {
    state_.schedule = saved;
    state_.watchdogs = watchdogs;
    outputs_.write(Channel::Plant, false);
    outputs_.write(Channel::Room, false);
}

void Controller::apply(Channel channel, bool on) {
    auto &output = channel == Channel::Plant ? state_.plant : state_.room;
    if (output.on != on) {
        outputs_.write(channel, on);
        output.on = on;
        output.changedUtc = utc_;
    }
    ++output.revision;  // Includes same-state commands and boundaries (D-023).
}

void Controller::tick(int64_t nowMs, time_t utc) {
    if (state_.watchdogs && nowMs - startedMs_ >= healthyMs) {
        if (store_.saveWatchdogs(0)) state_.watchdogs = 0;
        else startedMs_ = nowMs;  // Stay fail-closed and bound flash retries.
    }
    state_.timeValid = lastSyncMs_ >= 0;
    state_.stale = state_.timeValid && nowMs - lastSyncMs_ >= staleMs;
    utc_ = state_.timeValid ? utc : 0;
    if (state_.timeValid && !state_.safe()) evaluate(false);
}

void Controller::evaluate(bool rebase) {
    std::tm local{};
    if (!localtime_r(&utc_, &local)) return;
    const int minute = local.tm_hour * 60 + local.tm_min;
    const auto &period = state_.schedule;
    const bool active = minute >= period.start && minute < period.end;

    // Number Stockholm civil days including leap years. Two ordered event
    // IDs per day. Before ON, the latest event is yesterday's OFF.
    const int y = local.tm_year + 1899;
    const int64_t day = 365LL * y + y / 4 - y / 100 + y / 400 + local.tm_yday;
    const int64_t latest = 2 * day + (minute < period.start ? -1 : active ? 0 : 1);

    // High-water mark for this schedule revision. A spring gap can skip
    // both boundaries. A repeated hour must never replay either one.
    if (!rebase && latest <= lastBoundary_) return;
    lastBoundary_ = latest;
    if (rebase && state_.manual) return;
    state_.manual = false;
    apply(Channel::Plant, active);
}

bool Controller::command(Channel channel, bool on) {
    if (on && (state_.safe() || (channel == Channel::Plant && !state_.timeValid))) {
        return false;
    }
    if (channel == Channel::Plant) state_.manual = state_.timeValid && !state_.safe();
    apply(channel, on);
    return true;
}

bool Controller::edit(Schedule period) {
    if (!period.valid()) return false;
    period.revision = state_.schedule.revision + 1;
    if (!store_.saveSchedule(period)) return false;
    state_.schedule = period;
    if (state_.timeValid && !state_.safe()) evaluate(true);
    return true;
}

}  // namespace lighting
