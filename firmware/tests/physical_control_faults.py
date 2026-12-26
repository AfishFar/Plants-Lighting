import argparse
import pathlib,os,serial,time,re,threading,queue,json,urllib.request,urllib.error,http.cookiejar
from types import SimpleNamespace
parser=argparse.ArgumentParser(description="Actual ESP32 dry-run fault tests. Requires LIGHTING_FAULT_TEST firmware.")
parser.add_argument("--port",default="COM8")
parser.add_argument("--credentials-file",type=pathlib.Path,required=True)
parser.add_argument("--log",type=pathlib.Path,required=True)
args=parser.parse_args()
credentials=dict(x.split("=",1) for x in args.credentials_file.read_text().splitlines())
m=SimpleNamespace(base="https://lighting.mintech64.pro",csrf="")
m.http=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
def request(path,body=None):
 req=urllib.request.Request(m.base+"/api/"+path,
     data=None if body is None else json.dumps(body).encode(),
     headers={"User-Agent":"Mozilla/5.0 PlantsLightingSmoke","Content-Type":"application/json",
              "Origin":m.base,"X-CSRF-Token":m.csrf})
 with m.http.open(req,timeout=10) as res:
  data=res.read()
  return json.loads(data) if data else None
m.api=request
m.csrf=m.api("login",{"password":credentials["password"]})["csrf"]
log=args.log
def out(text):
 line=time.strftime("%H:%M:%S")+" "+text
 print(line,flush=True)
 with log.open("a") as f:f.write(line+"\n")
s=serial.Serial(args.port,115200,timeout=.15)
time.sleep(2)
def line(timeout=1):
 end=time.monotonic()+timeout
 while time.monotonic()<end:
  text=s.readline().decode(errors="replace").strip()
  if text:return text
 return ""
def send(text):
 s.write(text.encode()+b"\n")
def waittext(match,timeout=10):
 end=time.monotonic()+timeout
 while time.monotonic()<end:
  t=line()
  if match in t:return t
 raise RuntimeError("serial deadline "+match)
def status():
 s.reset_input_buffer();send("status")
 t=waittext("DRY RUN plant=",5)
 vals=dict(re.findall(r"(plant|room|safe|watchdogs|reset|bridge|wifi|wss|rev)=(\d+)",t))
 assert vals
 return {k:int(v) for k,v in vals.items()},t
def ready():
 end=time.monotonic()+100
 while time.monotonic()<end:
  try:vals,t=status()
  except RuntimeError:
   time.sleep(1);continue
  if vals["wss"] and vals["wifi"]:return vals,t
  time.sleep(1)
 raise RuntimeError("physical reconnect deadline")
def api(path,body=None):
 return m.api(path.removeprefix("/api/"),body)
events=queue.Queue()
def event_reader():
 req=urllib.request.Request(m.base+"/api/events",headers={"User-Agent":"Mozilla/5.0 PlantsLightingSmoke"})
 with m.http.open(req,timeout=20) as res:
  for raw in res:
   if raw.startswith(b"data: "):
    ev=json.loads(raw[6:])
    if ev.get("id"):events.put(ev)
threading.Thread(target=event_reader,daemon=True).start()
def state():return m.api("state")["state"]
def cmd(channel,on,revision=None):
 st=state();snap=st["snapshot"]
 return api("/api/command",dict(channel=channel,on=on,revision=snap[channel]["revision"] if revision is None else revision,freshness=st["freshness"]))["id"]
def outcome(id,kind,reason=None,timeout=9):
 end=time.monotonic()+timeout
 while time.monotonic()<end:
  try:e=events.get(timeout=1)
  except queue.Empty:continue
  if e["id"]==id:
   assert e["type"]==kind,e
   if reason:assert e.get("reason")==reason,e
   return e
 raise RuntimeError("event deadline")
def reset():
 s.dtr=False;s.rts=True;time.sleep(.18);s.rts=False
def schedule(pair):
 send("schedule "+pair)
 assert waittext("Saved",4)=="Saved"
 time.sleep(.2)
