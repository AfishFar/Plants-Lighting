"""Exercises actual offline snapshots and local state changes. Restores auth on exit."""
import argparse
import pathlib,os,serial,time,json,subprocess,urllib.request,http.cookiejar
from types import SimpleNamespace
parser=argparse.ArgumentParser(description="Live ESP32/backend snapshot recovery. Requires dry-run LIGHTING_FAULT_TEST firmware.")
parser.add_argument("--credentials-file",type=pathlib.Path,required=True)
parser.add_argument("--ssh-key",type=pathlib.Path,default=pathlib.Path.home()/".ssh/id_rsa")
parser.add_argument("--port",default="COM8")
parser.add_argument("--log",type=pathlib.Path,required=True)
args=parser.parse_args()
m=SimpleNamespace(base="https://lighting.mintech64.pro",csrf="",
 creds=dict(x.split("=",1) for x in args.credentials_file.read_text().splitlines()),
 ssh=["ssh","-i",str(args.ssh_key),"-o","BatchMode=yes","-o","StrictHostKeyChecking=yes","root@178.104.13.151"])
m.http=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
def request(path,body=None):
 r=urllib.request.Request(m.base+"/api/"+path,
 data=None if body is None else json.dumps(body).encode(),
 headers={"User-Agent":"Mozilla/5.0 PlantsLightingSmoke","Content-Type":"application/json","Origin":m.base,"X-CSRF-Token":m.csrf})
 with m.http.open(r,timeout=12) as res:
  data=res.read()
  return json.loads(data) if data else None
m.api=request
m.csrf=m.api("login",{"password":m.creds["password"]})["csrf"]
m.state=lambda:m.api("state")["state"]
root="/root/lighting-snapshot-recovery-"+str(time.time_ns())
def remote(cmd):return subprocess.check_output(m.ssh+[cmd],text=True)
def out(t):
 text=time.strftime("%Y-%m-%d %H:%M:%S")+" "+t
 print(text,flush=True)
 with args.log.open("a") as f:f.write(text+"\n")
def wait(predicate,limit=100):
 end=time.monotonic()+limit
 while time.monotonic()<end:
  st=m.state()
  if predicate(st):return st
  time.sleep(.3)
 raise RuntimeError("snapshot state deadline")
def live():return wait(lambda st:st["online"] and st.get("freshness"))
def cmd(c,on):
 st=live();rev=st["snapshot"][c]["revision"]
 m.api("command",dict(channel=c,on=on,revision=rev,freshness=st["freshness"]))
 return wait(lambda st:st["online"] and st["snapshot"][c]["revision"]==rev+1 and st["snapshot"][c]["on"]==on)
s=serial.Serial(args.port,115200,timeout=.2);time.sleep(2)
s.reset_input_buffer();s.write(b"status\n");time.sleep(.4);status=s.read(4096)
assert b"DRY RUN" in status
prepared=False
try:
 st=live()
 st=cmd("plant",True);st=cmd("room",True)
 before=st["snapshot"]
 assert all(before[c]["changedAt"] for c in ["plant","room"])
 remote("umask 077; mkdir "+root+"; cp -p /etc/lighting/auth.json "+root+"/auth.original; /opt/lighting/lighting-server -prepare-rotation device -rotation-dir "+root+"/temporary")
 prepared=True
 remote("install -o root -g lighting -m640 "+root+"/temporary/auth.json /etc/lighting/auth.next; mv /etc/lighting/auth.next /etc/lighting/auth.json")
 cached=wait(lambda st:not st["online"])["snapshot"]
 assert {k:v for k,v in cached.items() if k!="lastContact"}=={k:v for k,v in before.items() if k!="lastContact"}
 assert cached["lastContact"]>=before["lastContact"]
 disk=json.loads(remote("cat /var/lib/lighting/snapshot.json"))
 assert disk==cached
 out("Actual controller offline; complete retained snapshot matches private disk file")
 oldpid=remote("systemctl show -p MainPID --value lighting").strip()
 remote("systemctl restart lighting")
 assert remote("systemctl show -p MainPID --value lighting").strip()!=oldpid
 m.csrf=m.api("login",{"password":m.creds["password"]})["csrf"]
 recovered=m.state()
 assert not recovered["online"] and recovered["snapshot"]==cached
 out("Offline backend restart preserved both states, revisions, change times, schedule, override, health and lastContact exactly")
 # Change only the local controller while WSS authentication remains denied.
 s.reset_input_buffer();s.write(b"test room off\n")
 end=time.monotonic()+4;reply=b""
 while time.monotonic()<end:
  reply+=s.read(4096)
  if b"TEST APPLIED" in reply:break
 assert b"TEST APPLIED" in reply
 s.write(b"status\n");time.sleep(.4);reply=s.read(4096)
 assert b"room=0" in reply and b"wss=0" in reply and b"watchdogs=0" in reply
 remote("install -o root -g lighting -m640 "+root+"/auth.original /etc/lighting/auth.next; mv /etc/lighting/auth.next /etc/lighting/auth.json")
 fresh=live()["snapshot"]
 assert fresh["room"]["on"] is False
 assert fresh["room"]["revision"]==cached["room"]["revision"]+1
 assert fresh["plant"]==cached["plant"]
 assert fresh["schedule"]==cached["schedule"]
 assert fresh["room"]["changedAt"]>cached["room"]["changedAt"]
 assert fresh["lastContact"]>cached["lastContact"]
 assert fresh["override"]==cached["override"]
 out("Fresh actual-device snapshot replaced cached Room ON with local OFF; revisions prove no output replay")
 cmd("plant",False);cmd("room",False)
 out("Both outputs commanded OFF after snapshot test")
finally:
 if prepared:
  remote("install -o root -g lighting -m640 "+root+"/auth.original /etc/lighting/auth.next; mv /etc/lighting/auth.next /etc/lighting/auth.json")
 s.close()
 try:m.api("logout",{})
 except Exception:pass
