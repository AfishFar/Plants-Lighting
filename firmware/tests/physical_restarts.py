"""Exercises pre-sync and active/inactive restart behavior, leaving a nondefault schedule for a manual power-cycle check."""
import argparse
import pathlib,os,serial,time,re,json,urllib.request,http.cookiejar
parser=argparse.ArgumentParser(description="Physical ESP32 active/inactive restart tests. Requires dry-run LIGHTING_FAULT_TEST firmware.")
parser.add_argument("--credentials-file",type=pathlib.Path,required=True)
parser.add_argument("--port",default="COM8")
parser.add_argument("--log",type=pathlib.Path,required=True)
args=parser.parse_args()
creds=dict(x.split("=",1) for x in args.credentials_file.read_text().splitlines())
base="https://lighting.mintech64.pro";csrf=""
client=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
def api(path,body=None):
 r=urllib.request.Request(base+"/api/"+path,data=None if body is None else json.dumps(body).encode(),
 headers={"User-Agent":"Mozilla/5.0 PlantsLightingSmoke","Content-Type":"application/json","Origin":base,"X-CSRF-Token":csrf})
 with client.open(r,timeout=12) as res:
  b=res.read();return json.loads(b) if b else None
csrf=api("login",{"password":creds["password"]})["csrf"]
log=args.log
def out(text):
 line=time.strftime("%Y-%m-%d %H:%M:%S")+" "+text
 print(line,flush=True)
 with log.open("a") as f:f.write(line+"\n")
def wait_state(predicate,limit=90):
 end=time.monotonic()+limit
 while time.monotonic()<end:
  st=api("state")["state"]
  if predicate(st):return st
  time.sleep(.2)
 raise RuntimeError("state deadline")
def live():return wait_state(lambda s:s["online"] and s.get("freshness"))
def schedule(start,end):
 st=live();old=st["snapshot"]["schedule"]["revision"]
 api("schedule",dict(schedule=dict(start=start,end=end),revision=old,freshness=st["freshness"]))
 return wait_state(lambda s:s["online"] and s["snapshot"]["schedule"]["revision"]==old+1)["snapshot"]["schedule"]
def command(c,on):
 st=live();rev=st["snapshot"][c]["revision"]
 api("command",dict(channel=c,on=on,revision=rev,freshness=st["freshness"]))
 return wait_state(lambda s:s["online"] and s["snapshot"][c]["revision"]==rev+1 and s["snapshot"][c]["on"]==on)
s=serial.Serial(args.port,115200,timeout=.06)
def line(timeout=1):
 end=time.monotonic()+timeout
 while time.monotonic()<end:
  text=s.readline().decode(errors="replace").strip()
  if text:return text
 return ""
def serial_status():
 s.write(b"status\n")
 end=time.monotonic()+2
 while time.monotonic()<end:
  text=line(.3)
  if text.startswith("DRY RUN plant="):
   vals=dict(re.findall(r"(plant|room|override|safe|watchdogs|rev|bridge|wifi|wss)=(\d+)",text))
   vals={k:int(v) for k,v in vals.items()}
   vals["valid"]="time=synced" in text
   return vals,text
 return None,None
def response(expected):
 end=time.monotonic()+3
 while time.monotonic()<end:
  text=line(.3)
  if text.startswith("TEST "):
   assert text==expected,text
   return
 raise RuntimeError("local command response deadline")
def reset_observe(active,local_room=False):
 s.reset_input_buffer();s.dtr=False;s.rts=True;time.sleep(.18);s.rts=False
 first=None;requested=False;observed=False;end=time.monotonic()+90
 while time.monotonic()<end:
  v,text=serial_status()
  if not v:continue
  if first is None:
   first=v
   assert not v["valid"],"missed pre-sync window"
   assert not v["plant"] and not v["room"] and not v["override"]
   out("Restart begins OFF/OFF with time unavailable and override cleared")
   if local_room:
    s.write(b"test plant on\n")
    response("TEST REJECTED")
    s.write(b"test room on\n")
    response("TEST APPLIED")
    requested=True
  if requested and not v["valid"]:
   assert not v["plant"]
   if v["room"]:out("Pre-sync local Room ON accepted while Plants remained OFF");requested=False;observed=True
  if v["valid"] and v["wss"]:
   assert v["plant"]==int(active)
   assert v["room"]==int(local_room)
   assert not v["override"] and v["safe"]==0 and v["watchdogs"]==0
   if local_room:assert observed,"pre-sync Room observation missed"
   out("Recovered "+("active" if active else "inactive")+" period: "+text)
   wait_state(lambda st:st["online"] and st["snapshot"]["plant"]["on"]==active and st["snapshot"]["room"]["on"]==local_room)
   return
  time.sleep(.1)
 raise RuntimeError("restart deadline")
try:
 time.sleep(2);v,text=serial_status();assert v and v["safe"]==0 and v["watchdogs"]==0
 out(text);live()
 schedule("00:00","23:59")
 command("plant",True);command("room",True)
 reset_observe(True,True)
 command("plant",True);command("room",True)
 reset_observe(True,False)
 schedule("00:00","00:01")
 command("plant",True);command("room",True)
 reset_observe(False,False)
 saved=schedule("07:01","17:02")
 out("Nondefault dashboard schedule saved for full power-cycle check, revision "+str(saved["revision"]))
 args.log.with_suffix(".expected.json").write_text(json.dumps(saved))
finally:
 s.close();api("logout",{})
