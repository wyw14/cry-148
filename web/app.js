const view = document.body.dataset.view;
const root = document.querySelector("#content");
const summary = document.querySelector("#summary");
const updated = document.querySelector("#updated");

const escapeHTML = (value) => String(value ?? "")
  .replaceAll("&", "&amp;")
  .replaceAll("<", "&lt;")
  .replaceAll(">", "&gt;")
  .replaceAll('"', "&quot;")
  .replaceAll("'", "&#039;");

async function request(path, options = {}) {
  const response = await fetch(path, {
    headers: {"Content-Type": "application/json", ...(options.headers || {})},
    ...options,
  });
  const payload = await response.json();
  if (!response.ok || payload.error) {
    throw new Error(payload.error?.message || `Request failed with ${response.status}`);
  }
  return payload.data;
}

function metric(label, value) {
  return `<div class="metric"><span>${escapeHTML(label)}</span><strong>${escapeHTML(value)}</strong></div>`;
}

function status(value, good = ["stable", "online", "running", "holding", "ok", "approved"]) {
  const text = String(value || "unknown");
  const kind = good.includes(text) ? "ok" : (["failed", "tripped", "isolated", "critical", "stopped"].includes(text) ? "bad" : "warn");
  return `<span class="status ${kind}">${escapeHTML(text)}</span>`;
}

function dateTime(value) {
  if (!value) return "-";
  return new Intl.DateTimeFormat(undefined, {dateStyle: "short", timeStyle: "medium"}).format(new Date(value));
}

function setError(error) {
  root.innerHTML = `<div class="error">${escapeHTML(error.message)}</div>`;
}

function setUpdated() {
  updated.textContent = `Updated ${dateTime(new Date().toISOString())}`;
}

async function renderOperations() {
  const data = await request("/api/operations/");
  const current = data.current;
  summary.innerHTML = metric("Phase", current.phase) + metric("Load", `${current.load_mw.toFixed(1)} MW`) + metric("Permit", current.permit ? "Granted" : "Held") + metric("Route version", data.route.version);
  root.innerHTML = `
    <section class="panel">
      <div class="panel-header"><h2>Active route</h2><span class="muted">${escapeHTML(current.id)}</span></div>
      <div class="panel-body topology">
        <div class="topology-node">${escapeHTML(data.route.inlet)}</div>
        <div class="topology-node">${escapeHTML(data.route.compartment)}</div>
        <div class="topology-node">${escapeHTML(data.route.outlet)}</div>
        <div class="topology-node">${data.route.bypass ? "Controlled bypass" : "Treatment online"}</div>
      </div>
    </section>
    <section class="panel">
      <div class="panel-header"><h2>Operation history</h2><span class="muted">${data.history.length} revisions</span></div>
      <div class="table-wrap"><table><thead><tr><th>Revision</th><th>Phase</th><th>Load</th><th>Permit</th><th>Updated</th></tr></thead><tbody>
        ${data.history.slice().reverse().map(item => `<tr><td>${escapeHTML(item.revision.slice(0, 8))}</td><td>${status(item.phase)}</td><td>${item.load_mw.toFixed(1)} MW</td><td>${item.permit ? "Granted" : "Held"}</td><td>${dateTime(item.updated_at)}</td></tr>`).join("")}
      </tbody></table></div>
    </section>`;
}

async function renderEquipment() {
  const data = await request("/api/equipment/");
  const available = data.items.filter(item => item.available).length;
  summary.innerHTML = metric("Available", `${available}/${data.items.length}`) + metric("Furnace capacity", `${data.furnace_capacity_mw.toFixed(0)} MW`) + metric("Boiler capacity", `${data.boiler_capacity_mw.toFixed(0)} MW`);
  root.innerHTML = `<section class="panel"><div class="panel-header"><h2>Process equipment</h2><span class="muted">Live controller state</span></div><div class="table-wrap"><table><thead><tr><th>Name</th><th>Kind</th><th>Mode</th><th>Capacity</th><th>Temperature</th><th>Pressure / rate</th><th></th></tr></thead><tbody>
    ${data.items.map(item => `<tr><td>${escapeHTML(item.name)}</td><td>${escapeHTML(item.kind)}</td><td>${status(item.available ? item.mode : "isolated")}</td><td>${item.capacity.toFixed(1)}</td><td>${item.temperature.toFixed(1)}</td><td>${item.pressure.toFixed(2)}</td><td>${item.kind === "baghouse" && item.available ? `<button data-isolate="${escapeHTML(item.id)}">Isolate</button>` : ""}</td></tr>`).join("")}
  </tbody></table></div></section>`;
  root.querySelectorAll("[data-isolate]").forEach(button => button.addEventListener("click", async () => {
    button.disabled = true;
    try {
      await request(`/api/equipment/baghouse/${encodeURIComponent(button.dataset.isolate)}/isolate`, {method: "POST", body: "{}"});
      await load();
    } catch (error) {
      setError(error);
    }
  }));
}

