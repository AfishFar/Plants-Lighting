#include "RelayOutputs.h"
#include "RemoteControl.h"
#include "Controller.h"
#include "SerialInput.h"
#include <cstdlib>
#include <iostream>
#include <string>

using namespace lighting;
constexpr Channel plant = Channel::Plant;
constexpr Channel room = Channel::Room;

#define CHECK(condition) do { if (!(condition)) { \
    std::cerr << __FILE__ << ":" << __LINE__ << " failed: " #condition << '\n'; \
    std::exit(1); } } while (false)

struct Bench : Store, Outputs {
    std::string trace;
    uint64_t saved = Schedule{}.encode();
    uint8_t watchdogs = 0;
    bool writable = true;

    void write(Channel channel, bool on) override {
        trace += channel == plant ? (on ? "P+" : "P-") : (on ? "R+" : "R-");
    }
    bool saveSchedule(Schedule value) override {
        if (writable) saved = value.encode();
        return writable;
    }
    bool saveWatchdogs(uint8_t count) override {
        if (writable) watchdogs = count;
        return writable;
    }
    void expect(const char *test, const char *expected) {
        std::cout << test << " expected " << expected << " observed " << trace << '\n';
        CHECK(trace == expected);
    }
};

// Test timelines are entered in UTC, independently of the device TZ rule.
time_t utc(const char *stamp) {
    std::tm tm{};
    CHECK(strptime(stamp, "%Y-%m-%d %H:%M", &tm));
    return timegm(&tm);
}

void boundaries(time_t start) {
    Bench b;
    Controller c(b, b, {}, 0, 0);
    c.synced(0);
    c.tick(0, start - 1);
    CHECK(!c.state().plant.on && c.command(room, true));
    c.tick(1000, start);
    CHECK(c.state().plant.on && c.state().plant.changedUtc == start);
    c.tick(2000, start + 1);
    c.tick(35999000, start + 35999);
    CHECK(c.state().plant.on);
    c.tick(36000000, start + 36000);
    CHECK(!c.state().plant.on && c.state().room.on);
    c.tick(36001000, start + 36001);
    b.expect("R01 R06 boundaries", "P-R-R+P+P-");
}

void overrides() {
    auto day = utc("2026-01-05 00:00");
    for (bool desired : {false, true}) {
        Bench b;
        Controller c(b, b, {}, 0, 0);
        c.synced(0);
        c.tick(0, day + (desired ? 19 : 11) * 3600);
        CHECK(c.command(plant, desired));
        auto revision = c.state().plant.revision;
        if (!desired) {
            c.tick(1, day + 16 * 3600);
            CHECK(!c.state().manual && c.state().plant.revision == revision + 1);
        }
        c.tick(2, day + 30 * 3600 - 1);
        CHECK(c.state().plant.on == desired && c.state().manual == desired);
        c.tick(3, day + 30 * 3600);
        CHECK(c.state().plant.on && !c.state().manual);
        CHECK(c.state().plant.revision == revision + (desired ? 1 : 2));
        c.tick(4, day + 40 * 3600);
        CHECK(!c.state().plant.on);
        b.expect("R02 R14 manual until boundary", desired ? "P-R-P+P-" : "P-R-P+P-P+P-");
    }
}

void edits() {
    Bench b;
    Controller c(b, b, {}, 0, 0);
    Schedule s;
    CHECK(parsePeriod("07:01 17:02", s) && c.edit(s));
    auto saved = Schedule::decode(b.saved);
    CHECK(saved.start == 421 && saved.end == 1022 && saved.revision == 1);
    for (auto bad : {"17:00 17:00", "17:00 07:00", "07:60 08:00", "06:00 24:00",
                     "7:00 08:00", "00:00 00:0x", "00-00 01:00", "00:00 01:00x"}) {
        CHECK(!parsePeriod(bad, s));
    }
    CHECK(!c.edit({0, 1440}) && !c.edit({10, 10}) && !c.edit({15, 5}));
    b.writable = false;
    CHECK(!c.edit({1, 2}) && b.saved == saved.encode() && c.state().schedule.encode() == b.saved);
    b.writable = true;
    c.synced(0);
    c.tick(0, utc("2026-01-05 17:00"));
    CHECK(!c.state().plant.on);
    CHECK(c.edit({420, 1200}) && c.state().plant.on);
    CHECK(c.command(plant, false));
    CHECK(c.edit({420, 1260}) && c.state().manual && !c.state().plant.on);
    c.tick(1, utc("2026-01-05 19:00"));
    CHECK(c.state().manual);
    c.tick(2, utc("2026-01-05 20:00"));
    CHECK(!c.state().manual);
    b.expect("R03 R04 P03 edits and save failure", "P-R-P+P-");
}

