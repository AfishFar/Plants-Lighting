#include "Protocol.h"
#include <iostream>
#include <chrono>
using namespace lighting;

// Host-only device. No GPIO, real NVS, Wi-Fi or HomeKit.
struct Fixture : Outputs, Store, Protocol {
    void write(Channel, bool) override {}
    bool saveSchedule(Schedule) override { return true; }
    bool saveWatchdogs(uint8_t) override { return true; }
    Controller controller{*this, *this, {}, 0, 0};
    RemoteControl remote{controller};
    void snapshot(State &s) override { s = controller.state(); }
    bool sendFrame(char *frame, size_t n) override {
        std::cout.write(frame, n) << std::endl;
        return std::cout.good();
    }
    Result execute(const Work &w) override {
        using namespace std::chrono;
        auto ms = duration_cast<milliseconds>(steady_clock::now().time_since_epoch()).count();
        Result result;
        switch (w.action) {
            case Action::Reset: remote.reset(w.context.session); break;
            case Action::Issue: result.ticket = remote.issue(ms); break;
            case Action::Command:
                result.decision = remote.command(w.context, w.channel, w.on, ms, time(nullptr));
                break;
            case Action::Edit:
                result.decision = remote.edit(w.context, w.period, ms, time(nullptr));
                break;
        }
        result.revision = w.action == Action::Edit ? remote.scheduleRevision() : remote.revision(w.channel);
        return result;
    }
};
int main() {
    setenv("TZ", stockholm, 1);
    tzset();
    Fixture peer;
    peer.controller.synced(0);
    peer.controller.tick(0, time(nullptr));
    std::string line;
    while (std::getline(std::cin, line)) {
        bool ok = line == "issue" ? peer.ready && peer.issue() :
            peer.receive(reinterpret_cast<uint8_t *>(line.data()), line.size());
        if (!ok) return 1;
        std::cout << "." << std::endl;
    }
}
