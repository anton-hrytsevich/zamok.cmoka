#!/usr/bin/env python3
"""Stdlib-only release client for zamok release sockets.

Caller duties: pipe stdout, do not log. Clear the secret
in the caller after use (Python can't guarantee erasure).

Usage:
    python client.py /run/zamok/release/my-tool/release.sock secret-id
"""

import json
import os
import socket
import struct
import sys


def _recv_exact(conn: socket.socket, n: int) -> bytes:
    buf = b""
    while len(buf) < n:
        chunk = conn.recv(n - len(buf))
        if not chunk:
            raise ConnectionError("connection closed")
        buf += chunk
    return buf


def read_frame(conn: socket.socket) -> bytes:
    header = _recv_exact(conn, 4)
    size = struct.unpack("!I", header)[0]
    if size > 65536:
        raise ValueError(f"frame too large: {size}")
    return _recv_exact(conn, size)


def main() -> None:
    if len(sys.argv) != 3:
        print("usage: client.py <socket_path> <secret_id>", file=sys.stderr)
        sys.exit(1)

    sock_path = sys.argv[1]
    secret_id = sys.argv[2]

    req = json.dumps({
        "request_id": f"cli-{os.urandom(4).hex()}",
        "operation": "secret.release",
        "parameters": {"secret_id": secret_id},
    })

    payload = req.encode("utf-8")
    frame = struct.pack("!I", len(payload)) + payload

    conn = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    conn.connect(sock_path)
    conn.sendall(frame)

    raw = read_frame(conn)
    conn.close()

    resp = json.loads(raw)
    if resp.get("result") != "accepted":
        detail = resp.get("error_detail", "unknown")
        print(f"error: {detail}", file=sys.stderr)
        sys.exit(1)

    # TODO(phase1): add --quiet flag to suppress stdout;
    # pipe to file or consumer instead.
    print(resp["value"])


if __name__ == "__main__":
    main()