void restart() {
    Bench b;
    auto noon = utc("2026-01-05 11:00");
    Controller first(b, b, {}, 0, 0);
    CHECK(first.edit({660, 780}));
    first.synced(0);
    first.tick(0, noon);
    CHECK(first.command(room, true) && first.command(plant, true));
    Controller c(b, b, Schedule::decode(b.saved), 0, 0);
    c.tick(100, noon);
    CHECK(!c.state().manual && !c.state().plant.on && !c.state().room.on);
    CHECK(!c.command(plant, true) && c.command(room, true));
    CHECK(c.state().room.changedUtc == 0);
    c.synced(101);
    c.tick(101, noon);
    CHECK(c.state().plant.on && c.state().room.on);
    c.tick(102, noon + 3600);
    CHECK(!c.state().plant.on && c.state().room.on);
    Controller night(b, b, Schedule::decode(b.saved), 0, 0);
    night.synced(0);
    night.tick(0, noon + 36000);
    CHECK(!night.state().plant.on && !night.state().room.on);
    b.expect("R05 P04 reboot and invalid time", "P-R-P+R+P-R-R+P+P-P-R-");
}

void corrections() {
    Bench b;
    Controller c(b, b, {}, 0, 0);
    c.synced(0);
    auto off = utc("2026-01-05 16:00");
    c.tick(0, off - 120);
    c.tick(1, off + 180);
    CHECK(!c.state().plant.on);
    auto revision = c.state().plant.revision;
    CHECK(c.command(plant, true));
    c.tick(2, off - 900);
    c.tick(3, off);
    CHECK(c.state().plant.on && c.state().manual && c.state().plant.revision == revision + 1);
    c.tick(4, off + 86400);
    CHECK(!c.state().manual && c.state().plant.revision == revision + 2);
    c.tick(5, off + 2 * 86400);
    CHECK(c.state().plant.revision == revision + 3);
    b.expect("R08 skipped and repeated OFF", "P-R-P+P-P+P-");

    Bench spring;
    Controller gap(spring, spring, {130, 170}, 0, 0);
    gap.synced(0);
    gap.tick(0, utc("2026-03-29 00:59"));
    CHECK(gap.command(plant, false));
    gap.tick(60000, utc("2026-03-29 01:00"));
    CHECK(!gap.state().manual && gap.state().plant.revision == 3);
    spring.expect("R08 skipped 02:10 and 02:50", "P-R-");

    Bench autumn;
    Controller repeat(autumn, autumn, {130, 170}, 0, 0);
    repeat.synced(0);
    auto two = utc("2026-10-25 00:00");
    repeat.tick(0, two);
    repeat.tick(1, two + 600);
    repeat.tick(2, two + 3000);
    CHECK(repeat.command(plant, true));
    repeat.tick(3, two + 3600);
    repeat.tick(4, two + 4200);
    repeat.tick(5, two + 6600);
    CHECK(repeat.state().manual && repeat.state().plant.revision == 4);
    autumn.expect("R08 repeated 02:10 and 02:50", "P-R-P+P-P+");
}

void outage() {
    Bench b;
    Controller c(b, b, {}, 0, 0);
    c.synced(0);
    auto day = utc("2026-01-05 00:00");
    for (int i = 0; i <= 172800; ++i) {
        c.tick(i * 1000LL, day + i);
        CHECK(c.state().stale == (i >= 86400));
    }
    c.synced(172800000);
    c.tick(172800000, day + 172800);
    CHECK(!c.state().stale);
    b.expect("R07 48 h without sync", "P-R-P+P-P+P-");
}

