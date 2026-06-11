"use strict";

const $ = (id) => document.getElementById(id);
const stateBadge = $("state-badge");
const syncBadge = $("sync-badge");
const phaseMsg = $("phase-msg");
const btnStart = $("btn-start");
const btnStop = $("btn-stop");
const btnPause = $("btn-pause");
const btnQuery = $("btn-query");
const statusStrip = $("status-strip");

const START_STATES = new Set(["IDLE", "STOPPED", "ERROR"]);

function setState(snap) {
  const state = snap.state;
  stateBadge.textContent = state;
  stateBadge.className = "badge state-" + state;
  phaseMsg.textContent = snap.message || "";

  btnStart.disabled = !START_STATES.has(state);
  $("wipe").disabled = btnStart.disabled;
  btnStop.disabled = state === "IDLE";

  // Pause/resume only meaningful while running.
  const paused = !!snap.consumer_paused;
  btnPause.disabled = state !== "RUNNING";
  btnPause.textContent = paused ? "▶ Resume listener" : "⏸ Pause listener";
  btnPause.classList.toggle("paused", paused);

  if (state !== "RUNNING") {
    syncBadge.classList.add("hidden");
  }

  if (snap.verification) {
    renderVerification(snap.verification);
  }
}

function renderVerification(v) {
  const lines = [v.ok ? "✓ verified: no demo processes remain" : "⚠ stop completed with warnings:"];
  for (const w of v.warnings || []) lines.push("  - " + w);
  if (v.containers && v.containers.length) lines.push("  containers: " + v.containers.join(", "));
  statusStrip.textContent = lines.join("\n");
  statusStrip.classList.remove("hidden");
}

function keyset(rows) {
  const s = new Set();
  for (const r of rows) s.add(`${r.id}|${r.total_cents}|${r.status}`);
  return s;
}

// Rows arrive newest→oldest already (ORDER BY created_at DESC, id DESC) — render as-is.
function renderTable(tbodyId, rows, otherKeys) {
  const tbody = document.querySelector(`#${tbodyId} tbody`);
  tbody.innerHTML = "";
  for (const r of rows) {
    const tr = document.createElement("tr");
    const k = `${r.id}|${r.total_cents}|${r.status}`;
    if (otherKeys && !otherKeys.has(k)) tr.className = "only-here";
    for (const col of ["id", "total_cents", "status", "created_at"]) {
      const td = document.createElement("td");
      td.textContent = r[col] ?? "";
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }
}

// Button-driven: SELECT * ... ORDER BY created_at DESC, id DESC LIMIT 10 on both tables.
function renderQuery(data) {
  const src = data.source || [];
  const tgt = data.target || [];
  renderTable("src-table", src, keyset(tgt));
  renderTable("tgt-table", tgt, keyset(src));
  $("src-count").textContent = data.source_available ? `(${src.length} shown)` : "(unavailable)";
  $("tgt-count").textContent = data.target_available ? `(${tgt.length} shown)` : "(unavailable)";
}

// Live sync badge (full-table compare, streamed while running).
function updateSync(data) {
  syncBadge.classList.remove("hidden");
  if (data.in_sync) {
    syncBadge.textContent = "IN SYNC ✓";
    syncBadge.className = "badge sync in-sync";
  } else {
    syncBadge.textContent = "OUT OF SYNC ✗";
    syncBadge.className = "badge sync out-of-sync";
  }
}

async function post(path) {
  const res = await fetch(path, { method: "POST" });
  try { return await res.json(); } catch { return {}; }
}

async function runQuery() {
  btnQuery.disabled = true;
  try {
    const data = await (await fetch("/api/query")).json();
    renderQuery(data);
  } catch {} finally {
    btnQuery.disabled = false;
  }
}

btnStart.addEventListener("click", async () => {
  btnStart.disabled = true;
  const wipe = $("wipe").checked;
  await post("/api/start?wipe=" + wipe);
});

btnStop.addEventListener("click", async () => {
  btnStop.disabled = true;
  const r = await post("/api/stop");
  if (r.verification) renderVerification(r.verification);
});

btnPause.addEventListener("click", async () => {
  const resume = btnPause.textContent.includes("Resume");
  btnPause.disabled = true;
  await post(resume ? "/api/resume" : "/api/pause");
});

btnQuery.addEventListener("click", runQuery);

function connect() {
  const es = new EventSource("/events");
  es.addEventListener("status", (e) => setState(JSON.parse(e.data)));
  es.addEventListener("tables", (e) => updateSync(JSON.parse(e.data)));
  es.onerror = () => {
    es.close();
    // Reconnect and re-sync state after a short delay.
    setTimeout(async () => {
      try {
        const snap = await (await fetch("/api/status")).json();
        setState(snap);
      } catch {}
      connect();
    }, 1500);
  };
}

connect();
runQuery();  // populate once on load so the panels aren't empty
