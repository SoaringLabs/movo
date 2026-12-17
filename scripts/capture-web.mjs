// Capture one shard from a trusted Kubai checkout. No Movo code is loaded.
import { createRequire } from "node:module";
import { once } from "node:events";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

const [, , root, rate, part, option] = process.argv;
const hz = Number(rate), shard = Number(part);
if (![30, 47].includes(hz) || !Number.isInteger(shard) || shard < 0 || shard >= 6 ||
    (option && option !== "--svg")) {
  throw Error("Usage: node scripts/capture-web.mjs CHECKOUT 30|47 SHARD_0_TO_5 [--svg]");
}
const load = file => import(pathToFileURL(resolve(root, file)));
const { JSDOM } = createRequire(resolve(root, "package.json"))("jsdom");
const { document } = new JSDOM().window;
const { loadIcons } = await load("tools/registry.mjs");
const { renderInner } = await load("packages/core/src/render.js");
const { fillTemplate } = await load("packages/core/src/template.js");
let now = 0, id = 0;
const pending = new Map();
globalThis.performance = { now: () => now };
globalThis.cancelAnimationFrame = key => pending.delete(key);
globalThis.requestAnimationFrame = callback => {
  pending.set(++id, callback);
  return id;
};
const { animate } = await load("packages/core/src/runtime.js");
const { icons } = await loadIcons({ strict: true });

// Keep the serialization order in sync with kubai/hash_test.go.
const keys = "d transform r cx cy opacity stroke-dashoffset stroke-dasharray y stroke-width".split(" ");
function digest(svg) {
  const rows = [];
  for (const node of svg.querySelectorAll("[data-n]")) {
    const fields = [];
    for (const key of keys) {
      const value = node.getAttribute(key);
      if (value === null) continue;
      const rounded = value.replace(/-?\d*\.?\d+(?:e-?\d+)?/g, n => String(Math.round(Number(n)*100)/100));
      fields.push(key + "=" + rounded);
    }
    rows.push(node.getAttribute("data-n") + "|" + fields.join(";"));
  }
  let hash = 2166136261;
  for (const ch of rows.join("\n")) hash = Math.imul(hash ^ ch.charCodeAt(0), 16777619);
  return (hash >>> 0).toString(16);
}

const scenarios = {
  inOut: [1120, [0, 560]],
  interrupt: [800, [0, hz === 30 ? 200 : 157]],
  reenter: [1400, [0, 560, hz === 30 ? 760 : 711]],
  tap: [1900, [0, 600, 1200, 1300]],
};
for (let i = shard; i < icons.length; i += 6) {
  const icon = icons[i];
  const art = renderInner(icon, { names: true, paint: "template", k: "__K__" });
  for (const [s, [end, times]] of Object.entries(scenarios)) {
    if (s === "tap" && !icon.tap) continue;
    const frames = times.map(ms => Math.round(ms * hz / 1000));
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 -3 31 31");
    svg.innerHTML = art;
    now = 0;
    const player = animate(svg, icon);
    for (let k = 0; k * 1000 <= end * hz; k++) {
      now = Math.round(k * 1e6 / hz) / 1000;
      const batch = Array.from(pending.values());
      pending.clear();
      for (const draw of batch) draw(now);
      const row = { n: icon.name, s, k, t: now, h: digest(svg) };
      if (option) row.svg = fillTemplate({name: icon.name, markup: svg.innerHTML}, {size: 36});
      const index = frames.indexOf(k);
      if (index >= 0) {
        const toggle = s === "tap" && (index === 0 || index === 3);
        row.kind = toggle ? "state" : "hover";
        row.on = s === "tap" ? index < 2 : index !== 1;
        if (toggle) player.state({active: row.on});
        else player.hover(row.on);
      }
      if (!process.stdout.write(JSON.stringify(row) + "\n")) await once(process.stdout, "drain");
    }
    player.destroy();
    pending.clear();
  }
}
