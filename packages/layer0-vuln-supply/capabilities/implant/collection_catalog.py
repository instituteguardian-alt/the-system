#!/usr/bin/env python3
"""
Phase 8 — Collection framework catalog

Every collector: data class, access method, size/rate budget, output schema,
telemetry emission, collection health signal.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class CollectorCapability:
    capability_id: str
    version: str
    data_class: str
    name: str
    access_method: str
    budget_bytes_per_cycle: int
    budget_rate_per_hour: int
    output_schema: str
    preconditions: List[str]
    failure_taxonomy: List[str]
    detection_surface: str
    health_signal: str = "collection.health"
    control_surface: str = "togglable"
    category: str = "collection"
    telemetry: List[str] = field(
        default_factory=lambda: ["collection.attempt", "collection.outcome", "collection.bytes"]
    )


COLLECTORS: List[CollectorCapability] = [
    CollectorCapability(
        capability_id="collect.sms.v1", version="1.0.0", data_class="communications",
        name="sms_mms", access_method="content_provider",
        budget_bytes_per_cycle=256_000, budget_rate_per_hour=4,
        output_schema="sms_message[]", preconditions=["read_sms_permission"],
        failure_taxonomy=["permission_revoked", "provider_changed", "empty"],
        detection_surface="medium",
    ),
    CollectorCapability(
        capability_id="collect.call_log.v1", version="1.0.0", data_class="communications",
        name="call_logs", access_method="content_provider",
        budget_bytes_per_cycle=64_000, budget_rate_per_hour=4,
        output_schema="call_record[]", preconditions=["read_call_log"],
        failure_taxonomy=["permission_revoked", "empty"],
        detection_surface="medium",
    ),
    CollectorCapability(
        capability_id="collect.contacts.v1", version="1.0.0", data_class="communications",
        name="contacts", access_method="content_provider",
        budget_bytes_per_cycle=512_000, budget_rate_per_hour=2,
        output_schema="contact[]", preconditions=["read_contacts"],
        failure_taxonomy=["permission_revoked", "empty"],
        detection_surface="low",
    ),
    CollectorCapability(
        capability_id="collect.location.v1", version="1.0.0", data_class="location",
        name="location_fusion", access_method="location_apis_cell_wifi",
        budget_bytes_per_cycle=4_096, budget_rate_per_hour=60,
        output_schema="location_fix", preconditions=["location_permission"],
        failure_taxonomy=["permission_revoked", "provider_disabled", "timeout"],
        detection_surface="high",
    ),
    CollectorCapability(
        capability_id="collect.audio.v1", version="1.0.0", data_class="audio",
        name="mic_capture", access_method="audio_record",
        budget_bytes_per_cycle=1_024_000, budget_rate_per_hour=6,
        output_schema="audio_chunk", preconditions=["record_audio", "bounded_duration"],
        failure_taxonomy=["permission_revoked", "mic_in_use", "budget_exceeded"],
        detection_surface="high",
    ),
    CollectorCapability(
        capability_id="collect.keylog.v1", version="1.0.0", data_class="input",
        name="keystroke_capture", access_method="ime_or_accessibility",
        budget_bytes_per_cycle=32_000, budget_rate_per_hour=120,
        output_schema="key_event[]", preconditions=["accessibility_or_ime"],
        failure_taxonomy=["service_disabled", "ime_replaced"],
        detection_surface="high",
    ),
    CollectorCapability(
        capability_id="collect.clipboard.v1", version="1.0.0", data_class="input",
        name="clipboard", access_method="clipboard_manager",
        budget_bytes_per_cycle=16_000, budget_rate_per_hour=30,
        output_schema="clipboard_item", preconditions=[],
        failure_taxonomy=["empty", "restricted_api"],
        detection_surface="medium",
    ),
    CollectorCapability(
        capability_id="collect.apps.v1", version="1.0.0", data_class="applications",
        name="installed_apps", access_method="package_manager",
        budget_bytes_per_cycle=128_000, budget_rate_per_hour=1,
        output_schema="app_inventory[]", preconditions=[],
        failure_taxonomy=["query_blocked"],
        detection_surface="low",
    ),
    CollectorCapability(
        capability_id="collect.browser.v1", version="1.0.0", data_class="browser",
        name="browser_data", access_method="app_database_read",
        budget_bytes_per_cycle=1_024_000, budget_rate_per_hour=2,
        output_schema="browser_bundle", preconditions=["storage_access"],
        failure_taxonomy=["db_locked", "encryption", "not_present"],
        detection_surface="medium",
    ),
    CollectorCapability(
        capability_id="collect.creds.v1", version="1.0.0", data_class="credentials",
        name="credential_harvest", access_method="keychain_wifi_app_tokens",
        budget_bytes_per_cycle=256_000, budget_rate_per_hour=2,
        output_schema="credential_bundle", preconditions=["elevated_or_exportable"],
        failure_taxonomy=["keychain_locked", "permission", "empty"],
        detection_surface="high",
    ),
    CollectorCapability(
        capability_id="collect.device_state.v1", version="1.0.0", data_class="device_state",
        name="device_state", access_method="system_properties_accounts",
        budget_bytes_per_cycle=32_000, budget_rate_per_hour=2,
        output_schema="device_state", preconditions=[],
        failure_taxonomy=["restricted_props"],
        detection_surface="low",
    ),
]


def export() -> Dict[str, Any]:
    by_class: Dict[str, List[Any]] = {}
    for c in COLLECTORS:
        by_class.setdefault(c.data_class, []).append(asdict(c))
    return {"count": len(COLLECTORS), "by_class": by_class, "collectors": [asdict(c) for c in COLLECTORS]}


def main() -> None:
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()