void watchdog() {
    Bench b;
    auto noon = utc("2026-01-05 11:00");
    for (int reset = 1; reset <= 4; ++reset) {
        uint8_t count = b.watchdogs;
        CHECK(recordReset(b, count, true));
        Controller c(b, b, {}, count, 10);
        c.synced(10);
        c.tick(10, noon);
        CHECK(c.state().safe() == (reset >= 3));
        CHECK(c.state().plant.on == (reset < 3));
        CHECK(!c.state().room.on);
        CHECK(c.command(room, true) == (reset < 3));
        CHECK(c.command(plant, true) == (reset < 3));
        c.tick(300009, noon + 86400);
        CHECK(c.state().safe() == (reset >= 3) && b.watchdogs == count);
        if (reset == 4) {
            c.tick(300010, noon);
            CHECK(!c.state().safe() && !b.watchdogs);
            CHECK(c.state().plant.on && !c.state().room.on && !c.state().manual);
        }
    }
    b.expect("R09 R10 injected reset causes and 300 s recovery", "P-R-P+R+P-R-P+R+P-R-P-R-P+");
}

static std::string received;
static void capture(char *line) { received = line ? line : "invalid"; }

void usb() {
    SerialInput parser;
    for (auto line : {std::string(129, 'a') + "status\n", std::string("sta\rtus\n"),
                      std::string("st\0atus\n", 8)}) {
        received.clear();
        for (char c : line) parser.push(c, capture);
        CHECK(received == "invalid");
    }
    for (char c : std::string("status\r\n")) parser.push(c, capture);
    CHECK(received == "status");
    CHECK(!validCode("") && !validCode("aaaaaaaa") && !validCode("12345678"));
    CHECK(!validCode("22222222") && !validCode("87654321") && !validCode("1234567x"));
    std::cout << "R18 USB invalid input rejected, next line accepted\n";
}

struct FakePins {
    std::string events;
    bool high[2]{};
    void level(int pin, bool value) {
        CHECK(pin == 25 || pin == 26);
        high[pin - 25] = value;
        events += std::to_string(pin) + (value ? "H " : "L ");
    }
    void enable(int pin) {
        CHECK(high[0] && high[1]);
        events += std::to_string(pin) + "E ";
    }
};

void relayMapping() {
    FakePins pins;
    RelayOutputs<FakePins> outputs(pins);
    outputs.begin();
    CHECK(pins.events == "25H 26H 25E 26E ");
    Bench b;
    Controller c(b, outputs, {}, 0, 0);
    CHECK(pins.high[0] && pins.high[1]);
    CHECK(!c.command(plant, true));
    c.synced(1);
    c.tick(1, utc("2026-01-05 20:00"));
    pins.events.clear();
    for (auto channel : {plant, room}) {
        CHECK(c.command(channel, true));
        CHECK(pins.high[0] == (channel != plant) && pins.high[1] == (channel != room));
        CHECK(c.command(channel, false));
        CHECK(pins.high[0] && pins.high[1]);
    }
    CHECK(pins.events == "25L 25H 26L 26H ");
    CHECK(c.command(plant, true) && c.command(room, true));
    CHECK(!pins.high[0] && !pins.high[1]);
    Controller restarted(b, outputs, {}, 0, 0);
    CHECK(pins.high[0] && pins.high[1]);
    CHECK(restarted.command(room, true) && pins.high[0] && !pins.high[1]);
    Controller safe(b, outputs, {}, 3, 0);
    safe.synced(0);
    safe.tick(1, utc("2026-01-05 11:00"));
    CHECK(!safe.command(room, true) && !safe.command(plant, true));
    CHECK(pins.high[0] && pins.high[1]);
    std::cout << "R05 R10 R20 R21 R22 simulated GPIO " << pins.events << '\n';
}