async function renderInterlocks() {
  const data = await request("/api/interlocks/");
  summary.innerHTML = metric("Active", data.summary.active) + metric("Total", data.summary.total) + metric("Run permit", data.summary.permit ? "Granted" : "Held");
  root.innerHTML = `<section class="panel"><div class="panel-header"><h2>Interlock matrix</h2><span class="muted">${dateTime(data.summary.updated_at)}</span></div><div class="table-wrap"><table><thead><tr><th>Name</th><th>Source</th><th>State</th><th>Reason</th><th>Updated</th></tr></thead><tbody>
    ${data.items.map(item => `<tr><td>${escapeHTML(item.name)}</td><td>${escapeHTML(item.source)}</td><td>${status(item.active ? "active" : "clear", ["clear"])}</td><td>${escapeHTML(item.reason || "-")}</td><td>${dateTime(item.updated_at)}</td></tr>`).join("")}
  </tbody></table></div></section>`;
}

async function renderIncidents() {
  const data = await request("/api/incidents/");
  summary.innerHTML = metric("Open", data.open) + metric("Retained", data.items.length) + metric("Critical", data.items.filter(item => item.severity === "critical" && !item.acknowledged).length);
  root.innerHTML = `<section class="panel"><div class="panel-header"><h2>Incident register</h2><span class="muted">Newest first</span></div><div class="table-wrap"><table><thead><tr><th>Title</th><th>Severity</th><th>State</th><th>Created</th><th></th></tr></thead><tbody>
    ${data.items.length ? data.items.map(item => `<tr><td>${escapeHTML(item.title)}</td><td>${status(item.severity)}</td><td>${item.acknowledged ? `Acknowledged by ${escapeHTML(item.acknowledged_by)}` : "Open"}</td><td>${dateTime(item.created_at)}</td><td>${item.acknowledged ? "" : `<button data-ack="${escapeHTML(item.id)}">Acknowledge</button>`}</td></tr>`).join("") : `<tr><td colspan="5" class="empty">No incidents</td></tr>`}
  </tbody></table></div></section>`;
  root.querySelectorAll("[data-ack]").forEach(button => button.addEventListener("click", async () => {
    button.disabled = true;
    try {
      await request(`/api/incidents/${encodeURIComponent(button.dataset.ack)}/acknowledge`, {method: "POST", body: JSON.stringify({operator: "control-room"})});
      await load();
    } catch (error) {
      setError(error);
    }
  }));
}

async function command(path, body) {
  await request(path, {method: "POST", body: JSON.stringify(body)});
  await load();
}

document.querySelectorAll("[data-command]").forEach(button => button.addEventListener("click", async () => {
  button.disabled = true;
  try {
    const name = button.dataset.command;
    if (name === "start") await command("/api/operations/start", {load_mw: Number(document.querySelector("#load")?.value || 24)});
    if (name === "derate") await command("/api/operations/derate", {fraction: Number(document.querySelector("#fraction")?.value || 0.7), timeout_ms: 1000});
    if (name === "bypass") await command("/api/operations/bypass", {reason: document.querySelector("#reason")?.value || "controlled inspection", operator: "control-room", emergency: false});
    if (name === "stop") await command("/api/operations/stop", {});
  } catch (error) {
    setError(error);
  } finally {
    button.disabled = false;
  }
}));

async function load() {
  try {
    if (view === "operations") await renderOperations();
    if (view === "equipment") await renderEquipment();
    if (view === "interlocks") await renderInterlocks();
    if (view === "incidents") await renderIncidents();
    setUpdated();
  } catch (error) {
    setError(error);
  }
}

load();
setInterval(load, 10000);
