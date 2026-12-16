import { build } from "esbuild";
import path from "node:path";
import { pathToFileURL } from "node:url";
const upstream = (file) =>
  import(pathToFileURL(path.resolve(process.argv[2], file)));
const { loadIcons, root } = await upstream("tools/registry.mjs");
import { parse } from "acorn";
import fs from "node:fs";
let { icons, bases, badges } = await loadIcons({ strict: true });
let names = fs.readFileSync("names", "utf8").trim().split(",");
if (process.argv[3]) {
  names = names.slice(0, +process.argv[3]);
  icons = icons.filter((x) => names.includes(x.name));
  bases = bases.filter((x) => icons.some((i) => (i.base || i.name) == x.name));
  badges = new Map(
    [...badges].filter(([k]) => icons.some((i) => i.badge === k)),
  );
} else
  names.push(...icons.map((x) => x.name).filter((k) => !names.includes(k)));
let files = [...bases, ...badges.values(), { file: "badges/_slash.js" }];
let src =
  files
    .map(({ file }, i) => "import a" + i + ' from "./' + file + '";')
    .join("\n") +
  "\nglobalThis.defs=[" +
  files.map((_, i) => "a" + i) +
  "];";
let res = await build({
  stdin: { contents: src, resolveDir: root },
  bundle: true,
  format: "esm",
  write: false,
  plugins: [
    {
      name: "strip",
      setup(b) {
        b.onLoad({ filter: /\/(icons|badges)\// }, ({ path }) => {
          let s = fs.readFileSync(path, "utf8"),
            ed = [];
          walk(
            parse(s, { ecmaVersion: "latest", sourceType: "module" }),
            (x) => {
              if (x.type == "Property" && x.key.name == "svg") ed.push(x);
            },
          );
          for (let x of ed.reverse())
            s = s.slice(0, x.start) + "svg:null" + s.slice(x.end);
          return { contents: s };
        });
      },
    },
  ],
});
function walk(x, f) {
  if (!x || typeof x != "object") return;
  if (x.type) f(x);
  Object.values(x).forEach((y) => walk(y, f));
}
let s = res.outputFiles[0].text;
let a = parse(s, { ecmaVersion: "latest" });
// Reject unfamiliar operations at generation time. This is a trusted-input compiler.
const methods = new Set(
  "abs from for toFixed max min isArray hypot join map push cos sin forEach sqrt atan2 setAttribute sign replace unshift slice reverse removeAttribute flatMap tan reduce floor sort filter includes acos pop pow entries fromEntries".split(
    " ",
  ),
);
const operators = new Set(
  "* - + <= >= < ++ -= / = || > >> % += ** ! === !== void ?? /= typeof &&".split(
    " ",
  ),
);
walk(a, (node) => {
  if (node.operator && !operators.has(node.operator))
    throw Error("Unsupported operator " + node.operator);
  if (
    node.type === "CallExpression" &&
    node.callee.type === "MemberExpression"
  ) {
    const name = node.callee.property.name;
    if (node.callee.computed || !methods.has(name))
      throw Error("Unsupported call " + s.slice(node.start, node.end));
  }
});
import { gzipSync } from "node:zlib";
const { parse: xml, renderInner } = await upstream(
  "packages/core/src/render.js",
);
const { fillTemplate } = await upstream("packages/core/src/template.js");
let data = Object.fromEntries(
  icons.map((ic) => [
    ic.name,
    fillTemplate(
      {
        name: ic.name,
        markup: renderInner(ic, { k: "__K__", paint: "template", names: true }),
      },
      { size: 36 },
    ),
  ]),
);
function tr(x) {
  if (!x) return null;
  let t = x.type,
    n = x.name ?? x.operator ?? "",
    c = [],
    v;
  switch (t) {
    case "Program":
    case "BlockStatement":
      c = x.body;
      break;
    case "Identifier":
    case "BreakStatement":
    case "ContinueStatement":
      break;
    case "Literal":
      v = x.regex?.pattern ?? x.value;
      break;
    case "VariableDeclaration":
      c = x.declarations;
      break;
    case "VariableDeclarator":
      c = [x.id, x.init];
      break;
    case "BinaryExpression":
    case "LogicalExpression":
    case "AssignmentExpression":
    case "AssignmentPattern":
      c = [x.left, x.right];
      break;
    case "UnaryExpression":
    case "ReturnStatement":
    case "SpreadElement":
    case "RestElement":
    case "UpdateExpression":
      c = [x.argument];
      break;
    case "IfStatement":
    case "ConditionalExpression":
      c = [x.test, x.consequent, x.alternate];
      break;
    case "FunctionDeclaration":
    case "FunctionExpression":
    case "ArrowFunctionExpression":
      n = x.id?.name || "";
      c = [x.body, ...x.params];
      break;
    case "CallExpression":
      c = [x.callee, ...x.arguments];
      break;
    case "ExpressionStatement":
      return tr(x.expression);
    case "Property":
    case "MemberExpression": {
      let k = x.key || x.property;
      c = [x.value || x.object];
      if (x.computed) c.push(k);
      else n = k.name ?? String(k.value);
      break;
    }
    case "ArrayExpression":
    case "ArrayPattern":
      c = x.elements;
      break;
    case "ObjectExpression":
    case "ObjectPattern":
      c = x.properties;
      break;
    case "TemplateLiteral":
      v = x.quasis.map((q) => q.value.cooked);
      c = x.expressions;
      break;
    case "ForStatement":
      c = [x.init, x.test, x.update, x.body];
      break;
    case "ForOfStatement":
    case "ForInStatement":
      c = [x.left.declarations[0].id, x.right, x.body];
      break;
    case "WhileStatement":
      c = [x.test, x.body];
      break;
    default:
      throw Error(t);
  }
  return { t, n: n || undefined, v, c: c.length ? c.map(tr) : undefined };
}
data = Object.fromEntries(names.map((n) => [n, data[n]]));
let meta = {};
for (let ic of icons) {
  let svg = data[ic.name],
    list = [];
  function els(el) {
    return el.children
      .filter((x) => typeof x != "string")
      .flatMap((x) => [x, ...els(x)]);
  }
  list = els(xml(svg));
  let names = {},
    sync = [];
  for (let [i, x] of list.entries()) {
    let get = (k) => x.getAttribute(k),
      name = get("data-n");
    if (name) names[name] = i;
    let id = get("mask")?.slice(5, -1),
      mask =
        id && list.find((y) => y.tag == "mask" && y.getAttribute("id") === id),
      shape = mask && els(mask).find((y) => y.tag == "path");
    if (shape && shape.getAttribute("d") === get("d"))
      sync.push([i, list.indexOf(shape), 0]);
    if (get("data-under") !== null) {
      let j = list.findIndex(
        (y) => y.getAttribute("data-over") === get("data-under"),
      );
      if (j >= 0) sync.push([j, i, 1]);
    }
  }
  meta[ic.name] = {
    base: bases.findIndex((x) => x.name === (ic.base || ic.name)),
    badge: ic.badge
      ? files.findIndex(
          (x) =>
            x.file ===
            (ic.badge == "off"
              ? "badges/_slash.js"
              : badges.get(ic.badge).file),
        )
      : -1,
    off: ic.badge === "off",
    names,
    sync,
    targets: [{}, { active: true }, { active: false }].flatMap((st) =>
      [false, true].map((h) => ic.target(h, st)),
    ),
  };
}
fs.writeFileSync(
  "ir.gz",
  gzipSync(JSON.stringify({ root: tr(a), meta, data, names })),
);
