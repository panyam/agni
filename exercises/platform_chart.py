"""Checks for the platform-chart exercise (agni issue 2379), beside platform_chart.sh. It reuses
multi_replica.py's Server for the API calls."""

import argparse
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from multi_replica import CallError, Server  # noqa: E402


def open_board(srv, name, snapshot_id):
    """Opens a design's board as the viewer does: its snapshot with the board read, the board's
    catalog, then its layers, which a serve pod answers from parts alone. A NOT_FOUND on the layers
    asks for the catalog once more, as the viewer does."""
    key = srv.call("DesignService/GetDesign", {"name": name}).get("routingKey", "")
    snap = srv.call("SnapshotService/Ingest", {"snapshot": {"design": name}, "snapshotId": snapshot_id, "readBoard": True}, key)["name"]
    for attempt in range(2):
        cat = srv.call("DesignViewService/GetBoardCatalog", {"snapshot": snap}, key)
        try:
            srv.call("DesignViewService/GetBoardLayers", {"geometryKey": cat["geometryKey"],
                                                          "layers": [l["name"] for l in cat.get("boardLayers", [])]}, key)
            return
        except CallError as e:
            if e.code != 404 or attempt == 1:
                raise


def cmd_loop(a):
    """Opens a.id's board until a.stop exists, then for a.settle more seconds, and writes the count
    of each answer to a.result: ok, failed_precondition (a serve pod with no parts for the board)
    and other. last is the final answer, so a board that never comes back shows."""
    srv = Server(a.base, a.token, a.ca)
    counts = {"ok": 0, "failed_precondition": 0, "other": 0, "last": "", "first_error": ""}
    stopped = None
    while True:
        if stopped is None and os.path.exists(a.stop):
            stopped = time.time()
        if stopped is not None and time.time() - stopped > a.settle:
            break
        try:
            open_board(srv, f"designs/{a.id}", "platform-loop")
            counts["ok"] += 1
            counts["last"] = "ok"
        except CallError as e:
            which = "failed_precondition" if "failed_precondition" in str(e).lower() else "other"
            counts[which] += 1
            counts["last"] = which
            counts["first_error"] = counts["first_error"] or str(e)[:300]
        except OSError as e:
            counts["other"] += 1
            counts["last"] = "other"
            counts["first_error"] = counts["first_error"] or str(e)[:300]
        time.sleep(a.every)
    with open(a.result, "w") as f:
        json.dump(counts, f)


def frames(base, timeout):
    """Yields (kind, body) for each frame of the tap at base, for up to timeout seconds."""
    deadline = time.time() + timeout
    with urllib.request.urlopen(base.rstrip("/") + "/otel/tap", timeout=timeout) as r:
        while time.time() < deadline:
            head = r.read(5)
            if len(head) < 5:
                return
            yield head[:1], r.read(int.from_bytes(head[1:], "big"))


def cmd_tap_roles(a):
    """Reads the hub's tap until each pod in a.pods (name=role) has named itself, and carried
    agni.role with its role, in one metrics frame, or a.timeout seconds pass. It prints what each
    pod lacked. A pod's name and role sit in its resource attributes as plain bytes."""
    want = dict(p.removeprefix("pod/").split("=", 1) for p in a.pods)
    named, roled = set(), set()
    try:
        for kind, body in frames(a.base, a.timeout):
            if kind != b"m":
                continue
            for pod, role in want.items():
                if pod.encode() in body:
                    named.add(pod)
                    if b"agni.role" in body and role.encode() in body:
                        roled.add(pod)
            if roled == set(want):
                break
    except OSError as e:
        print(f"the tap at {a.base} failed: {e}", file=sys.stderr)
        sys.exit(1)
    missing = [f"{p} ({'no agni.role' if p in named else 'not named'})" for p in sorted(want) if p not in roled]
    if missing:
        print(f"after {a.timeout}s these pods lacked their name or role in the tap: {', '.join(missing)}", file=sys.stderr)
        sys.exit(1)
    print(f"each of {len(want)} pods named itself and its role: " + ", ".join(f"{p}={r}" for p, r in sorted(want.items())))


