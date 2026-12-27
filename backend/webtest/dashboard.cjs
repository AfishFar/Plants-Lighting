const http = require("node:http");
const fs = require("node:fs");
const path = require("node:path");
const assert = require("node:assert/strict");
const { chromium } = require("playwright");

const web = path.resolve(__dirname, "../web");
const output = process.env.PLANT_TEST_ARTIFACTS || path.join(__dirname, "artifacts");
fs.mkdirSync(output, { recursive: true });
const snap = {
  plant: { on: false, revision: 1, changedAt: "2026-12-25T08:00:00Z" },
  room: { on: false, revision: 0, changedAt: null },
  schedule: { start: "07:00", end: "17:00", revision: 3 },
  override: false, clockValid: true, clockWarning: false, safeMode: false,
  lastContact: "2026-12-25T08:00:00Z"
};
let signedIn = false, online = true, issueTickets = true, delayAck = 150;
let dropAck = false, earlyAck = false, reject = false, ticket = 0, requestCount = 0;
const streams = new Set(), posts = [], errors = [], timers = new Set();
const view = () => ({online, snapshot: structuredClone(snap), freshness: online && issueTickets ? "key-"+ticket : undefined});
function send(v) { for (const stream of streams) stream.write("data: "+JSON.stringify(v)+"\n\n"); }
function publish() { send({type:"state",data:view()}); }
function later(fn,ms) { const t=setTimeout(()=>{timers.delete(t);fn();},ms);timers.add(t);return t; }
function json(res,status,body) {res.writeHead(status,{"Content-Type":"application/json","Cache-Control":"no-store"});res.end(JSON.stringify(body));}
const server=http.createServer(async(req,res)=>{
  const url=new URL(req.url,"http://localhost");
  if (url.pathname==="/api/events") {
    if(!signedIn){res.writeHead(401);res.end();return;}
    res.writeHead(200,{"Content-Type":"text/event-stream","Cache-Control":"no-store"});
    res.write("data: "+JSON.stringify({type:"state",data:view()})+"\n\n");
    streams.add(res);req.on("close",()=>streams.delete(res));return;
  }
  if(url.pathname==="/api/state") {requestCount++;json(res,signedIn?200:401,{csrf:"dummy-csrf",state:view()});return;}
  if(req.method==="POST") {
    let raw="";for await(const chunk of req) raw+=chunk;
    const body=JSON.parse(raw);
    if(url.pathname==="/api/login") {
      signedIn=body.password==="test-password";
      json(res,signedIn?200:401,{csrf:"dummy-csrf"});return;
    }
    if(!signedIn){json(res,401,{});return;}
    assert.equal(req.headers["x-csrf-token"],"dummy-csrf");
    if(url.pathname==="/api/logout"){signedIn=false;res.writeHead(204);res.end();return;}
    posts.push({path:url.pathname,body});
    if(!online||!issueTickets||!body.freshness){json(res,409,{});return;}
    const id="id-"+posts.length;
    const perform=()=>{
      if(dropAck)return;
      if(reject){send({type:"rejected",id,reason:"conflict"});publish();return;}
      if(body.schedule) {snap.schedule={...body.schedule,revision:snap.schedule.revision+1};}
      else {snap[body.channel].on=body.on;snap[body.channel].revision++;snap[body.channel].changedAt=new Date().toISOString();if(body.channel==="plant")snap.override=true;}
      send({type:"applied",id});publish();
    };
    if(earlyAck) {perform();later(()=>json(res,200,{id,status:"pending"}),300);}
    else {json(res,200,{id,status:"pending"});later(perform,delayAck);}
    return;
  }
  const file=url.pathname==="/" ? "index.html" : url.pathname.slice(1);
  if(file==="favicon.ico"){res.writeHead(204);res.end();return;} if(!["index.html","style.css","app.js"].includes(file)){res.writeHead(404);res.end();return;}
  res.setHeader("Content-Type",file.endsWith(".js")?"text/javascript":file.endsWith(".css")?"text/css":"text/html");
  res.setHeader("Content-Security-Policy","default-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'");
  res.end(fs.readFileSync(path.join(web,file)));
});
const tick=setInterval(()=>{if(signedIn && online && issueTickets){ticket++;send({type:"freshness",key:"key-"+ticket,lastContact:"2026-12-25T10:00:00Z"});}},750);
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function waitFor(fn,timeout=10000){const limit=Date.now()+timeout;while(Date.now()<limit){if(await fn())return;await sleep(50);}throw new Error("condition deadline");}
(async()=>{
  await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));
  const browser=await chromium.launch({channel:process.env.PLANT_BROWSER || "chrome",headless:true});
  const context=await browser.newContext({viewport:{width:1280,height:1100}});
  const page=await context.newPage();
  page.on("pageerror",e=>errors.push(e.message));
  page.on("console",m=>{if(m.type()==="error" && !m.text().includes("401")) errors.push(m.text());});
  try {
    await page.goto("http://127.0.0.1:"+server.address().port);
    await page.locator("#password").waitFor({state:"visible"});
    await page.screenshot({path:path.join(output,"signin.png"),fullPage:true});
    await page.locator("#password").fill("wrong");
    await page.locator("#signin-button").click();
    await waitFor(async()=> (await page.locator("#login-message").textContent()).includes("not recognized"));
    await page.locator("#password").fill("test-password");
    await page.locator("#signin-button").click();
    const on=page.locator('[data-channel="plant"][data-on="true"]');
    await waitFor(()=>on.isEnabled());
    assert.match(await page.locator("#room-changed").textContent(),/unknown/);
    await waitFor(async()=> (await page.locator("#contact").textContent()).includes("11:00:00"));
    await page.clock.setFixedTime(new Date("2026-06-01T04:30:00Z"));
    await page.evaluate(()=>document.dispatchEvent(new Event("visibilitychange")));
    publish();
    await waitFor(async()=> (await page.locator("#next-event").textContent())==="On at 07:00");
    await page.screenshot({path:path.join(output,"dashboard.png"),fullPage:true});
    delayAck=600;
    await on.click();
    assert.match(await page.locator("#plant-result").textContent(),/Pending/);
    assert.equal(await page.locator("#plant-state").textContent(),"OFF");
    await waitFor(async()=> (await page.locator("#plant-result").textContent()).includes("confirmed ON"));
    assert.equal(await page.locator("#plant-state").textContent(),"ON");
    assert.equal(posts.at(-1).body.revision,1);
    assert.ok(posts.at(-1).body.freshness.startsWith("key-"));
    earlyAck=true;
    await page.locator('[data-channel="room"][data-on="true"]').click();
    await waitFor(async()=> (await page.locator("#room-result").textContent()).includes("confirmed ON"));
    earlyAck=false;
    console.log("R13 confirmation, early acknowledgement, no optimistic output passed");

    await page.locator("#start").fill("07:01");
    await page.locator("#end").fill("17:02");
    snap.room.on=false;snap.room.revision++;publish();
    await sleep(100);
    assert.equal(await page.locator("#start").inputValue(),"07:01");
    assert.equal(await page.locator("#end").inputValue(),"17:02");
    snap.schedule.revision++;publish();
    await waitFor(()=>page.locator("#schedule-conflict").isVisible());
    assert.ok(await page.locator("#save-schedule").isDisabled());
    await page.locator("#reset-schedule").click();
    await page.locator("#start").fill("17:00");
    const count=posts.length;
    await page.locator("#save-schedule").click();
    assert.equal(posts.length,count);
    assert.equal(await page.locator("#start").getAttribute("aria-invalid"),"true");
    await page.locator("#start").fill("07:01");
    await page.locator("#end").fill("17:02");
    await page.locator("#save-schedule").click();
    await waitFor(async()=> (await page.locator("#schedule-result").textContent()).includes("saved on"));
    await waitFor(async()=> (await page.locator("#saved-period").textContent()).startsWith("07:01"));
    assert.deepEqual(posts.at(-1).body.schedule,{start:"07:01",end:"17:02"});
    assert.equal(posts.at(-1).body.revision,4);
    console.log("R03 P03 input validation, draft preservation, revision conflict and save passed");

    dropAck=true;delayAck=50;
    await page.locator('[data-channel="room"][data-on="false"]').click();
    const lostID="id-"+posts.length, beforeReads=requestCount, beforeWrites=posts.length;
    await waitFor(async()=> (await page.locator("#room-result").textContent()).includes("Unconfirmed"),7000);
    await waitFor(()=>requestCount>beforeReads);
    send({type:"applied",id:lostID});await sleep(200);
    assert.equal(posts.length,beforeWrites);
    assert.match(await page.locator("#room-result").textContent(),/Unconfirmed/);
    dropAck=false;
    console.log("R13 five-second timeout, state refresh, no retry and late acknowledgement passed");

    issueTickets=false;
    await waitFor(()=>on.isDisabled(),6500);
    assert.match(await page.locator("#connection").textContent(),/Waiting for fresh/);
    issueTickets=true;
    await waitFor(()=>on.isEnabled());
    online=false;publish();
    await waitFor(()=>on.isDisabled());
    assert.equal(await page.locator("#connection").textContent(),"Controller offline");
    assert.equal(await page.locator("#plant-state").textContent(),"ON");
    assert.equal(await page.locator("#state-quality").textContent(),"Last known state");
    online=true;publish();await waitFor(()=>on.isEnabled());
    const writes=posts.length;
    for(const s of streams)s.end();
    await waitFor(async()=> (await page.locator("#connection").textContent())==="Updates interrupted");
    assert.ok(await on.isDisabled());
    await waitFor(()=>on.isEnabled());
    assert.equal(posts.length,writes);
    console.log("R12 stale-ticket, offline and event-stream recovery passed");

    snap.safeMode=true;snap.clockValid=false;snap.clockWarning=true;publish();
    await waitFor(()=>page.locator("#warning").isVisible());
    assert.ok(await on.isDisabled());
    assert.ok(await page.locator('[data-channel="room"][data-on="true"]').isDisabled());
    assert.ok(await page.locator('[data-channel="room"][data-on="false"]').isEnabled());
    snap.safeMode=false;publish();
    await waitFor(()=>page.locator('[data-channel="room"][data-on="true"]').isEnabled());
    assert.ok(await on.isDisabled());
    snap.clockValid=true;snap.clockWarning=false;publish();
    await waitFor(()=>on.isEnabled());
    console.log("P04 safe mode and clock controls passed");

    await page.setViewportSize({width:390,height:844});
    await page.screenshot({path:path.join(output,"mobile.png"),fullPage:true});
    assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
    await page.setViewportSize({width:320,height:780});
    assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
    await page.setViewportSize({width:1280,height:1100});
    await page.locator("#logout").click();
    await page.locator("#signin").waitFor({state:"visible"});
    assert.equal(await page.locator("#password").inputValue(),"");
    await page.locator("#password").fill("test-password");
    await page.locator("#signin-button").click();
    await waitFor(()=>on.isEnabled());
    signedIn=false;for(const s of streams)s.end();
    await page.locator("#signin").waitFor({state:"visible",timeout:10000});
    await waitFor(async()=> (await page.locator("#login-message").textContent()).includes("session ended"));
    assert.equal(errors.length,0,errors.join("\n"));
    console.log("P02 logout, session expiry, responsive layout and browser error checks passed");
  } finally {
    await context.close();await browser.close();
    for(const t of timers)clearTimeout(t);
    clearInterval(tick);for(const s of streams)s.end();
    server.close();
  }
})().catch(err=>{console.error(err);process.exitCode=1;clearInterval(tick);server.close();});
