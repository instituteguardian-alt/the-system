#!/usr/bin/env python3
"""Phase 9 — Tasking protocol catalog. Tasks issued only via audited Layer 6 control surface."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class TaskType:
    capability_id: str
    version: str
    task_type: str
    name: str
    payload_schema: str
    result_schema: str
    default_timeout_ms: int
    priority_default: int
    preconditions: List[str]
    failure_taxonomy: List[str]
    detection_surface: str
    control_surface: str = "togglable"
    category: str = "transport"
    telemetry: List[str] = field(
        default_factory=lambda: ["c2.task.queued", "c2.task.started", "c2.task.completed", "c2.task.failed"]
    )
    health_signal: str = "c2.task.health"


TASK_TYPES: List[TaskType] = [
    TaskType("task.shell.v1", "1.0.0", "shell", "shell_command",
             "shell_request", "shell_result", 30_000, 50,
             ["session_active"], ["timeout", "denied", "crashed"], "high"),
    TaskType("task.file_download.v1", "1.0.0", "file_download", "file_download",
             "file_download_request", "file_chunk_stream", 300_000, 40,
             ["session_active"], ["not_found", "too_large", "io_error"], "medium"),
    TaskType("task.file_upload.v1", "1.0.0", "file_upload", "file_upload",
             "file_upload_request", "file_upload_result", 300_000, 40,
             ["session_active"], ["io_error", "no_space", "denied"], "medium"),
    TaskType("task.screenshot.v1", "1.0.0", "screenshot", "screenshot",
             "screenshot_request", "image_blob", 15_000, 30,
             ["session_active", "display_available"], ["no_display", "encode_fail"], "high"),
    TaskType("task.live_audio.v1", "1.0.0", "live_audio", "live_audio",
             "audio_request", "audio_stream", 60_000, 30,
             ["session_active", "mic_permission"], ["permission", "mic_busy", "budget"], "high"),
    TaskType("task.screen_record.v1", "1.0.0", "screen_record", "screen_record",
             "screen_record_request", "video_stream", 120_000, 20,
             ["session_active", "media_projection"], ["denied", "encode_fail"], "high"),
    TaskType("task.proc_list.v1", "1.0.0", "process_list", "process_system_info",
             "inventory_request", "inventory_result", 10_000, 60,
             ["session_active"], ["denied"], "low"),
    TaskType("task.control.v1", "1.0.0", "task_control", "task_control",
             "control_request", "control_result", 5_000, 80,
             ["session_active"], ["not_found", "invalid_state"], "low"),
    TaskType("task.implant_control.v1", "1.0.0", "implant_control", "implant_control",
             "implant_control_request", "implant_control_result", 10_000, 90,
             ["session_active"], ["invalid_param", "restart_failed"], "medium"),
]


def export() -> Dict[str, Any]:
    return {"count": len(TASK_TYPES), "task_types": [asdict(t) for t in TASK_TYPES]}


def main() -> None:
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()
