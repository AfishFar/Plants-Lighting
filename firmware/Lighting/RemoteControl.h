#pragma once

#include "Controller.h"

namespace lighting {

// Device-side checks for the WSS adapter. Access only on the controller
// task. The transport must authenticate first and supply a unique session ID.
struct WriteContext {
    uint64_t session;
    uint64_t ticket;
    uint32_t expectedRevision;
};

enum class Decision { Applied, Offline, Expired, Conflict, Blocked, Invalid, StorageFailure };

class RemoteControl {
public:
    explicit RemoteControl(Controller &controller) : controller_(controller) {}

    uint32_t revision(Channel channel) const {
        return channel == Channel::Plant ? controller_.state().plant.revision : controller_.state().room.revision;
    }
    uint32_t scheduleRevision() const { return controller_.state().schedule.revision; }

    // Use zero on disconnect. Start a new session only after snapshot exchange.
    void reset(uint64_t session) {
        session_ = session;
        for (auto &entry : issued_) entry = {};
    }

    // Issue once per second. Retain the five most recent device timestamps.
    uint64_t issue(int64_t nowMs) {
        if (!session_ || nowMs < 0) return 0;
        ++sequence_;
        issued_[sequence_ % capacity] = {sequence_, nowMs};
        return sequence_;
    }

    Decision command(WriteContext request, Channel channel, bool on, int64_t nowMs, time_t utc) {
        controller_.tick(nowMs, utc);  // A simultaneous boundary takes precedence.
        auto &state = controller_.state();
        auto &output = channel == Channel::Plant ? state.plant : state.room;
        auto result = check(request, nowMs, output.revision);
        if (result != Decision::Applied) return result;
        return controller_.command(channel, on) ? Decision::Applied : Decision::Blocked;
    }

    Decision edit(WriteContext request, Schedule period, int64_t nowMs, time_t utc) {
        controller_.tick(nowMs, utc);
        auto result = check(request, nowMs, controller_.state().schedule.revision);
        if (result != Decision::Applied) return result;
        if (!period.valid()) return Decision::Invalid;
        return controller_.edit(period) ? Decision::Applied : Decision::StorageFailure;
    }

private:
    Decision check(WriteContext request, int64_t nowMs, uint32_t revision) const {
        if (!session_ || request.session != session_) return Decision::Offline;
        const auto &entry = issued_[request.ticket % capacity];
        if (!request.ticket || entry.id != request.ticket || nowMs < entry.atMs ||
            nowMs - entry.atMs >= 5000) return Decision::Expired;
        return revision == request.expectedRevision ? Decision::Applied : Decision::Conflict;
    }

    struct Issued { uint64_t id; int64_t atMs; };
    static constexpr unsigned capacity = 5;
    Controller &controller_;
    Issued issued_[capacity]{};
    uint64_t session_ = 0;
    uint64_t sequence_ = 0;
};
}  // namespace lighting
