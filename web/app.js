async function getJSON(url, opts) {
  const res = await fetch(url, opts);
  const text = await res.text();
  let data;
  try { data = JSON.parse(text); } catch { data = { raw: text }; }
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data;
}

async function refresh() {
  const stats = await getJSON("/api/stats");
  document.getElementById("stats").textContent = JSON.stringify(stats, null, 2);
  const snap = await getJSON("/api/snapshot");
  document.getElementById("snapshot").textContent = JSON.stringify(snap, null, 2);
}

async function pushOne() {
  const topic = document.getElementById("topic").value.trim();
  let payload;
  try {
    payload = JSON.parse(document.getElementById("payload").value);
  } catch (e) {
    document.getElementById("push-result").textContent = "invalid JSON: " + e;
    return;
  }
  try {
    const data = await getJSON("/api/push", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ topic, payload }),
    });
    document.getElementById("push-result").textContent = JSON.stringify(data, null, 2);
    await refresh();
  } catch (e) {
    document.getElementById("push-result").textContent = String(e);
  }
}

async function flush() {
  await getJSON("/api/flush", { method: "POST" });
  await refresh();
}

document.getElementById("btn-refresh").addEventListener("click", () => refresh().catch(alert));
document.getElementById("btn-push").addEventListener("click", () => pushOne());
document.getElementById("btn-flush").addEventListener("click", () => flush().catch(alert));
refresh().catch((e) => {
  document.getElementById("stats").textContent = String(e);
});
