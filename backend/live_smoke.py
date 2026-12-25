"""Run on the VPS as root. Uses a simulated controller and never prints secrets."""
import base64
import http.cookiejar
import json
import os
import socket
import ssl
import struct
import urllib.request

HOST = "lighting.mintech64.pro"
BASE = "https://" + HOST
with open("/root/lighting-initial/owner-credentials.txt", encoding="utf-8") as f:
    credentials = dict(line.rstrip().split("=", 1) for line in f)
jar = http.cookiejar.CookieJar()
client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

def api(path, body=None, csrf=""):
    headers = {"Origin": BASE, "X-CSRF-Token": csrf, "User-Agent": "Mozilla/5.0 PlantsLightingSmoke"}
    if body is not None:
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(BASE + path, headers=headers,
        data=json.dumps(body).encode() if body is not None else None)
    with client.open(req, timeout=15) as response:
        data = response.read()
        return json.loads(data) if data else None

def send(sock, obj):
    payload = json.dumps(obj).encode()
    mask = os.urandom(4)
    n = len(payload)
    header = bytes([0x81, 0x80 | n]) if n < 126 else bytes([0x81, 0xfe]) + struct.pack("!H", n)
    sock.sendall(header + mask + bytes(v ^ mask[i % 4] for i, v in enumerate(payload)))

def exact(sock, n):
    b = b""
    while len(b) < n:
        chunk = sock.recv(n - len(b))
        if not chunk:
            raise RuntimeError("socket closed")
        b += chunk
    return b

def receive(sock):
    a, b = exact(sock, 2)
    n = b & 127
    if n == 126:
        n = struct.unpack("!H", exact(sock, 2))[0]
    elif n == 127:
        n = struct.unpack("!Q", exact(sock, 8))[0]
    return json.loads(exact(sock, n))

csrf = api("/api/login", {"password": credentials["password"]})["csrf"]
print("HTTPS owner login passed")
key = base64.b64encode(os.urandom(16)).decode()
sock = ssl.create_default_context().wrap_socket(socket.create_connection((HOST, 443), timeout=15), server_hostname=HOST)
sock.sendall((f"GET /ws/device HTTP/1.1\r\nHost: {HOST}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
              "User-Agent: PlantsLightingDevice/1\r\n"
              f"Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n"
              f"Authorization: Bearer {credentials['device_token']}\r\n\r\n").encode())
header = b""
while not header.endswith(b"\r\n\r\n"):
    header += exact(sock, 1)
if not header.startswith(b"HTTP/1.1 101"):
    raise RuntimeError("WebSocket upgrade failed")
print("Authenticated WSS upgrade passed")
hello = receive(sock)
receive(sock)
session = hello["session"]
snapshot = {"plant":{"on":False,"revision":0,"changedAt":None},
    "room":{"on":False,"revision":0,"changedAt":None},
    "schedule":{"start":"07:00","end":"17:00","revision":0},
    "override":False,"clockValid":True,"clockWarning":False,"safeMode":False}
send(sock, {"version":1,"type":"snapshot","session":session,"snapshot":snapshot})
send(sock, {"version":1,"type":"ticket","session":session,"ticket":1})
import time
for _ in range(30):
    state = api("/api/state")["state"]
    if state["online"] and state.get("freshness"):
        break
    time.sleep(.1)
if not state["online"]:
    raise RuntimeError("snapshot not received")
print("Authenticated dashboard snapshot update passed")
result = api("/api/command", {"channel":"plant","on":True,"revision":0,"freshness":state["freshness"]}, csrf)
command = receive(sock)
if command["type"] != "command" or command["id"] != result["id"]:
    raise RuntimeError("command mismatch")
send(sock, {"version":1,"type":"applied","session":session,"id":command["id"]})
if receive(sock)["type"] != "state_request":
    raise RuntimeError("state request missing")
sock.close()
api("/api/logout", {}, csrf)
print("Simulated command confirmation and logout passed")
