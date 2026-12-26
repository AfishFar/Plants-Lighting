const {chromium}=require("playwright"),{execFileSync}=require("child_process"),assert=require("assert/strict");
const ssh=(cmd)=>execFileSync("ssh",["-i",process.env.USERPROFILE+"/.ssh/id_rsa","-o","BatchMode=yes","root@178.104.13.151",cmd],{encoding:"utf8"});
(async()=>{
const credentials=Object.fromEntries(ssh("cat /root/lighting-initial/owner-credentials.txt").trim().split("\n").map(l=>l.split("=")));
const b=await chromium.launch({channel:"chrome",headless:true}),p=await b.newPage();
const wait=async(f,ms=60000)=>{const end=Date.now()+ms;while(Date.now()<end){if(await f())return;await p.waitForTimeout(100);}throw Error("deadline");};
try{
await p.goto("https://lighting.mintech64.pro/?faulttest=1");await p.locator("#password").fill(credentials.password);await p.locator("#signin-button").click();
const on=p.locator('[data-channel="room"][data-on="true"]');
await wait(()=>on.isEnabled());
const before=await p.evaluate(async()=> (await (await fetch("/api/state")).json()).state.snapshot.room.revision);
let writes=0;p.on("request",r=>{if(r.url().endsWith("/api/command")&&r.method()==="POST")writes++;});
ssh("touch /var/lib/lighting/test-drop-applied");
const start=performance.now();await on.click();
await wait(async()=> (await p.locator("#room-result").textContent()).includes("Unconfirmed"),7000);
assert(performance.now()-start>=4900);
await wait(async()=> (await p.locator("#room-state").textContent())==="ON");
await p.waitForTimeout(1000);
const after=await p.evaluate(async()=> (await (await fetch("/api/state")).json()).state.snapshot.room.revision);
assert.equal(after,before+1);assert.equal(writes,1);
console.log("Lost confirmation: Unconfirmed at",Math.round(performance.now()-start),"ms; one write and one revision");
ssh("rm /var/lib/lighting/test-drop-applied");
await p.locator('[data-channel="room"][data-on="false"]').click();
await wait(async()=> (await p.locator("#room-state").textContent())==="OFF");
ssh("touch /var/lib/lighting/test-ignore-pong");
await wait(async()=> (await p.locator("#connection").textContent())==="Controller offline",20000);
assert(await on.isDisabled());console.log("Missing pongs: controller offline and controls disabled");
ssh("rm /var/lib/lighting/test-ignore-pong");
await wait(()=>on.isEnabled());
const final=await p.evaluate(async()=> (await (await fetch("/api/state")).json()).state.snapshot.room);
assert.equal(final.on,false);assert.equal(final.revision,after+1);
console.log("Automatic physical resync passed; no replay");
await p.locator("#logout").click();
}finally{ssh("rm -f /var/lib/lighting/test-ignore-pong /var/lib/lighting/test-drop-applied");await b.close();}
})().catch(e=>{console.error(e.message);process.exitCode=1;});
