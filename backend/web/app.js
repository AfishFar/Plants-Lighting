"use strict";
const el = id => document.getElementById(id);
let expiry;
function refreshKey(key) {
  clearTimeout(expiry);
  state.freshness = key;
  document.querySelectorAll("[data-channel], #schedule button").forEach(b => {b.disabled = !(state.online && key);});
  if (key) expiry = setTimeout(() => {if (state) refreshKey(null);}, 5000);
}
let csrf = "", state = null, stream = null, pending = new Set(), outcomes = new Map();
const notice = text => { el("notice").textContent = text; };
async function api(path, body) {
  const options = {credentials:"same-origin", headers:{}};
  if (body !== undefined) {
    options.method = "POST";
    options.headers = {"Content-Type":"application/json","X-CSRF-Token":csrf};
    options.body = JSON.stringify(body);
  }
  const res = await fetch(path, options);
  if (!res.ok) {
    if (res.status === 401 && path !== "/api/login") signOutView();
    throw new Error(res.status === 429 ? "Too many attempts. Try later." : res.status === 409 ? "Controller unavailable or request stale." : "Request rejected.");
  }
  return res.status === 204 ? null : res.json();
}
function signOutView() {
  if (stream) stream.close();
  stream = null; csrf = ""; state = null; pending.clear(); outcomes.clear();
  el("login").hidden = false; el("dashboard").hidden = true;
}
function render() {
  const snap = state && state.snapshot;
  const online = !!(state && state.online && snap);
  el("connection").textContent = online ? "Controller online" : "Controller offline · last contact " + (snap ? new Date(snap.lastContact).toLocaleString() : "unknown");
  for (const channel of ["plant","room"]) {
    const o = snap && snap[channel];
    el(channel).textContent = o ? (o.on ? "ON" : "OFF") + " · changed " + (o.changedAt ? new Date(o.changedAt).toLocaleString() : "unknown") : "Unknown";
  }
  if (snap) {
    if (document.activeElement !== el("start") && document.activeElement !== el("end")) {
      el("start").value = snap.schedule.start; el("end").value = snap.schedule.end;
    }
    el("health").textContent = [snap.override && "Manual override", !snap.clockValid && "Clock unavailable", snap.clockWarning && "Time synchronization overdue", snap.safeMode && "Safe mode"].filter(Boolean).join(" · ");
  }
  refreshKey(state.freshness);
}
async function start() {
  const data = await api("/api/state");
  csrf = data.csrf; state = data.state;
  el("login").hidden = true; el("dashboard").hidden = false; render();
  if (stream) stream.close();
  stream = new EventSource("/api/events");
  stream.onmessage = event => {
    const m = JSON.parse(event.data);
    if (m.type === "freshness") {refreshKey(m.key); return;}
    if (m.type === "state") {state = m.data; render(); return;}
    if (["applied","rejected","unconfirmed"].includes(m.type)) {
      outcomes.set(m.id,m.type);
      if (outcomes.size > 128) outcomes.delete(outcomes.keys().next().value);
      if (pending.delete(m.id)) showOutcome(m.type);
    }
  };
  stream.onerror = () => {if (state) {state.online = false; render();} notice("Update stream disconnected. Sign in again if the session expired.");};
}
function showOutcome(type) {
  notice(type === "applied" ? "Controller confirmed application." : type === "rejected" ? "Controller rejected the request. Refresh state before retrying." : "Unconfirmed. State requested; no command was retried.");
}
async function submit(path, body) {
  try {
    const result = await api(path,{...body,freshness:state.freshness});
    if (outcomes.has(result.id)) showOutcome(outcomes.get(result.id));
    else {pending.add(result.id); notice("Pending controller confirmation.");}
  } catch (e) {notice(e.message);}
}
el("login").onsubmit = async e => {
  e.preventDefault();
  try {await api("/api/login",{password:el("password").value}); el("password").value=""; await start(); notice("");}
  catch (err) {notice(err.message);}
};
el("logout").onclick = async () => {
  try {await api("/api/logout",{}); signOutView(); notice("Signed out.");} catch(e){notice(e.message);}
};
document.querySelectorAll("[data-channel]").forEach(b => {b.onclick = () => {
  const channel = b.dataset.channel;
  if (state && state.online && state.snapshot) submit("/api/command",{channel,on:b.dataset.on==="true",revision:state.snapshot[channel].revision});
};});
el("schedule").onsubmit = e => {
  e.preventDefault();
  if (state && state.online && state.snapshot) submit("/api/schedule",{schedule:{start:el("start").value,end:el("end").value},revision:state.snapshot.schedule.revision});
};
start().catch(() => signOutView());
