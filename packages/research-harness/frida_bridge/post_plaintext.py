#!/usr/bin/env python3
"""Post encrypted plaintext into the research agent lab bridge."""

from __future__ import annotations

import argparse
import base64
import hashlib
import os
import subprocess
import sys

from cryptography.hazmat.primitives.ciphers.aead import AESGCM


def derive_key(secret: str) -> bytes:
    return hashlib.sha256(f"myapp-lab-bridge-v1|{secret}".encode()).digest()


def encrypt(secret: str, plaintext: bytes) -> str:
    key = derive_key(secret)
    nonce = os.urandom(12)
    ct = AESGCM(key).encrypt(nonce, plaintext, None)
    packed = nonce + ct
    return "v1." + base64.urlsafe_b64encode(packed).decode().rstrip("=")


def mac(secret: str, data: bytes) -> str:
    import hmac

    key = derive_key(secret)
    digest = hmac.new(key, data, hashlib.sha256).digest()
    return base64.urlsafe_b64encode(digest).decode().rstrip("=")


def main() -> int:
    ap = argparse.ArgumentParser(description="Post lab plaintext (encrypted) to agent bridge")
    ap.add_argument("--source", required=True)
    ap.add_argument("--text")
    ap.add_argument("--file")
    ap.add_argument("--secret", default=os.environ.get("LAB_BRIDGE_SECRET", ""))
    ap.add_argument("--serial")
    ap.add_argument("--plain", action="store_true", help="legacy plaintext (needs LAB_BRIDGE_ALLOW_PLAIN=1)")
    args = ap.parse_args()

    if args.file:
        data = open(args.file, "rb").read()
    elif args.text is not None:
        data = args.text.encode()
    else:
        print("need --text or --file", file=sys.stderr)
        return 2

    cmd = ["adb"]
    if args.serial:
        cmd += ["-s", args.serial]
    cmd += ["shell", "content", "insert", "--uri", "content://com.myapp.agent.lab.injection/plaintext"]

    if args.plain:
        cmd += ["--bind", f"source:s:{args.source}", "--bind", f"payload:s:{data.decode('utf-8', 'replace')}"]
    else:
        if not args.secret:
            print("LAB_BRIDGE_SECRET required for encrypted post", file=sys.stderr)
            return 2
        token = encrypt(args.secret, data)
        # pad base64 for Android decoder if needed — agent accepts URL_SAFE NO_WRAP
        m = mac(args.secret, f"{args.source}|{token}".encode())
        cmd += [
            "--bind",
            f"source:s:{args.source}",
            "--bind",
            f"enc_payload:s:{token}",
            "--bind",
            f"mac:s:{m}",
        ]

    print(" ".join(cmd))
    return subprocess.call(cmd)


if __name__ == "__main__":
    raise SystemExit(main())
