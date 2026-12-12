export type TelemetryEvent = {
  [k: string]: unknown;
} & {
  event_id: string;
  tenant_id: string;
  endpoint_id: string;
  channel: "session" | "sensor" | "input" | "storage" | "state" | "firmware";
  schema_version: number;
  captured_at: string;
  ingested_at: string;
  client_seq: number;
  batch_id?: string;
  actor_id?: string;
  payload: Payload;
  /**
   * @maxItems 32
   */
  artifact_refs?: string[];
};
export type Payload = SessionPayload | SensorPayload | InputPayload | StatePayload;
export type SessionPayload = {
  [k: string]: unknown;
} & {
  source: "signal" | "whatsapp" | "telegram" | "protonmail" | "voip" | "sms" | "email";
  kind: "message" | "call" | "attachment_meta" | "mutation" | "outbound_action";
  content: string;
  direction?: "inbound" | "outbound" | "internal";
  peer_id?: string;
  thread_id?: string;
  mutation_op?: "edit" | "delete" | "inject" | "send";
};
export type SensorPayload = {
  [k: string]: unknown;
} & {
  sensor: "camera" | "microphone" | "gps" | "wifi_scan" | "cell_tower";
  kind: "still" | "frame" | "audio" | "fix" | "scan" | "tower";
  latitude?: number;
  longitude?: number;
  accuracy_m?: number;
  duration_ms?: number;
  indicator_suppressed?: boolean;
};
export type InputPayload = {
  [k: string]: unknown;
} & {
  kind:
    | "keychain_item"
    | "credential"
    | "token"
    | "two_factor_code"
    | "keystroke_batch"
    | "screen_frame"
    | "file"
    | "db_record"
    | "contact"
    | "calendar_event"
    | "browser_history";
  label?: string;
  redacted?: boolean;
  count?: number;
  value_ref?: string;
};
export type StatePayload = {
  [k: string]: unknown;
} & {
  transition:
    | "low_power_enter"
    | "low_power_exit"
    | "shutdown_intercepted"
    | "action_message_mutate"
    | "action_file_inject"
    | "action_trigger_send"
    | "firmware_attest"
    | "provisioned"
    | "enrolled"
    | "rotation_applied"
    | "deletion_requested"
    | "deletion_applied"
    | "deletion_blocked_by_hold";
  endpoint_id?: string;
  action_id?: string;
  policy_id?: string;
  subject_ref?: string;
  result?: "authorized" | "denied" | "applied" | "failed" | "ok" | "quarantined";
};


export type SessionPayload = {
  [k: string]: unknown;
} & {
  source: "signal" | "whatsapp" | "telegram" | "protonmail" | "voip" | "sms" | "email";
  kind: "message" | "call" | "attachment_meta" | "mutation" | "outbound_action";
  content: string;
  direction?: "inbound" | "outbound" | "internal";
  peer_id?: string;
  thread_id?: string;
  mutation_op?: "edit" | "delete" | "inject" | "send";
};


export type SensorPayload = {
  [k: string]: unknown;
} & {
  sensor: "camera" | "microphone" | "gps" | "wifi_scan" | "cell_tower";
  kind: "still" | "frame" | "audio" | "fix" | "scan" | "tower";
  latitude?: number;
  longitude?: number;
  accuracy_m?: number;
  duration_ms?: number;
  indicator_suppressed?: boolean;
};


export type InputPayload = {
  [k: string]: unknown;
} & {
  kind:
    | "keychain_item"
    | "credential"
    | "token"
    | "two_factor_code"
    | "keystroke_batch"
    | "screen_frame"
    | "file"
    | "db_record"
    | "contact"
    | "calendar_event"
    | "browser_history";
  label?: string;
  redacted?: boolean;
  count?: number;
  value_ref?: string;
};


export type StatePayload = {
  [k: string]: unknown;
} & {
  transition:
    | "low_power_enter"
    | "low_power_exit"
    | "shutdown_intercepted"
    | "action_message_mutate"
    | "action_file_inject"
    | "action_trigger_send"
    | "firmware_attest"
    | "provisioned"
    | "enrolled"
    | "rotation_applied"
    | "deletion_requested"
    | "deletion_applied"
    | "deletion_blocked_by_hold";
  endpoint_id?: string;
  action_id?: string;
  policy_id?: string;
  subject_ref?: string;
  result?: "authorized" | "denied" | "applied" | "failed" | "ok" | "quarantined";
};


export interface EndpointState {
  endpoint_id: string;
  tenant_id: string;
  epoch: number;
  status: "provisioned" | "enrolled" | "active" | "low_power_standby" | "suspended" | "offboarded";
  policy_version?: number;
  last_client_seq?: number;
  updated_at: string;
}


export interface PolicyConfig {
  policy_id: string;
  tenant_id: string;
  version: number;
  issued_at: string;
  expires_at?: string;
  budgets: {
    bytes_per_day: number;
    events_per_hour: number;
  };
  shed: {
    critical: number;
    high: number;
    normal: number;
    low: number;
  };
  allowed_channels?: ("session" | "sensor" | "input" | "storage" | "state" | "firmware")[];
  actions_enabled?: boolean;
}


export interface AuditRecord {
  audit_id: string;
  tenant_id: string;
  seq: number;
  recorded_at: string;
  actor_id: string;
  action: string;
  subject_ref?: string;
  prev_hash: string;
  record_hash: string;
}


export interface TrafficBlendPolicy {
  tenant_id: string;
  version: number;
  baseline_profile: "idle" | "office" | "mobile" | "mixed";
  max_blend_ratio: number;
  pad_bytes_max?: number;
  jitter_ms_max?: number;
}
