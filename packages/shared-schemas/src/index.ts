import { readFileSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import Ajv2020, { type ValidateFunction } from "ajv/dist/2020.js";
import addFormats from "ajv-formats";

const HERE = dirname(fileURLToPath(import.meta.url));

export const SCHEMA_FILES = {
  telemetryEvent: "telemetry-event.schema.json",
  payloadSession: "payload-session.schema.json",
  payloadSensor: "payload-sensor.schema.json",
  payloadInput: "payload-input.schema.json",
  payloadState: "payload-state.schema.json",
  endpointState: "endpoint-state.schema.json",
  policyConfig: "policy-config.schema.json",
  auditRecord: "audit-record.schema.json",
  trafficBlend: "traffic-blend.schema.json",
} as const;

export type SchemaName = keyof typeof SCHEMA_FILES;

export function loadSchemas(): Record<SchemaName, object> {
  const out = {} as Record<SchemaName, object>;
  for (const [name, file] of Object.entries(SCHEMA_FILES)) {
    out[name as SchemaName] = JSON.parse(readFileSync(join(HERE, file), "utf8"));
  }
  return out;
}

let _validators: Record<SchemaName, ValidateFunction> | null = null;

export function getValidators(): Record<SchemaName, ValidateFunction> {
  if (_validators) return _validators;
  const ajv = new Ajv2020({ allErrors: true, strict: true });
  addFormats(ajv);
  const schemas = loadSchemas();
  for (const [, schema] of Object.entries(schemas)) {
    ajv.addSchema(schema);
  }
  _validators = {} as Record<SchemaName, ValidateFunction>;
  for (const [name, schema] of Object.entries(schemas)) {
    const id = (schema as { $id?: string }).$id;
    if (!id) throw new Error(`schema ${name} missing $id`);
    const v = ajv.getSchema(id);
    if (!v) throw new Error(`validator missing for ${name}`);
    _validators[name as SchemaName] = v;
  }
  return _validators;
}

export function validate(name: SchemaName, value: unknown): { ok: boolean; errors?: string[] } {
  const v = getValidators()[name];
  const ok = v(value);
  return ok ? { ok } : { ok, errors: (v.errors ?? []).map((e) => `${e.instancePath} ${e.message}`) };
}
