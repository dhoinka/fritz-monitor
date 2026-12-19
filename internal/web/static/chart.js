const el = (id) => document.getElementById(id);
let points = [];
function chart() {
  const canvas = document.querySelector("canvas"),
    ctx = canvas.getContext("2d");
  const w = canvas.clientWidth,
    h = canvas.clientHeight,
    d = devicePixelRatio;
  canvas.width = w * d;
  canvas.height = h * d;
  ctx.scale(d, d);
  const now = Date.now();
  points = points.filter((p) => now - p.t <= 300000);
  const peak = Math.max(1, ...points.flatMap((p) => [p.Download, p.Upload]));
  el("scale").textContent = "0 – " + Math.ceil(peak) + " Mbps";
  ctx.fillStyle = "#e6edf3";
  for (let i = 0; i <= 4; i++) ctx.fillRect(0, ((h - 2) * i) / 4, w, 1);
  for (const [key, color] of [
    ["Download", "#0065bc"],
    ["Upload", "#087965"],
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
      const x = w * (1 - (now - p.t) / 300000),
        y = h - 2 - ((h - 4) * p[key]) / Math.ceil(peak);
      if (p.t - last > 12000) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
      last = p.t;
    }
    ctx.stroke();
  }
}

function updateChart() {
  const { at, download, upload } = el("traffic").dataset;
  const t = Number(at);
  if (t > 0 && points.at(-1)?.t !== t) {
    points.push({
      t,
      Download: download ? Number(download) : null,
      Upload: upload ? Number(upload) : null,
    });
  }
  chart();
}
// htmx restores width and height during settling, which clears the canvas.
document.addEventListener("htmx:afterSettle", () => {
  el("offline").hidden = true;
  updateChart();
});
for (const event of ["htmx:sendError", "htmx:timeout", "htmx:responseError"]) {
  document.addEventListener(event, () => {
    el("offline").hidden = false;
  });
}
addEventListener("resize", chart);
updateChart();
