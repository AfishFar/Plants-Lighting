const fs=require("node:fs"),path=require("node:path"),assert=require("node:assert/strict");
const {chromium}=require("playwright");
(async()=>{
 const browser=await chromium.launch({channel:process.env.PLANT_BROWSER||"chrome",headless:true});
 const page=await browser.newPage();
 const errors=[];page.on("pageerror",e=>errors.push(e.message));
 const state={online:true,freshness:"initial",snapshot:{
 plant:{on:false,revision:1,changedAt:null},room:{on:false,revision:0,changedAt:null},
 schedule:{start:"07:00",end:"17:00",revision:1},override:false,clockValid:true,
 clockWarning:false,safeMode:false,lastContact:"2026-12-25T09:00:00Z"}};
 await page.addInitScript(value=>{
  window.EventSource=class{
   constructor(){window.emitContact=v=>this.onmessage?.({data:JSON.stringify(v)});
    queueMicrotask(()=>this.onmessage?.({data:JSON.stringify({type:"state",data:value})}));}
   close(){}
  };
 },state);
 await page.route("https://dashboard.test/**",async route=>{
  const url=new URL(route.request().url());
  if(url.pathname==="/api/state")return route.fulfill({contentType:"application/json",body:JSON.stringify({csrf:"dummy",state})});
  const file=url.pathname==="/"?"index.html":url.pathname.slice(1);
  if(!["index.html","app.js","style.css"].includes(file))return route.fulfill({status:204});
  return route.fulfill({contentType:file.endsWith(".js")?"text/javascript":file.endsWith(".css")?"text/css":"text/html",body:fs.readFileSync(path.resolve(__dirname,"../web",file))});
 });
 try{
  await page.goto("https://dashboard.test/");
  await page.waitForFunction(()=>document.querySelector("#connection").textContent==="Controller online");
  assert.match(await page.locator("#contact").textContent(),/10:00:00/);
  await page.evaluate(()=>window.emitContact({type:"freshness",key:"next",lastContact:"2026-12-25T10:00:00Z"}));
  assert.match(await page.locator("#contact").textContent(),/11:00:00/);
  assert.equal(await page.locator("#plant-state").textContent(),"OFF");
  assert.equal(await page.locator("#room-state").textContent(),"OFF");
  await page.evaluate(()=>window.emitContact({type:"freshness",key:"legacy"}));
  assert.match(await page.locator("#contact").textContent(),/11:00:00/);
  assert.equal(errors.length,0,errors.join("\n"));
  console.log("PASS dashboard contact advances without changing outputs; legacy events remain compatible");
 }finally{await browser.close();}
})().catch(e=>{console.error(e.message);process.exitCode=1;});
