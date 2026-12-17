import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { build } from "esbuild";
import path from "node:path";
import { pathToFileURL } from "node:url";
const upstream = (file) =>
  import(pathToFileURL(path.resolve(process.argv[2], file)));
const { loadIcons, root } = await upstream("tools/registry.mjs");
import { parse } from "acorn";
import fs from "node:fs";
import { gzipSync } from "node:zlib";
const { parse: xml, renderInner } = await upstream(
  "packages/core/src/render.js",
);
const catalog = await loadIcons({ strict: true });
const native = process.argv[3] === "--motion";
const output = native && process.argv[4];
if (native && (!output || !output.endsWith(".go") || process.argv.length > 6))
  throw Error("Usage: generate.mjs <kubai-root> --motion <output.go> [names-file]");
let shadow, fillTemplate;
if (!native) {
  const { portableShadow } = await upstream("packages/core/src/color.js");
  shadow = portableShadow("#FF0000", 0.21).replace(
    'values="0 0 0 0 1 0 0 0 0 0 0 0 0 0 0 0 0 0 0.21 0"',
    'values="0 0 0 0 {sr} 0 0 0 0 {sg} 0 0 0 0 {sb} 0 0 0 0.21 0"',
  );
  if (!shadow.includes("{sr}")) throw Error("Unsupported shadow format");
  ({ fillTemplate } = await upstream("packages/core/src/template.js"));
}
const selection = process.argv[native ? 5 : 3];
const requested = selection
  ? new Set(
      fs
        .readFileSync(selection, "utf8")
        .trim()
        .split(/[\s,]+/),
    )
  : null;
const chosen = catalog.icons.filter(
  (ic) => !requested || requested.has(ic.name),
);
if (!chosen.length || (requested && requested.size !== chosen.length))
  throw Error("Empty or unknown icon selection");
const needed = new Set(chosen.map((ic) => ic.base || ic.name));
const groups = catalog.bases.filter((b) => needed.has(b.name));
if (native) await constructors();
else await generateCatalog();