try:
 vals,t=ready();assert vals["watchdogs"]==0 and vals["safe"]==0;out(t)
 initial=state()["snapshot"]["schedule"]
 assert (initial["start"],initial["end"])==("07:00","17:00"),"requires baseline schedule"
 # Network delay with an independent controller-local event during transit.
 for scenario in ["same-channel","other-channel","expired"]:
  st=state();before=st["snapshot"]["room"]["revision"]
  send("test delay "+("5500" if scenario=="expired" else "2000"))
  waittext("TEST DELAY ARMED")
  rid=cmd("room",True)
  waittext("TEST REMOTE DELAY")
  if scenario=="same-channel":
   send("test room off");waittext("TEST APPLIED")
   e=outcome(rid,"rejected","conflict")
   assert e["currentRevision"]==before+1
  elif scenario=="other-channel":
   send("test plant off");waittext("TEST APPLIED")
   e=outcome(rid,"applied");assert e["currentRevision"]==before+1
  else:
   outcome(rid,"unconfirmed",timeout=8)
   waittext("TEST DECISION 2",3)
   time.sleep(.3)
   assert state()["snapshot"]["room"]["revision"]==before
  out("Delayed "+scenario+" request passed")
  # Restore Room OFF and wait for snapshot.
  rid=cmd("room",False);outcome(rid,"applied");time.sleep(.3)
 # Hardware reset while saveSchedule is active.
 for stage in [1,2,3]:
  schedule("07:00 17:00")
  originalRevision=state()["snapshot"]["schedule"]["revision"]
  send("test savecut "+str(stage));waittext("TEST SAVE ARMED")
  fresh=state()
  saveID=api("/api/schedule",dict(schedule=dict(start="07:01",end="17:02"),
             revision=originalRevision,freshness=fresh["freshness"]))["id"]
  waittext("TEST SAVE POINT "+str(stage))
  reset()
  vals,t=ready()
  outcome(saveID,"unconfirmed",timeout=10)
  snap=state()["snapshot"]
  pair=(snap["schedule"]["start"],snap["schedule"]["end"])
  assert pair in [("07:00","17:00"),("07:01","17:02")]
  if stage==1:assert pair==("07:00","17:00")
  if stage==3:assert pair==("07:01","17:02")
  assert snap["schedule"]["revision"]==originalRevision+(pair==("07:01","17:02"))
  assert vals["watchdogs"]==0
  out("Interrupted save stage "+str(stage)+" recovered "+str(pair))
 schedule("07:00 17:00")
 # Actual task watchdog and repeated reset recovery.
 for fault in range(1,5):
  if fault==4:time.sleep(35)
  send("test stall");waittext("TEST CONTROL STALLED")
  started=time.monotonic()
  text=waittext("DRY RUN. Disconnect mains",12)
  delay=time.monotonic()-started
  assert delay<=10
  bootTime=time.monotonic()
  vals,t=ready()
  assert vals["watchdogs"]==min(fault,3),t
  assert vals["reset"] in [6,7],t
  assert not vals["plant"] and not vals["room"],t
  if fault>=3:
   assert vals["safe"]==1,t
   for c in ["plant","room"]:
    rid=cmd(c,True);outcome(rid,"rejected","blocked")
  out("Watchdog fault "+str(fault)+" reset in "+str(round(delay,2))+"s; "+t)
  if fault==3:
   third=bootTime
   schedule("00:00 23:59")
   time.sleep(.5)
   vals,t=status()
   assert vals["safe"]==1 and vals["plant"]==0 and vals["room"]==0
   out("Safe mode suspended an active all-day schedule")
  if fault==4:fourth=bootTime
 # Fourth reset must extend recovery beyond the third reset's first 300s.
 checked=False
 while True:
  vals,t=status()
  age=time.monotonic()-fourth
  if time.monotonic()-third>301 and age<290 and not checked:
   assert vals["safe"]==1;checked=True;out("Fourth reset extended recovery beyond prior interval")
  if vals["safe"]==0:
   assert checked
   assert age>=295
   assert vals["watchdogs"]==0 and vals["room"]==0 and vals["plant"]==1
   out("Five-minute recovery passed at "+str(round(age,1))+"s after fourth-reset boot marker; "+t)
   break
  assert age<320
  time.sleep(2)
 schedule("07:00 17:00")
 for c in ["plant","room"]:
  rid=cmd(c,False);outcome(rid,"applied");time.sleep(.2)
 out("Original schedule and both OFF restored")
finally:
 s.close()
 try:m.api("logout",{})
 except Exception:pass