void remoteWrites() {
    Bench b;
    Controller c(b, b, {}, 0, 0);
    RemoteControl remote(c);
    auto off = utc("2026-01-05 16:00");
    CHECK(!remote.issue(0));
    remote.reset(1);
    auto ticket = remote.issue(100);
    CHECK(remote.command({1,ticket,0}, plant, true, 100, off-1) == Decision::Blocked);
    c.synced(100);
    c.tick(100, off-1);
    CHECK(c.command(plant, false));
    WriteContext request{1,ticket,c.state().plant.revision};
    CHECK(remote.command(request, plant, true, 200, off) == Decision::Conflict);
    CHECK(!c.state().manual && !c.state().plant.on);
    CHECK(remote.command({1,ticket,0}, room, true, 5099, off) == Decision::Applied);
    CHECK(remote.command({1,ticket,1}, room, false, 5100, off) == Decision::Expired);
    CHECK(c.state().room.on);
    CHECK(remote.edit({1,ticket,0}, {421,1022}, 5100, off) == Decision::Expired);
    remote.reset(0);
    CHECK(remote.command(request, plant, true, 5100, off) == Decision::Offline);
    remote.reset(2);
    ticket = remote.issue(5200);
    CHECK(remote.edit({2,0,0}, {421,1022}, 5200, off) == Decision::Expired);
    CHECK(remote.edit({1,ticket,0}, {421,1022}, 5200, off) == Decision::Offline);
    CHECK(remote.edit({2,ticket,0}, {421,1022}, 5200, off) == Decision::Applied);
    CHECK(remote.edit({2,ticket,0}, {420,1020}, 5201, off) == Decision::Conflict);
    b.writable = false;
    CHECK(remote.edit({2,ticket,1}, {420,1020}, 5202, off) == Decision::StorageFailure);
    CHECK(c.state().schedule.encode() == b.saved && c.state().schedule.start == 421);
    CHECK(remote.command({2,ticket,1}, room, false, 5199, off) == Decision::Expired);
    remote.reset(3);
    CHECK(remote.command({3,ticket,1}, room, false, 5300, off) == Decision::Expired);
    auto current = remote.issue(5300);
    CHECK(c.command(room, true));  // same-state manual request consumes revision
    CHECK(remote.command({3,current,1}, room, false, 5301, off) == Decision::Conflict);
    CHECK(remote.edit({3,current,1}, {420,420}, 5302, off) == Decision::Invalid);
    CHECK(c.state().room.on && c.state().room.revision == 2);
    b.expect("R14 P03 P04 freshness, ordering and revision checks", "P-R-P+P-R+P+");
}

void exhaustivePeriods() {
    // Enumerate all minute pairs plus the first out-of-range minute.
    unsigned accepted = 0;
    for (unsigned start = 0; start <= 1440; ++start) {
        for (unsigned end = 0; end <= 1440; ++end) {
            Schedule period{uint16_t(start), uint16_t(end), 0xabcdef01};
            CHECK(period.valid() == (start < end && end < 1440));
            if (!period.valid()) continue;
            const auto decoded = Schedule::decode(period.encode());
            CHECK(decoded.start == start && decoded.end == end &&
                  decoded.revision == period.revision);
            ++accepted;
        }
    }
    CHECK(accepted == 1036080);
    std::cout << "R03 P03 " << accepted << " valid pairs round-tripped\n";
}

void yearBoundary() {
    Bench b;
    Controller c(b, b, {0, 1}, 0, 0);
    auto midnight = utc("2026-12-31 23:00");
    c.synced(0);
    c.tick(0, midnight - 1);
    c.tick(1000, midnight);
    CHECK(c.state().plant.on);
    CHECK(c.command(plant, false));
    c.tick(2000, midnight - 1);
    c.tick(3000, midnight);
    CHECK(c.state().manual && !c.state().plant.on);
    c.tick(61000, midnight + 60);
    CHECK(!c.state().manual && !c.state().plant.on);
    b.expect("R08 one-minute period across New Year", "P-R-P+P-");
}

void safeWithoutSync() {
    Bench b;
    b.watchdogs = 3;
    b.writable = false;
    Controller c(b, b, {}, b.watchdogs, 0);
    c.tick(healthyMs, 0);
    CHECK(c.state().safe() && !c.command(room, true));
    b.writable = true;
    c.tick(2 * healthyMs, 0);
    CHECK(!c.state().safe() && !c.command(plant, true));
    CHECK(c.command(room, true));
    b.expect("R10 P04 recovery without sync after storage fault", "P-R-R+");
}

int main() {
    CHECK(setenv("TZ", stockholm, 1) == 0);
    tzset();
    exhaustivePeriods();
    yearBoundary();
    safeWithoutSync();
    relayMapping();
    remoteWrites();
    boundaries(utc("2026-01-05 06:00"));
    boundaries(utc("2026-07-05 05:00"));
    overrides();
    edits();
    restart();
    corrections();
    outage();
    watchdog();
    usb();
    std::cout << "All simulation checks passed\n";
}
