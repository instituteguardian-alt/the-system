#!/usr/bin/env python3
"""Phase 9 — Payload framing & envelope (versioned, channel-agnostic)."""

from __future__ import annotations

import json
import hashlib
import base64
from dataclasses import dataclass, asdict
from typing import Any, Dict


FRAME_VERSION = 1


@dataclass
class Frame:
    version: int
    msg_type: str  # task | result | exfil_chunk | health
    session_id: str
    seq: int
    payload_b64: str
    checksum: str


def encode(msg_type: str, session_id: str, seq: int, payload: bytes) -> Dict[str, Any]:
    b64 = base64.b64encode(payload).decode("ascii")
    checksum = hashlib.sha256(payload).hexdigest()[:16]
    frame = Frame(FRAME_VERSION, msg_type, session_id, seq, b64, checksum)
    return asdict(frame)


def decode(frame: Dict[str, Any]) -> bytes:
    if frame.get("version") != FRAME_VERSION:
        raise ValueError("unsupported_frame_version")
    raw = base64.b64decode(frame["payload_b64"])
    expect = hashlib.sha256(raw).hexdigest()[:16]
    if expect != frame.get("checksum"):
        raise ValueError("checksum_mismatch")
    return raw


def main() -> None:
    f = encode("exfil_chunk", "sess-1", 1, b"hello")
    assert decode(f) == b"hello"
    print(json.dumps(f, indent=2))


if __name__ == "__main__":
    main()
