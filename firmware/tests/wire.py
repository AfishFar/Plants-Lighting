"""Exercise the actual firmware codec and controller over stdio with no network."""
import json
import subprocess
import sys

binary = sys.argv[1]
session = (1 << 48) - 1
request = "A" * 43


def frame(kind, **fields):
    return json.dumps(dict(version=1, session=session, type=kind, **fields))


def run(lines, success=True):
    result = subprocess.run([binary], text=True, input="\n".join(lines) + "\n",
                            capture_output=True, timeout=5)
    assert result.returncode == (0 if success else 1), result.stderr
    return [json.loads(line) for line in result.stdout.splitlines() if line != "."]


hello = frame("hello")
read = frame("state_request")
start = [hello, read, "issue"]
write = dict(id=request, ticket=1, expectedRevision=0)
command = frame("command", channel="room", on=True, **write)
edit = frame("schedule", schedule={"start": "07:01", "end": "17:02"}, **write)
events = run(start + [command, read, command, edit, read, edit])
assert [e["type"] for e in events] == [
    "snapshot", "ticket", "applied", "snapshot", "rejected", "applied", "snapshot", "rejected"]
assert all(e["session"] == session and e["version"] == 1 for e in events)
assert events[1]["ticket"] == 1
assert events[2]["id"] == request
assert [events[i]["currentRevision"] for i in [2, 4, 5, 7]] == [1, 1, 1, 1]
assert events[3]["snapshot"]["room"]["on"] is True
assert events[3]["snapshot"]["room"]["changedAt"].endswith("Z")
assert events[4]["reason"] == events[7]["reason"] == "conflict"
assert events[6]["snapshot"]["schedule"] == {"start": "07:01", "end": "17:02", "revision": 1}
assert run(start + ["issue"] * 5 + [command])[-1]["reason"] == "expired"
assert run(start + ["issue"] * 5 + [command])[-1]["currentRevision"] == 0
for lines in ([command], [hello, command], start + [frame("command", channel="room", **write)],
              start + [frame("command", channel="other", on=True, **write)],
              start + [frame("schedule", schedule={"start": "19:00", "end": "07:00"}, **write)],
              start + [json.dumps({"version": 1, "type": "state_request", "session": session - 1})],
              [hello.replace('"version": 1', '"version": 2')], ["x" * 1025]):
    run(lines, success=False)
print("R03 R12 R13 R14 P03 P04 firmware protocol checks passed")
