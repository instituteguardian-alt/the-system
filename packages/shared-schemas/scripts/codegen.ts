import { readFileSync, writeFileSync, mkdirSync, rmSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { compile } from "json-schema-to-typescript";

const HERE = dirname(fileURLToPath(import.meta.url));
const SRC = join(HERE, "..", "src");
const OUT_TS = join(HERE, "..", "generated", "ts");
const OUT_RUST = join(HERE, "..", "generated", "rust");
const OUT_GO = join(HERE, "..", "generated", "go");

const SCHEMAS = [
  "telemetry-event.schema.json",
  "payload-session.schema.json",
  "payload-sensor.schema.json",
  "payload-input.schema.json",
  "payload-state.schema.json",
  "endpoint-state.schema.json",
  "policy-config.schema.json",
  "audit-record.schema.json",
  "traffic-blend.schema.json",
];

function refName(ref: string): string {
  const base = ref.split("/").pop()!;
  return base.replace(".schema.json", "").replace(/-([a-z])/g, (_, c: string) => c.toUpperCase());
}

function snakeCase(s: string): string {
  return s.replace(/[A-Z]/g, (m) => "_" + m.toLowerCase());
}

function toPascal(s: string): string {
  return s
    .split(/[_-]/)
    .map((p) => p.charAt(0).toUpperCase() + p.slice(1))
    .join("");
}

function emitRust(schema: { title?: string; $id: string; $defs?: Record<string, unknown>; properties?: Record<string, unknown>; required?: string[] }): string {
  const lines: string[] = [];
  const defs = schema.$defs ?? {};
  const rootTitle = schema.title ?? "Root";

  lines.push(`// GENERATED from ${schema.$id} — do not edit`);
  lines.push("#![allow(dead_code)]");
  lines.push("use serde::{Deserialize, Serialize};");
  lines.push("");

  const rustType = (v: { $ref?: string; type?: string; items?: unknown }): string => {
    if (v.$ref) return refName(v.$ref);
    switch (v.type) {
      case "string": return "String";
      case "integer": return "i64";
      case "number": return "f64";
      case "boolean": return "bool";
      case "array": return `Vec<${rustType((v.items ?? {}) as { type?: string })}>`;
      case "object": return "serde_json::Value";
      default: return "serde_json::Value";
    }
  };

  const emitObj = (title: string, obj: { required?: string[]; properties?: Record<string, { $ref?: string; type?: string; items?: unknown }> }) => {
    const req = obj.required ?? [];
    const p = obj.properties ?? {};
    lines.push("#[derive(Debug, Clone, Serialize, Deserialize)]");
    lines.push(`pub struct ${title} {`);
    for (const [key, val] of Object.entries(p)) {
      const opt = req.includes(key) ? "" : "Option<";
      const close = req.includes(key) ? "" : ">";
      const ty = rustType(val);
      const snake = key === key.toLowerCase() ? key : snakeCase(key);
      if (snake !== key) lines.push(`    #[serde(rename = "${key}")]`);
      lines.push(`    pub ${snake}: ${opt}${ty}${close},`);
    }
    lines.push("}");
    lines.push("");
  };

  if (schema.properties && Object.keys(schema.properties).length > 0) {
    emitObj(rootTitle, schema as never);
  }
  for (const [name, def] of Object.entries(defs)) {
    emitObj(name, def as never);
  }

  return lines.join("\n");
}

function emitGo(schema: { title?: string; $id: string; $defs?: Record<string, unknown>; properties?: Record<string, unknown>; required?: string[] }, pkg: string): string {
  const lines: string[] = [];
  const defs = schema.$defs ?? {};
  const rootTitle = schema.title ?? "Root";

  let needsTime = false;
  const scanForTime = (v: unknown): void => {
    if (!v || typeof v !== "object") return;
    const o = v as { type?: string; format?: string };
    if (o.type === "string" && o.format === "date-time") needsTime = true;
    for (const x of Object.values(o)) scanForTime(x);
  };
  scanForTime(schema);

  lines.push(`// Code generated from ${schema.$id}; DO NOT EDIT.`);
  lines.push(`package ${pkg}`);
  lines.push("");
  if (needsTime) {
    lines.push(`import "time"`);
    lines.push("");
  }

  const goType = (v: { $ref?: string; type?: string; items?: unknown; format?: string }): string => {
    if (v.$ref) return refName(v.$ref);
    switch (v.type) {
      case "string": return v.format === "date-time" ? "time.Time" : "string";
      case "integer": return "int64";
      case "number": return "float64";
      case "boolean": return "bool";
      case "array": return `[]${goType((v.items ?? {}) as { type?: string })}`;
      case "object": return "map[string]any";
      default: return "json.RawMessage";
    }
  };

  const emitObj = (title: string, obj: { required?: string[]; properties?: Record<string, { $ref?: string; type?: string; items?: unknown; format?: string }> }) => {
    const req = obj.required ?? [];
    const p = obj.properties ?? {};
    lines.push(`type ${title} struct {`);
    for (const [key, val] of Object.entries(p)) {
      const goName = toPascal(key);
      const ty = goType(val);
      const jsonTag = `${key}${req.includes(key) ? "" : ",omitempty"}`;
      const ptr = req.includes(key) || ["string", "int64", "float64", "bool"].includes(ty) || ty.startsWith("[]") || ty.startsWith("map") || ty === "json.RawMessage" ? "" : "*";
      lines.push(`\t${goName} ${ptr}${ty} \`json:"${jsonTag}"\``);
    }
    lines.push("}");
    lines.push("");
  };

  if (schema.properties && Object.keys(schema.properties).length > 0) {
    emitObj(rootTitle, schema as never);
  }
  for (const [name, def] of Object.entries(defs)) {
    emitObj(name, def as never);
  }

  return lines.join("\n");
}

async function main(): Promise<void> {
  rmSync(join(HERE, "..", "generated"), { recursive: true, force: true });
  mkdirSync(OUT_TS, { recursive: true });
  mkdirSync(OUT_RUST, { recursive: true });
  mkdirSync(OUT_GO, { recursive: true });

  const tsChunks: string[] = [];
  const rustChunks: string[] = [];

  for (const file of SCHEMAS) {
    const schema = JSON.parse(readFileSync(join(SRC, file), "utf8"));
    const ts = await compile(schema, schema.title ?? file, { bannerComment: "" });
    tsChunks.push(ts);
    rustChunks.push(emitRust(schema));
    const go = emitGo(schema, "schemas");
    writeFileSync(join(OUT_GO, file.replace(".schema.json", ".gen.go")), go);
  }

  writeFileSync(join(OUT_TS, "index.ts"), tsChunks.join("\n\n"));
  writeFileSync(join(OUT_RUST, "mod.rs"), rustChunks.join("\n\n"));

  for (const dir of [OUT_TS, OUT_RUST, OUT_GO]) {
    writeFileSync(
      join(dir, "CONTRACT.json"),
      JSON.stringify({ version: 1, schemas: SCHEMAS }, null, 2) + "\n",
    );
  }

  console.log(`codegen: ${SCHEMAS.length} schemas -> ts/rust/go`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
