const $ = (id) => document.getElementById(id);
const algos = [
  { key: "iterative", name: "Iteratif", color: "var(--it)", dash: "" },
  { key: "recursive", name: "Rekursif", color: "var(--re)", dash: "7 5" },
];
const num = (v) => v.toLocaleString("id-ID", { maximumFractionDigits: 2 });

fetch("/api/info").then((r) => r.json()).then((d) => ($("total").textContent = num(d.total)));

$("form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const button = e.target.querySelector("button");
  const sizes = $("sizes").value.split(",").map((s) => s.trim()).filter(Boolean).map(Number);
  if (!sizes.every(Number.isInteger)) {
    $("status").textContent = "Input size harus bilangan bulat tanpa titik, contoh: 1000, 5000.";
    return;
  }
  sizes.sort((a, b) => a - b);
  button.disabled = true;
  $("status").textContent = "Mengukur running time…";
  $("result").hidden = true;
  try {
    const res = await fetch("/api/compare", {
      method: "POST",
      body: JSON.stringify({
        term: $("term").value,
        sizes,
        iterative: $("iterative").checked,
        recursive: $("recursive").checked,
      }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error);
    const used = algos.filter((a) => data[0][a.key]);
    drawTable(data, used);
    drawChart(data, used);
    $("result").hidden = false;
    $("status").textContent = "Selesai. Setiap waktu adalah rata-rata 20 kali eksekusi.";
  } catch (err) {
    $("status").textContent = err.message || "Server tidak dapat dihubungi.";
  } finally {
    button.disabled = false;
  }
});

function drawTable(data, used) {
  const both = used.length === 2;
  const head = ["Input size", "Frekuensi", ...used.map((a) => `${a.name} (µs)`)];
  if (both) head.push("Lebih cepat");
  const rows = data.map((r) => {
    const cells = [num(r.n), num(r[used[0].key].count), ...used.map((a) => num(r[a.key].micros))];
    if (both) {
      const i = r.iterative.micros, k = r.recursive.micros;
      cells.push(i === k ? "Sama" : `${i < k ? "Iteratif" : "Rekursif"} (${num(Math.max(i, k) / Math.max(Math.min(i, k), 0.001))}×)`);
    }
    return `<tr>${cells.map((c) => `<td>${c}</td>`).join("")}</tr>`;
  });
  $("table").innerHTML = `<tr>${head.map((h) => `<th>${h}</th>`).join("")}</tr>${rows.join("")}`;
}

function drawChart(data, used) {
  const maxN = Math.max(...data.map((r) => r.n));
  const maxT = Math.max(...data.flatMap((r) => used.map((a) => r[a.key].micros)), 1) * 1.1;
  const x = (n) => 80 + (n / maxN) * 610;
  const y = (t) => 310 - (t / maxT) * 290;
  let svg = "";
  for (let i = 0; i <= 5; i++) {
    const t = (maxT / 5) * i, n = (maxN / 5) * i;
    svg += `<line x1="80" x2="690" y1="${y(t)}" y2="${y(t)}" stroke="var(--line)"/>
      <text x="72" y="${y(t) + 4}" text-anchor="end">${num(Math.round(t))}</text>
      <text x="${x(n)}" y="328" text-anchor="middle">${num(Math.round(n))}</text>`;
  }
  for (const a of used) {
    const points = data.map((r) => `${x(r.n)},${y(r[a.key].micros)}`).join(" ");
    svg += `<polyline points="${points}" fill="none" stroke="${a.color}" stroke-width="3" stroke-dasharray="${a.dash}"/>`;
    for (const r of data) {
      svg += `<circle cx="${x(r.n)}" cy="${y(r[a.key].micros)}" r="4" fill="${a.color}"><title>${a.name}, n=${r.n}: ${num(r[a.key].micros)} µs</title></circle>`;
    }
  }
  svg += `<text x="385" y="352" text-anchor="middle">Input size (n)</text>
    <text transform="translate(14 165) rotate(-90)" text-anchor="middle">Running time (µs)</text>`;
  $("chart").innerHTML = svg;
}
