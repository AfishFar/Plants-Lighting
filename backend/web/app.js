"use strict";
(() => {
  const el = id => document.getElementById(id);
  const channels = ["plant", "room"];
  const operations = new Map(), outcomes = new Map();
  let state = null, csrf = "", stream = null, streamLive = false, epoch = 0, stateVersion = 0;
  let grant = null, grantUntil = 0, expiry, retry, idleTimer, lastActivity = Date.now();
  let remembered=false;
  let draftRevision = null, draftDirty = false;
  const idleLimit = 10 * 60 * 1000;
  const clock = new Intl.DateTimeFormat("en-GB", {timeZone:"Europe/Stockholm",hour:"2-digit",minute:"2-digit",hourCycle:"h23"});
  const stamp = new Intl.DateTimeFormat("en-GB", {timeZone:"Europe/Stockholm",day:"numeric",month:"short",hour:"2-digit",minute:"2-digit",second:"2-digit",hourCycle:"h23"});
  const setText = (id, value) => {if (el(id).textContent !== value) el(id).textContent = value;};
  const dateText = value => value && Number.isFinite(Date.parse(value)) ? stamp.format(new Date(value)) + " Stockholm" : "unknown";
  const minutes = value => /^([01]\d|2[0-3]):[0-5]\d$/.test(value) ? Number(value.slice(0,2))*60+Number(value.slice(3)) : NaN;
  function notice(text, tone = "") {
    el("notice").hidden = !text;
    el("notice").dataset.tone = tone;
    setText("notice",text);
  }
  function result(target,text,tone="") {
    setText(target+"-result",text);
    el(target+"-result").dataset.tone = tone;
  }
  function active() { return !!(state?.online && state.snapshot && streamLive && grant && performance.now()<grantUntil); }
  function busy(target) { return operations.get(target)?.stage === "pending"; }
  function fresh(key) {
    clearTimeout(expiry);
    grant = key || null;
    grantUntil = key ? performance.now()+5000 : 0;
    if (key) expiry = setTimeout(() => {grant=null; controls(); connection();},5000);
    controls(); connection();
  }
  function controls() {
    const ok=active(), snap=state?.snapshot;
    document.querySelectorAll("[data-channel]").forEach(b => {
      const c=b.dataset.channel, on=b.dataset.on==="true";
      b.disabled = !ok || busy(c) || (on && (snap?.safeMode || (c==="plant" && !snap?.clockValid)));
      b.setAttribute("aria-pressed",String(snap?.[c]?.on === on));
    });
    const conflict = draftDirty && snap && draftRevision !== snap.schedule.revision;
    el("schedule-conflict").hidden = !conflict;
    el("start").disabled = el("end").disabled = !ok || busy("schedule");
    el("save-schedule").disabled = !ok || !draftDirty || conflict || busy("schedule");
    el("reset-schedule").hidden = !draftDirty;
    el("reset-schedule").disabled = busy("schedule");
  }
  function connection() {
    let text="Connecting", tone="";
    if (state) {
      if (!streamLive) text="Updates interrupted";
      else if (!state.online) {text="Controller offline";tone="offline";}
      else if (!active()) text="Waiting for fresh state";
      else {text="Controller online";tone="live";}
    }
    setText("connection",text);
    el("connection").dataset.tone=tone;
    setText("state-quality",active() ? "Live controller state" : state?.snapshot ? "Last known state" : "Waiting for state");
  }
  function timeline() {
    if (!state) return;
    const snap=state.snapshot, now=clock.format(new Date());
    setText("stockholm-now",now+" now");
    el("now-marker").removeAttribute("hidden");
    el("now-marker").setAttribute("transform","translate("+(12+minutes(now)/1440*936)+",0)");
    if (!snap) {setText("next-event","Waiting for state");return;}
    const period=snap.schedule, start=minutes(period.start), end=minutes(period.end), at=minutes(now);
    el("lit-period").setAttribute("x",12+start/1440*936);
    el("lit-period").setAttribute("width",(end-start)/1440*936);
    setText("timeline-title","Plant lighting scheduled from "+period.start+" to "+period.end+" each day in Stockholm");
    setText("saved-period",period.start+" – "+period.end+" scheduled");
    let next=at<start ? "On at "+period.start : at<end ? "Off at "+period.end : "On tomorrow at "+period.start;
    if (snap.safeMode) next="Suspended in safe mode";
    else if (!snap.clockValid) next="Waiting for controller time";
    else if (!state.online || !streamLive) next+=" · last known";
    setText("next-event",next);
  }
  function loadDraft() {
    if (!state?.snapshot) return;
    const s=state.snapshot.schedule;
    el("start").value=s.start;el("end").value=s.end;
    draftRevision=s.revision;draftDirty=false;
    el("start").removeAttribute("aria-invalid");el("end").removeAttribute("aria-invalid");
  }
  function render() {
    if (!state) return;
    const snap=state.snapshot;
    for (const c of channels) {
      const out=snap?.[c];
      setText(c+"-state",out ? out.on ? "ON" : "OFF" : "Unknown");
      el(c+"-state").dataset.unknown=String(!out);
      setText(c+"-changed","Last change "+dateText(out?.changedAt));
      if (!operations.has(c)) result(c, snap ? "Reported by controller." : "Waiting for controller state.");
    }
    setText("contact",snap ? "Last contact "+dateText(snap.lastContact) : "Waiting for controller state");
    setText("plant-mode",snap ? snap.override ? "Manual override" : "Daily schedule" : "Waiting for state");
    setText("clock-health",!snap ? "Unknown" : !snap.clockValid ? "Waiting for time" : snap.clockWarning ? "Synchronization overdue" : "Synchronized");
    setText("safe-mode",!snap ? "Unknown" : snap.safeMode ? "Safe mode · on blocked" : "Normal");
    const warnings=[];
    if (snap?.safeMode) warnings.push("Safe mode is active. On commands and the plant schedule are suspended.");
    if (snap && !snap.clockValid) warnings.push("The controller is waiting for time. Plant on commands are unavailable.");
    if (snap?.clockWarning) warnings.push("Time synchronization is overdue. The controller continues its saved schedule.");
    el("warning").hidden=!warnings.length;
    setText("warning",warnings.join(" "));
    if (!draftDirty && !busy("schedule")) loadDraft();
    controls();connection();timeline();
  }
  function acceptState(value) {
    state=value;stateVersion++;
    fresh(value.freshness);
    render();
  }
  function signOut(message="") {
    epoch++;
    if(stream) stream.close();
    stream=null;streamLive=false;csrf="";state=null;remembered=false;
    clearTimeout(retry);clearTimeout(idleTimer);clearTimeout(expiry);
    for(const op of operations.values()) clearTimeout(op.timer);
    operations.clear();outcomes.clear();grant=null;draftDirty=false;draftRevision=null;
    el("password").value="";el("remember-device").checked=false;
    el("signin").hidden=false;el("dashboard").hidden=true;el("logout").hidden=true;
    setText("login-message",message);notice("");
  }
  async function api(path,body) {
    const options={credentials:"same-origin",cache:"no-store",headers:{},signal:AbortSignal.timeout(12000)};
    if(body!==undefined) {
      options.method="POST";
      options.headers={"Content-Type":"application/json","X-CSRF-Token":csrf};
      options.body=JSON.stringify(body);
    }
    const response=await fetch(path,options);
    if(!response.ok) {
      const messages={400:"Check the values and try again.",401:path==="/api/login" ? "Password not recognized." : "Your session ended. Sign in again.",403:"The request was not authorized. Sign in again.",409:"The controller state changed or is unavailable. Check the latest state before trying again.",429:"Too many requests. Wait one minute and try again.",503:"The controller could not be reached. Check its connection."};
      const err=new Error(messages[response.status] || "The request could not be completed.");
      err.status=response.status;
      if(response.status===401 && path!=="/api/login") signOut(err.message);
      throw err;
    }
    return response.status===204 ? null : response.json();
  }
  function rememberActivity() {
    if(!state || remembered) return;
    lastActivity=Date.now();
    clearTimeout(idleTimer);
    idleTimer=setTimeout(expire,idleLimit);
  }
  function expire() {
    if(!state || remembered) return;
    if(Date.now()-lastActivity<idleLimit) {idleTimer=setTimeout(expire,idleLimit-(Date.now()-lastActivity));return;}
    // Attempt logout without keeping the private dashboard visible during I/O.
    const request=api("/api/logout",{});
    signOut("Signed out after 10 minutes of inactivity.");
    request.catch(()=>{});
  }
  async function refreshState() {
    const version=stateVersion, generation=epoch;
    try {
      const data=await api("/api/state");
      if(generation===epoch && state && version===stateVersion) acceptState(data.state);
    } catch { /* The stream handles recovery. No write is retried. */ }
  }
  function outcome(op,type,reason="") {
    if(op.stage!=="pending") return;
    if(performance.now()-op.started>=5000) type="unconfirmed";
    clearTimeout(op.timer);
    op.stage=type;
    if(type==="applied") {
      result(op.target,op.target==="schedule" ? "Schedule saved on the controller." : "Controller confirmed "+(op.on ? "ON." : "OFF."),"success");
      if(op.target==="schedule") {
        draftDirty=false;
        loadDraft();
      }
    } else if(type==="rejected") {
      const details={conflict:"The state changed before your request arrived.",expired:"The request arrived too late.",blocked:"The controller blocked this change.",storage:"The controller could not save the schedule."};
      result(op.target,"Rejected. "+(details[reason] || "Check the latest state before trying again."),"error");
    } else {
      result(op.target,"Unconfirmed. Refreshing state; the command will not be retried.","error");
      refreshState();
    }
    controls();
  }
  function processOutcome(m) {
    const op=[...operations.values()].find(x=>x.id===m.id);
    if(op) outcome(op,m.type,m.reason);
    else {
      outcomes.set(m.id,m);
      if(outcomes.size>128) outcomes.delete(outcomes.keys().next().value);
    }
  }
  function openStream(generation) {
    if(generation!==epoch || !state) return;
    if(stream) stream.close();
    streamLive=false;fresh(null);
    const source=new EventSource("/api/events");
    stream=source;
    source.onmessage=event=>{
      if(source!==stream || generation!==epoch) return;
      let m;
      try {m=JSON.parse(event.data);} catch {source.close();streamLive=false;fresh(null);return;}
      if(m.type==="state") {streamLive=true;notice("");acceptState(m.data);}
      else if(m.type==="freshness") {
        if(streamLive && state.online) {
          if(state.snapshot && m.lastContact) {
            state.snapshot.lastContact=m.lastContact;
            setText("contact","Last contact "+dateText(m.lastContact));
          }
          fresh(m.key);
        }
      }
      else if(["applied","rejected","unconfirmed"].includes(m.type)) processOutcome(m);
    };
    source.onerror=()=>{
      if(source!==stream || generation!==epoch) return;
      source.close();stream=null;streamLive=false;fresh(null);render();
      notice("Live updates are interrupted. Controls are paused while the connection recovers.");
      for(const op of operations.values()) outcome(op,"unconfirmed");
      clearTimeout(retry);
      retry=setTimeout(async()=>{
        if(generation!==epoch || !state) return;
        try {
          const data=await api("/api/state");
          if(generation!==epoch || !state) return;
          csrf=data.csrf;acceptState(data.state);openStream(generation);
        } catch {
          if(generation===epoch && state) openStream(generation);
        }
      },3000);
    };
  }
  async function start() {
    const generation=++epoch;
    const data=await api("/api/state");
    if(generation!==epoch) return;
    csrf=data.csrf;remembered=!!data.remembered;state=data.state;
    el("signin").hidden=true;el("dashboard").hidden=false;el("logout").hidden=false;
    notice("");rememberActivity();render();openStream(generation);
  }
  async function submit(target,path,body) {
    if(!active() || busy(target)) return;
    rememberActivity();
    const generation=epoch, op={target,on:body.on,id:null,stage:"pending",timer:null,started:performance.now()};
    operations.set(target,op);
    result(target,"Pending · waiting for controller confirmation.","pending");
    controls();
    op.timer=setTimeout(()=>outcome(op,"unconfirmed"),5000);
    try {
      const data=await api(path,{...body,freshness:grant});
      if(generation!==epoch) return;
      op.id=data.id;
      if(outcomes.has(data.id)) {const m=outcomes.get(data.id);outcomes.delete(data.id);outcome(op,m.type,m.reason);}
    } catch(e) {
      if(generation!==epoch) return;
      if(e.status && op.stage==="pending") {
        clearTimeout(op.timer);op.stage="rejected";result(target,e.message,"error");controls();
        if(e.status===409) refreshState();
      } else outcome(op,"unconfirmed");
    }
  }
  el("login").onsubmit=async event=>{
    event.preventDefault();
    el("signin-button").disabled=true;
    setText("login-message","Signing in…");
    try {
      await api("/api/login",{password:el("password").value,remember:el("remember-device").checked});
      el("password").value="";
      await start();
      el("logout").focus();
    } catch(e) {setText("login-message",e.status ? e.message : "Could not connect. Check your connection and try again.");}
    finally {el("signin-button").disabled=false;}
  };
  el("logout").onclick=async()=>{
    el("logout").disabled=true;
    try {await api("/api/logout",{});signOut("Signed out.");el("password").focus();}
    catch(e){if(state) notice("Sign-out could not be confirmed. Check your connection and try again.","error");}
    finally{el("logout").disabled=false;}
  };
  document.querySelectorAll("[data-channel]").forEach(button=>{
    button.onclick=()=>{
      const channel=button.dataset.channel;
      if(state?.snapshot) submit(channel,"/api/command",{channel,on:button.dataset.on==="true",revision:state.snapshot[channel].revision});
    };
  });
  for(const field of ["start","end"]) el(field).addEventListener("input",()=>{
    if(!draftDirty) draftRevision=state?.snapshot?.schedule.revision;
    draftDirty=true;rememberActivity();
    el("start").removeAttribute("aria-invalid");el("end").removeAttribute("aria-invalid");
    result("schedule","Unsaved edits.");
    controls();
  });
  el("reset-schedule").onclick=()=>{loadDraft();result("schedule","Latest saved schedule loaded.");controls();};
  el("schedule").onsubmit=event=>{
    event.preventDefault();
    if(!active() || !draftDirty || draftRevision!==state.snapshot.schedule.revision || busy("schedule")) return;
    const start=el("start").value,end=el("end").value;
    if(!Number.isFinite(minutes(start)) || !Number.isFinite(minutes(end)) || start>=end) {
      for(const field of ["start","end"]) el(field).setAttribute("aria-invalid","true");
      result("schedule","Enter a valid daily period with lights on earlier than lights off.","error");
      el("start").focus();return;
    }
    submit("schedule","/api/schedule",{schedule:{start,end},revision:draftRevision});
  };
  document.addEventListener("pointerdown",rememberActivity,{passive:true});
  document.addEventListener("keydown",rememberActivity);
  document.addEventListener("visibilitychange",()=>{
    if(!state || document.hidden) return;
    if(!remembered && Date.now()-lastActivity>=idleLimit) expire();
    else if(performance.now()>=grantUntil) {fresh(null);render();}
  });
  window.addEventListener("offline",()=>{streamLive=false;fresh(null);render();});
  setInterval(timeline,30000);
  start().catch(()=>{if(!state) signOut();});
})();