async function generateCatalog() {
  const index = {},
    parts = [];
  let offset = 0;
  // Keep related variants together. Each group has independent code and metadata.
  for (let i = 0; i < groups.length; i += 32) {
    const bases = groups.slice(i, i + 32);
    const icons = chosen.filter((ic) =>
      bases.some((b) => b.name === (ic.base || ic.name)),
    );
    const badges = new Map(
      [...catalog.badges].filter(([name]) =>
        icons.some((ic) => ic.badge === name),
      ),
    );
    const bytes = await compile(bases, icons, badges);
    parts.push(bytes);
    for (const ic of icons) index[ic.name] = [offset, bytes.length];
    offset += bytes.length;
  }
  if (Object.keys(index).length !== chosen.length)
    throw Error("incomplete catalog");
  const header = Buffer.from(JSON.stringify(index));
  const length = Buffer.alloc(4);
  length.writeUInt32LE(header.length);
  await constructors();
  fs.writeFileSync("catalog.bin", Buffer.concat([Buffer.from("MOV2"), length, header, ...parts]));
  console.log(chosen.length, "icons in", parts.length, "groups");
}
async function compile(bases, icons, badges) {
  let files = [...bases, ...badges.values(), { file: "badges/_slash.js" }];
  const ast = await program(files);
  return gzipSync(
    JSON.stringify({ root: ast, ...templates(icons, bases, files) }),
  );
}
async function program(files) {
  let src =
    'import { EASE } from "./packages/core/src/motion.js"; globalThis.ease=EASE;\n' +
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
          b.onLoad({ filter: /[\\/](icons|badges)[\\/]/ }, ({ path }) => {
            let s = fs.readFileSync(path, "utf8"),
              ed = [];
            // The pinned ribbon helper maps every point twice per vertex,
            // then takes only vertex i. Specialize those two calls to O(1)
            // each. Leave exported offset and unknown revisions untouched.
            if (path.endsWith("_b2-kitchen.js") &&
                createHash("sha256").update(s).digest("hex") ===
                  "08a7d0479095783cdaccbae46ff8553f9b3f6c54c5a9d603f0b758ebf504ee72") {
              const start = s.indexOf("export function offset(");
              const end = s.indexOf("\n}", start) + 2;
              const point = s.slice(start, end)
                .replace("export function offset(pts, h)", "function offsetAt(pts, h, i)")
                .replace("return pts.map((p, i) => {", "const p = pts[i];")
                .replace("  });", "");
              s = s.slice(0, end) + "\n" + point + s.slice(end)
                .replace("offset(pts, h)[i]", "offsetAt(pts, h, i)")
                .replace("offset(pts, -h)[i]", "offsetAt(pts, -h, i)");
            }
            walk(
              parse(s, { ecmaVersion: "latest", sourceType: "module" }),
              (x) => {
                if (x.type == "Property" && ["svg","zh","tags","category","by","allow"].includes(x.key.name)) ed.push(x);
              },
            );
            for (let x of ed.reverse())
              s = s.slice(0, x.start) + s.slice(x.end).replace(/^\s*,/, "");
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
  return tr(a);
}
function templates(icons, bases, files) {
  const data = {}, meta = {}, attrs = {};
  for (const ic of icons) {
    const markup = renderInner(ic, { k: "__K__", paint: "template", names: true });
    // Bind element indices against the expanded SVG, including shadow nodes.
    const svg = native ? markup : fillTemplate({ name: ic.name, markup }, { size: 36 });
    if (!native) {
      data[ic.name] = svg.slice(0, svg.indexOf(">") + 1)
        + markup.replaceAll("{s}", shadow) + "</svg>";
    }
    function els(el) {
      return el.children
        .filter((x) => typeof x != "string")
        .flatMap((x) => [x, ...els(x)]);
    }
    const list = els(xml(svg));
    let names = {},
      sync = [];
    for (let [i, x] of list.entries()) {
      let get = (k) => x.getAttribute(k),
        name = get("data-n");
      if (name) names[name] = i;
      if (native) continue;
      let id = get("mask")?.slice(5, -1),
        mask =
          id &&
          list.find((y) => y.tag == "mask" && y.getAttribute("id") === id),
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
    if (native) {
      attrs[ic.name] = Object.fromEntries(Object.entries(names).map(([name, i]) => [
        name, Object.fromEntries([...list[i].attrs].filter(([key]) =>
          /^(d|transform|r|cx|cy|opacity|stroke-dashoffset|stroke-dasharray|x|y|width|height|rx|ry|x1|x2|y1|y2|points|stroke-width)$/.test(key))),
      ]));
    }
    meta[ic.name] = {
      tone: ic.tone,
      base: bases.findIndex((x) => x.name === (ic.base || ic.name)),
      badge: ic.badge
        ? files.findIndex(
            (x) =>
              x.file ===
              (ic.badge == "off"
                ? "badges/_slash.js"
                : catalog.badges.get(ic.badge).file),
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
  for (const [name, m] of Object.entries(meta))
    if (
      m.base < 0 ||
      (icons.find((x) => x.name === name).badge && m.badge < 0) ||
      m.sync.some(([a, b]) => a < 0 || b < 0)
    )
      throw Error("Invalid binding " + name);
  return native ? { meta, attrs } : { meta, data };
}

// Constants referenced only by individual constructors are removed by the Go
// linker when the corresponding icon isn't reachable from the application.
async function constructors() {
  const files = [
    ...groups,
    ...[...catalog.badges.values()].filter((b) =>
      chosen.some((ic) => ic.badge === b.name),
    ),
  ];
  if (chosen.some((ic) => ic.badge === "off"))
    files.push({ file: "badges/_slash.js" });
  const symbols = new Map(files.map((f, i) => [f.file, "program" + i]));
  const enc = (v) => {
    const bytes = gzipSync(JSON.stringify(v));
    // RFC 1952 OS byte varies across build hosts. Keep existing SVG assets intact.
    if (native) bytes[9] = 255;
    return bytes.toString("base64");
  };
  const header =
    "// Code generated by generate.mjs. DO NOT EDIT.\npackage kubai\n\n";
  const code = [native
    ? '// Code generated by Movo from Kubai Icons. DO NOT EDIT.\npackage motiondata\n\nimport "github.com/SoaringLabs/movo/kubai/motion"\n\n'
    : header],
    test = [header, "var constructors = map[string]func() *Player{\n"];
  const used = new Set(["New", "Player", "M", "N", "A"]);
  for (const f of files) {
    const ast = await program([f]);
    code.push("const " + symbols.get(f.file) + ' = "' + enc(ast) + '"\n');
  }
  const { meta, data, attrs } = templates(chosen, groups, files);
  for (const ic of chosen) {
    const id = ic.name
      .split("-")
      .map((part) => part[0].toUpperCase() + part.slice(1))
      .join("");
    if (!/^[A-Z][A-Za-z0-9]*$/.test(id) || used.has(id))
      throw Error("Invalid constructor " + id);
    used.add(id);
    const m = meta[ic.name],
      base = symbols.get(files[m.base].file),
      badge = m.badge < 0 ? '""' : symbols.get(files[m.badge].file);
    m.base = 0;
    if (m.badge >= 0) m.badge = 1;
    if (native) {
      const payload = enc({
        meta: { base: m.base, badge: m.badge, off: m.off, targets: m.targets },
        attrs: attrs[ic.name],
      });
      code.push(`\n// ${id} creates a pose for ${ic.name}.\nfunc ${id}() *motion.Pose { return motion.NewV1(${base}, ${badge}, "${payload}") }\n`);
      continue;
    }
    const payload = enc({ meta: m, svg: data[ic.name] });
    code.push(
      `\n// ${id} creates a player for ${ic.name}.\nfunc ${id}() *Player { return Theme{}.${id}() }\nfunc (theme Theme) ${id}() *Player { return theme.staticPlayer("${ic.name}", ${base}, ${badge}, "${payload}") }\n`,
    );
    test.push(`"${ic.name}":${id},\n`);
  }
  if (native) {
    const formatted = execFileSync("gofmt", { input: code.join(""), maxBuffer: 128 << 20 });
    fs.writeFileSync(output, formatted);
    console.log(chosen.length, "motion programs in", output);
    return;
  }
  test.push("}\n");
  fs.writeFileSync("icons_gen.go", code.join(""));
  fs.writeFileSync("icons_gen_test.go", test.join(""));
  execFileSync("gofmt", ["-w", "icons_gen.go", "icons_gen_test.go"]);
}
