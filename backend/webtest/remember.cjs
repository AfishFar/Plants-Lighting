const fs=require("fs"),path=require("path"),assert=require("assert/strict"),{chromium}=require("playwright");
(async()=>{
const browser=await chromium.launch({channel:"chrome",headless:true});
try{for(const remembered of [true,false]){
 const page=await browser.newPage();
 await page.clock.install();
 const state={online:false,snapshot:null};
 await page.addInitScript(()=>{window.EventSource=class{close(){}};});
 await page.route("https://dashboard.test/**",r=>{
  const u=new URL(r.request().url());
  if(u.pathname==="/api/state")return r.fulfill({contentType:"application/json",body:JSON.stringify({csrf:"dummy",remembered,state})});
  if(u.pathname==="/api/logout")return r.fulfill({status:204});
  const f=u.pathname==="/"?"index.html":u.pathname.slice(1);
  if(!["index.html","style.css","app.js"].includes(f))return r.fulfill({status:204});
  return r.fulfill({contentType:f.endsWith(".js")?"text/javascript":f.endsWith(".css")?"text/css":"text/html",body:fs.readFileSync(path.resolve(__dirname,"../web",f))});
 });
 await page.goto("https://dashboard.test/");
 await page.locator("#dashboard").waitFor({state:"visible"});
 await page.clock.runFor(11*60*1000);
 assert.equal(await page.locator("#dashboard").isVisible(),remembered);
 assert.equal(await page.locator("#signin").isVisible(),!remembered);
 console.log(remembered?"Remembered browser bypasses ten-minute idle logout":"Regular browser still expires after ten minutes (controlled clock)");
 await page.close();
}}finally{await browser.close();}
})().catch(e=>{console.error(e.message);process.exitCode=1;});
