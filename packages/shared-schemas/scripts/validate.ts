import { readFileSync, writeFileSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { loadSchemas, validate } from "../src/index.js";

const HERE = dirname(fileURLToPath(import.meta.url));
const FIXTURES = join(HERE, "..", "..", "..", "tests", "fixtures");
const SNAPSHOT = join(HERE, "..", "required-snapshot.json");

type Fail = { file: string; errors: string[] };

function readJSON(p: string): unknown {
  return JSON.parse(readFileSync(p, "utf8"));
}

function main(): void {
  const fails: Fail[] = [];

  // 1. Every schema compiles (loadSchemas throws on unresolved $ref).
  let schemas: Record<string, object>;
  try {
    schemas = loadSchemas() as unknown as Record<string, object>;
  } catch (e) {
    console.error(`FAIL schema compile: ${(e as Error).message}`);
    process.exit(1);
  }

  // 2. Required-field monotonicity: compare current to committed snapshot.
  const current: Record<string, string[]> = {};
  for (const [name, schema] of Object.entries(schemas)) {
    const req = (schema as { required?: unknown }).required;
    current[name] = Array.isArray(req) ? [...(req as string[])].sort() : [];
  }

  if (existsSync(SNAPSHOT)) {
    const prior = readJSON(SNAPSHOT) as Record<string, string[]>;
    for (const [name, reqs] of Object.entries(prior)) {
      const now = new Set(current[name] ?? []);
      for (const r of reqs) {
        if (!now.has(r)) {
          fails.push({
            file: SNAPSHOT,
            errors: [`${name}: required field "${r}" was removed`],
          });
        }
      }
    }
  } else {
    writeFileSync(SNAPSHOT, JSON.stringify(current, null, 2) + "\n");
    console.log(`wrote snapshot: ${SNAPSHOT}`);
  }

  // 3. Sample fixtures validate.
  const samples: Array<[string, string]> = [
    ["telemetryEvent", "telemetry-event.sample.json"],
  ];
  for (const [schemaName, fixture] of samples) {
    const path = join(FIXTURES, fixture);
    if (!existsSync(path)) continue;
    const value = readJSON(path);
    const res = validate(schemaName as never, value);
    if (!res.ok) {
      fails.push({ file: fixture, errors: res.errors ?? [] });
    }
  }

  if (fails.length) {
    for (const f of fails) {
      console.error(`FAIL ${f.file}`);
      for (const e of f.errors) console.error(`  ${e}`);
    }
    process.exit(1);
  }
  console.log("schema validation: OK");
}

main();
