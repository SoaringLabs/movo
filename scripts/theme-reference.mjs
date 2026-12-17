// Pipe a trusted upstream checkout's templates through its own color engine.
import { createHash } from "node:crypto";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
const load = (file) => import(pathToFileURL(resolve(process.argv[2], file)));
const { loadIcons } = await load("tools/registry.mjs");
const { renderInner } = await load("packages/core/src/render.js");
const { fillTemplate } = await load("packages/core/src/template.js");
const { icons } = await loadIcons({ strict: true });
for (const icon of icons) {
  const { name, tone } = icon;
  const markup = renderInner(icon, { k: "__K__", paint: "template", names: true });
  for (const options of [
    {},
    { accent: "#8654EC" },
    { accent: "#13A7C1", variant: "soft", badge: "#FF942E" },
    { accent: "#E95199", badge: "semantic" },
  ]) {
    const svg = fillTemplate({ name, tone, markup }, { size: 36, ...options });
    console.log(name, createHash("sha256").update(svg).digest("hex"));
  }
}
