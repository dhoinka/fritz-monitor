const el = (id) => document.getElementById(id);
const canvas = el("traffic");
const ctx = canvas.getContext("2d");
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
let points = [];
let end = 0;
let peak = 1;
let frame;

function draw() {
  const w = canvas.clientWidth, h = canvas.clientHeight;
  const d = devicePixelRatio;
  if (canvas.width !== Math.round(w * d) || canvas.height !== Math.round(h * d)) {
    canvas.width = Math.round(w * d);
    canvas.height = Math.round(h * d);
  }
  ctx.setTransform(d, 0, 0, d, 0, 0);
  ctx.clearRect(0, 0, w, h);
  const span = Math.max(500000, end - (points[0]?.t ?? 0));
  ctx.fillStyle = "#e6edf3";
  for (let i = 0; i <= 4; i++) ctx.fillRect(0, ((h - 2) * i) / 4, w, 1);
  for (const [key, color] of [
    ["download", "#0065bc"],
    ["upload", "#087965"],
  ]) {
    ctx.beginPath();
    ctx.strokeStyle = color;
    ctx.lineWidth = 2.5;
    let last = 0;
    for (const p of points) {
      if (p[key] == null) {
        last = 0;
        continue;
      }
      const x = w * (1 - (end - p.t) / span),
        y = h - 2 - ((h - 4) * p[key]) / peak;
      if (p.t - last > 12000) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
      last = p.t;
    }
    ctx.stroke();
  }
}

function updateChart() {
  const next = JSON.parse(el("readings").dataset.points);
  const targetEnd = next.at(-1)?.t ?? 0;
  if (points.length && targetEnd === points.at(-1).t) return;

  cancelAnimationFrame(frame);
  const startEnd = end, startPeak = peak;
  points = next;
  const targetPeak = Math.ceil(Math.max(1, ...points.flatMap(p => [p.download, p.upload])));
  el("scale").textContent = "0 – " + targetPeak + " Mbps";

  const animate = !reducedMotion.matches && startEnd && targetEnd > startEnd && targetEnd - startEnd <= 12000;
  const start = performance.now();
  function paint(now) {
    const progress = animate ? Math.min(1, Math.max(0, (now - start) / 400)) : 1;
    const eased = 1 - (1 - progress) ** 3;
    end = startEnd + (targetEnd - startEnd) * eased;
    peak = startPeak + (targetPeak - startPeak) * eased;
    draw();
    if (progress < 1) frame = requestAnimationFrame(paint);
  }
  paint(start);
}

document.querySelector("main").addEventListener("htmx:finally:request", (event) => {
  const { ctx } = event.detail;
  const successful = ctx.status === "swapped" && ctx.response.raw.ok;
  el("offline").hidden = successful;
  if (successful) updateChart();
});
addEventListener("resize", draw);
updateChart();
