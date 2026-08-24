const formatTime = value => value ? new Date(value).toLocaleString() : "-";
const escapeText = value => String(value ?? "").replace(/[&<>"']/g, item => ({"&":"&amp;","<":"&lt;",">":"&gt;","\"":"&quot;","'":"&#39;"}[item]));

async function loadJSON(endpoint) {
  const response = await fetch(endpoint, {headers: {Accept: "application/json"}});
  const payload = await response.json();
  if (!response.ok) throw new Error(payload.error || `HTTP ${response.status}`);
  return payload;
}

function setConnection(ok, text) {
  const line = document.querySelector("[data-connection]");
  const dot = line.querySelector(".dot");
  dot.className = ok ? "dot" : "dot trip";
  line.querySelector("span:last-child").textContent = text;
}

function setMetric(name, value) {
  const node = document.querySelector(`[data-metric="${name}"]`);
  if (node) node.textContent = value;
}

function stateTag(state) {
  const danger = /trip|dump|isolated|error|false/i.test(String(state));
  const warning = /config|armed|inject|opening|clearing/i.test(String(state));
  const type = danger ? " trip" : warning ? " warn" : "";
  return `<span class="tag${type}">${escapeText(state)}</span>`;
}

document.querySelector("[data-refresh]")?.addEventListener("click", () => window.refreshView?.());