def cmd_split_open(a):
    """Opens a.id's board as a route with no design affinity could send it: the catalog from the
    serve pod at a.first, the layers and keys from the one at a.second (agni issue 2382)."""
    first, second = Server(a.first, a.token), Server(a.second, a.token)
    name = f"designs/{a.id}"
    key = first.call("DesignService/GetDesign", {"name": name}).get("routingKey", "")
    snap = first.call("SnapshotService/Ingest", {"snapshot": {"design": name}, "snapshotId": "split", "readBoard": True}, key)["name"]
    cat = first.call("DesignViewService/GetBoardCatalog", {"snapshot": snap}, key)
    layers = [l["name"] for l in cat.get("boardLayers", [])][:2]
    try:
        second.call("DesignViewService/GetBoardLayers", {"geometryKey": cat["geometryKey"], "layers": layers})
        second.call("DesignViewService/GetBoardKeys", {"keysKey": cat["keysKey"], "layers": layers})
    except CallError as e:
        print(f"the second serve pod: {e}", file=sys.stderr)
        sys.exit(1)
    print(f"{name}'s catalog came from one serve pod, and its layers and keys from the other")


def cmd_file_link(a):
    """Opens a stored design's entry file by its bare link, /mounts/<mount>/<path>/view, as the home
    page once linked it. The server has to redirect it to name the design, and the design read by
    name has to answer its summary on a serve pod rather than FAILED_PRECONDITION (agni issue 2385)."""
    srv = Server(a.base, a.token, a.ca)
    name = f"designs/{a.id}"
    entry = srv.call("DesignService/GetDesign", {"name": name}).get("entryUri", "")
    if not entry.startswith("mount://"):
        print(f"{name} has no entry file: {entry!r}", file=sys.stderr)
        sys.exit(1)
    mount, _, path = entry.removeprefix("mount://").partition("/")
    link = f"/mounts/{mount}/" + urllib.parse.quote(path) + "/view"

    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            return None

    opener = urllib.request.build_opener(NoRedirect, urllib.request.HTTPSHandler(context=srv.ctx))
    req = urllib.request.Request(srv.base + link, headers={"Authorization": f"Bearer {srv.token}"} if srv.token else {})
    try:
        r = opener.open(req, timeout=30)
        where, code = "", r.status
    except urllib.error.HTTPError as e:
        where, code = e.headers.get("Location", ""), e.code
    if code != 302 or f"design={urllib.parse.quote(name, safe='')}" not in where:
        print(f"{link} answered {code} to {where!r}; want a redirect naming {name}", file=sys.stderr)
        sys.exit(1)
    snap = srv.call("SnapshotService/Ingest", {"snapshot": {"design": name}, "snapshotId": "file-link"})["name"]
    try:
        srv.call("DesignViewService/GetSummary", {"snapshot": snap})
    except CallError as e:
        print(f"{name} by name on a serve pod: {e}", file=sys.stderr)
        sys.exit(1)
    print(f"{link} names {name}, which answers its summary from a serve pod")


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(required=True)

    s = sub.add_parser("loop")
    s.add_argument("--base", required=True)
    s.add_argument("--token")
    s.add_argument("--ca")
    s.add_argument("--id", required=True)
    s.add_argument("--stop", required=True)
    s.add_argument("--result", required=True)
    s.add_argument("--settle", type=float, default=120)
    s.add_argument("--every", type=float, default=1)
    s.set_defaults(run=cmd_loop)

    s = sub.add_parser("split-open")
    s.add_argument("--first", required=True)
    s.add_argument("--second", required=True)
    s.add_argument("--token")
    s.add_argument("--id", required=True)
    s.set_defaults(run=cmd_split_open)

    s = sub.add_parser("file-link")
    s.add_argument("--base", required=True)
    s.add_argument("--token")
    s.add_argument("--ca")
    s.add_argument("--id", required=True)
    s.set_defaults(run=cmd_file_link)

    s = sub.add_parser("tap-roles")
    s.add_argument("--base", required=True)
    s.add_argument("--timeout", type=float, default=60)
    s.add_argument("pods", nargs="+")
    s.set_defaults(run=cmd_tap_roles)

    a = p.parse_args()
    a.run(a)


if __name__ == "__main__":
    main()
