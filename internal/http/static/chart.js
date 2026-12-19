const el = (id) => document.getElementById(id);

function chart() {
  const canvas = document.querySelector("canvas"),
    ctx = canvas.getContext("2d");
  const w = canvas.clientWidth,
    h = canvas.clientHeight,
    d = devicePixelRatio;
  canvas.width = w * d;
  canvas.height = h * d;
  ctx.scale(d, d);
  const points = JSON.parse(canvas.dataset.points);
  const end = points.at(-1)?.t ?? 0;
  const span = Math.max(500000, end - (points[0]?.t ?? 0));
  const peak = Math.max(1, ...points.flatMap((p) => [p.download, p.upload]));
  el("scale").textContent = "0 – " + Math.ceil(peak) + " Mbps";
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
        y = h - 2 - ((h - 4) * p[key]) / Math.ceil(peak);
      if (p.t - last > 12000) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
      last = p.t;
    }
    ctx.stroke();
  }
}

// htmx restores width and height during settling, which clears the canvas.
document.addEventListener("htmx:afterSettle", () => {
  el("offline").hidden = true;
  chart();
});
for (const event of ["htmx:sendError", "htmx:timeout", "htmx:responseError"]) {
  document.addEventListener(event, () => {
    el("offline").hidden = false;
  });
}
addEventListener("resize", chart);
chart();
