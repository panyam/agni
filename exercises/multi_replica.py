"""The multi-replica exercise's checks (agni issue 2124), run by exercises/multi_replica.sh.

Each subcommand prints PASS lines on stdout and its reasons for failing on stderr, and exits 1 when
a check fails. A design's requests go over Connect's JSON form, as the viewer sends them, with the
design's routing key in X-Agni-Design when the server issued one (agni issue 1827).
"""

import argparse
import json
import re
import ssl
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

ROUTING_HEADER = "X-Agni-Design"


def mib(n):
    return f"{n / 2**20:.0f} MiB"


class CallError(Exception):
    """A call the server answered with an error, carrying its procedure, status and answer."""

    def __init__(self, proc, code, text):
        super().__init__(f"{proc} answered {code}: {text}")
        self.code = code
        self.text = text


class Server:
    """A server at base, called with a bearer token and a CA file when given."""

    def __init__(self, base, token=None, ca=None):
        self.base = base.rstrip("/")
        self.token = token
        self.ctx = None
        if ca:
            # The exercise's throwaway CA has none of the extensions Python's strict check wants,
            # which curl and Go don't ask for.
            self.ctx = ssl.create_default_context(cafile=ca)
            self.ctx.verify_flags &= ~ssl.VERIFY_X509_STRICT

    def call(self, proc, body, key=None, timeout=600):
        headers = {"Content-Type": "application/json"}
        if self.token:
            headers["Authorization"] = f"Bearer {self.token}"
        if key:
            headers[ROUTING_HEADER] = key
        req = urllib.request.Request(f"{self.base}/agni.v1.webapi.{proc}", json.dumps(body).encode(), headers)
        try:
            with urllib.request.urlopen(req, timeout=timeout, context=self.ctx) as r:
                return json.load(r)
        except urllib.error.HTTPError as e:
            raise CallError(proc, e.code, e.read().decode(errors="replace").strip()) from None

    def get(self, path, timeout=60):
        headers = {"Authorization": f"Bearer {self.token}"} if self.token else {}
        req = urllib.request.Request(f"{self.base}{path}", headers=headers)
        with urllib.request.urlopen(req, timeout=timeout, context=self.ctx) as r:
            return r.read().decode()

    def wait(self):
        for _ in range(200):
            try:
                urllib.request.urlopen(f"{self.base}/healthz", timeout=1, context=self.ctx)
                return
            except Exception:
                time.sleep(0.1)
        print(f"{self.base} didn't answer /healthz within 20s", file=sys.stderr)
        sys.exit(1)


def walk(srv, snapshot, snapshot_id="exercise", key=None):
    """Opens a design as the viewer does: its sheets, its board's layers and its checks. It returns
    the snapshot's name and its routing key."""
    ing = srv.call("SnapshotService/Ingest", {"snapshot": snapshot, "snapshotId": snapshot_id}, key)
    snap = ing["name"]
    sheets = srv.call("DesignViewService/GetSummary", {"snapshot": snap}, key).get("sheets", [])
    for sh in sheets:
        if sh["id"] != "board":
            srv.call("DesignViewService/GetSheet", {"snapshot": snap, "sheet": sh["id"]}, key)
    if any(sh["id"] == "board" for sh in sheets):
        srv.call("SnapshotService/Ingest", {"snapshot": snapshot, "snapshotId": snapshot_id, "readBoard": True}, key)
        # A cache may drop the board between the two calls, and the viewer then asks for the catalog
        # again, as the NOT_FOUND says.
        for attempt in range(2):
            cat = srv.call("DesignViewService/GetBoardCatalog", {"snapshot": snap}, key)
            try:
                srv.call("DesignViewService/GetBoardLayers", {"geometryKey": cat["geometryKey"],
                                                              "layers": [l["name"] for l in cat.get("boardLayers", [])]}, key)
                break
            except CallError as e:
                if e.code != 404 or attempt == 1:
                    raise
    srv.call("CheckService/CheckDesign", {"snapshot": snap}, key)
    return snap, ing.get("routingKey", "")


def one_viewer(profile):
    """The profile's "one viewer holds": the live heap after every rule ran."""
    p = json.load(open(profile))["profile"]
    return {s["step"]: s for s in p["steps"]}["run every rule"]["live_bytes"]


def restored_viewer(profile):
    """What one viewer holds on a server that restored the design from an answers store, or None
    when the profile ran no restored run."""
    p = json.load(open(profile))["profile"]
    runs = [v for v in p.get("viewers", []) if v["warmth"] == "restored"]
    return runs[0]["live_bytes"] if runs else None


def lines(path):
    """The diagnostics lines in a file or a pod's log, skipping anything else."""
    out = []
    for l in open(path):
        l = l.strip()
        if l.startswith("{"):
            try:
                out.append(json.loads(l))
            except ValueError:
                pass
    return out


def within(held, want, name, what):
    if abs(held - want) > 0.2 * want:
        print(f"{name}: {what} holds {mib(held)} above idle, against the profile's {mib(want)}", file=sys.stderr)
        return False
    print(f"PASS: {name}: {what} holds {mib(held)} above idle, against the profile's {mib(want)}")
    return True


def cmd_local(a):
    """One server walks one design, and its live heap above idle matches the profile."""
    srv = Server(a.base)
    srv.wait()
    walk(srv, {"uri": a.uri})
    time.sleep(2.5)
    ls = lines(a.diag)
    last = [l for l in ls if l["kind"] == "interval"][-1]
    designs = [l for l in ls if l["kind"] == "design"]
    if not designs:
        print(f"{a.name}: the server wrote no design line", file=sys.stderr)
        sys.exit(1)
    held = last["live_bytes"] - last["idle_live_bytes"]
    if not within(held, one_viewer(a.profile), a.name, "the server"):
        sys.exit(1)
    print(f"  {len(designs)} design lines, the design's kept reads {mib(max(d['held_bytes'] for d in designs))}")


def cmd_open(a):
    """Opens a stored design through the router: its full walk once with its routing key, then
    a.opens - 1 more ingests and summaries, as more viewers would. It prints the design's key."""
    srv = Server(a.base, a.token, a.ca)
    name = f"designs/{a.id}"
    key = srv.call("DesignService/GetDesign", {"name": name}).get("routingKey", "")
    if not key:
        print(f"{name}: GetDesign issued no routing key", file=sys.stderr)
        sys.exit(1)
    snap, ingested = walk(srv, {"design": name}, a.snapshot_id, key)
    if ingested != key:
        print(f"{name}: Ingest issued routing key {ingested!r}, GetDesign {key!r}", file=sys.stderr)
        sys.exit(1)
    for _ in range(a.opens - 1):
        srv.call("SnapshotService/Ingest", {"snapshot": {"design": name}, "snapshotId": a.snapshot_id}, key)
        srv.call("DesignViewService/GetSummary", {"snapshot": snap}, key)
    page = srv.get(f"/designs/{a.id}/view")
    if f'data-design-key="{key}"' not in page:
        print(f"{name}: the viewer page doesn't carry data-design-key=\"{key}\"", file=sys.stderr)
        sys.exit(1)
    print(key)


def pod_designs(logs):
    """Maps each pod to the design numbers its diagnostics lines name."""
    out = {}
    for pod, path in (l.split("=", 1) for l in logs):
        out[pod] = {str(l["design"]) for l in lines(path) if l.get("kind") == "design"}
    return out


def no_stray_lines(pods, keys):
    """Reports each pod's design lines numbered by no design's routing key, and returns whether there
    were none."""
    ok = True
    known = set(keys.values())
    for pod, ds in sorted(pods.items()):
        stray = sorted(ds - known)
        if stray:
            print(f"{pod} wrote design lines numbered {stray}, which no design's routing key is", file=sys.stderr)
            ok = False
    return ok


def cmd_spread(a):
    """Each design's lines are on exactly one pod, and every line is numbered by a design's routing
    key, so a router and the lines name a design alike (agni issue 2155)."""
    keys = json.load(open(a.keys))
    pods = pod_designs(a.logs)
    ok = no_stray_lines(pods, keys)
    for name, key in keys.items():
        on = sorted(p for p, ds in pods.items() if key in ds)
        if len(on) != 1:
            print(f"{name}: diagnostics lines on {len(on)} pods {on}, want 1", file=sys.stderr)
            ok = False
        else:
            print(f"PASS: {name}'s requests all reached {on[0]}")
    if len(keys) == 0:
        print("no designs to look for", file=sys.stderr)
        ok = False
    sys.exit(0 if ok else 1)


def cmd_holder(a):
    """Prints the pod whose lines name the design key a.key."""
    on = [p for p, ds in pod_designs(a.logs).items() if a.key in ds]
    if len(on) != 1:
        print(f"the design is on {len(on)} pods {on}, want 1", file=sys.stderr)
        sys.exit(1)
    print(on[0])


def cmd_recover(a):
    """After its pod is deleted, a design opens again on another, as the viewer does: a call on its
    old snapshot, then a fresh ingest when that answers NOT_FOUND. It times the recovery from a.since."""
    srv = Server(a.base, a.token, a.ca)
    name = f"designs/{a.id}"
    deadline = a.since + a.limit * 3
    errors = []
    while time.time() < deadline:
        try:
            try:
                srv.call("DesignViewService/GetSummary", {"snapshot": a.snapshot}, a.key, timeout=120)
            except CallError as e:
                if e.code != 404:
                    raise
                srv.call("SnapshotService/Ingest", {"snapshot": {"design": name}, "snapshotId": a.snapshot_id}, a.key, timeout=120)
                srv.call("DesignViewService/GetSummary", {"snapshot": a.snapshot}, a.key, timeout=120)
            took = time.time() - a.since
            if took > a.limit:
                print(f"{name} reopened {took:.1f}s after its pod was deleted, over {a.limit}s", file=sys.stderr)
                sys.exit(1)
            print(f"PASS: {name} reopened {took:.1f}s after its pod was deleted, after {len(errors)} failed calls")
            return
        except (CallError, urllib.error.URLError, ConnectionError, TimeoutError) as e:
            errors.append(str(e))
            time.sleep(0.2)
    print(f"{name} didn't reopen within {a.limit * 3}s: {errors[-3:]}", file=sys.stderr)
    sys.exit(1)


def cmd_drop_answers(a):
    """Deletes every entry at the top of the answers store under the bucket at a.s3, the persisted
    answers and the parts manifests, as though ingest had prepared nothing. The parts under parts/
    stay, since nothing finds them without a catalog. It prints how many it deleted."""
    keys, token = [], None
    while True:
        q = {"list-type": "2", "prefix": "answers/"}
        if token:
            q["continuation-token"] = token
        with urllib.request.urlopen(f"{a.s3}?{urllib.parse.urlencode(q)}", timeout=60) as r:
            text = r.read().decode()
        keys += re.findall(r"<Key>(answers/[0-9a-f]{2}/[0-9a-f]{64})</Key>", text)
        m = re.search(r"<NextContinuationToken>([^<]*)</NextContinuationToken>", text)
        if "<IsTruncated>true</IsTruncated>" not in text or not m:
            break
        token = m.group(1)
    for k in keys:
        urllib.request.urlopen(urllib.request.Request(f"{a.s3}/{k}", method="DELETE"), timeout=60).read()
    if not keys:
        print("the answers store held no entries to drop", file=sys.stderr)
        sys.exit(1)
    print(len(keys))


def cmd_prepare(a):
    """Opens a design whose parts are gone through the router, as the viewer does, and expects a serve
    pod to refuse its board with a PartsUnprepared detail. It then asks that pod to prepare it, which
    goes on to ingest, waits on the operation, and opens the board again (agni issue 2691)."""
    srv = Server(a.base, a.token, a.ca)
    name = f"designs/{a.id}"
    key = srv.call("DesignService/GetDesign", {"name": name}).get("routingKey", "")
    snapshot = {"design": name}
    snap = srv.call("SnapshotService/Ingest", {"snapshot": snapshot, "snapshotId": a.snapshot_id, "readBoard": True}, key)["name"]
    try:
        srv.call("DesignViewService/GetBoardCatalog", {"snapshot": snap}, key)
        print(f"{name}: a serve pod opened the board with its parts gone, want a PartsUnprepared refusal", file=sys.stderr)
        sys.exit(1)
    except CallError as e:
        try:
            refusal = json.loads(e.text)
        except ValueError:
            refusal = {}
        types = [d.get("type", "") for d in refusal.get("details", [])]
        if refusal.get("code") != "failed_precondition" or "agni.v1.webapi.PartsUnprepared" not in types:
            print(f"{name}: the board before preparing answered {e}, want failed_precondition with PartsUnprepared", file=sys.stderr)
            sys.exit(1)
    op = srv.call("SnapshotService/PrepareSnapshot", {"snapshot": snapshot}, key)
    if op.get("kind") != "prepare-snapshot":
        print(f"{name}: PrepareSnapshot answered {op}, want a prepare-snapshot operation", file=sys.stderr)
        sys.exit(1)
    done = srv.call("OperationService/WaitOperation", {"name": op["name"], "timeoutMs": 300000}, key, timeout=330)
    if done.get("state") != "OPERATION_STATE_DONE":
        print(f"{name}: {op['name']} ended {done.get('state')}: {done.get('error', '')}", file=sys.stderr)
        sys.exit(1)
    snap = srv.call("SnapshotService/Ingest", {"snapshot": snapshot, "snapshotId": a.snapshot_id, "readBoard": True}, key)["name"]
    cat = srv.call("DesignViewService/GetBoardCatalog", {"snapshot": snap}, key)
    print(f"PASS: {name}: a serve pod refused its board with PartsUnprepared, {op['name']} prepared it "
          f"through ingest, and the board then opened with {len(cat.get('boardLayers', []))} layers")


def cmd_login_start(a):
    """Starts a device sign-in on one pod, and prints its handle and the code the person types."""
    req = urllib.request.Request(f"{a.base}/signin/device", b"", {"Content-Type": "application/json"}, method="POST")
    with urllib.request.urlopen(req, timeout=30) as r:
        st = json.load(r)
    print(st["handle"], st["user_code"])


def cmd_login_poll(a):
    """Polls another pod for the sign-in's token until it answers, and checks the token signs in
    through the router."""
    deadline = time.time() + 60
    while time.time() < deadline:
        req = urllib.request.Request(f"{a.base}/signin/device/token", json.dumps({"handle": a.handle}).encode(),
                                     {"Content-Type": "application/json"}, method="POST")
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                got = json.load(r)
        except urllib.error.HTTPError as e:
            print(f"the poll answered {e.code}: {e.read().decode().strip()}", file=sys.stderr)
            sys.exit(1)
        if not got.get("pending"):
            break
        time.sleep(0.5)
    else:
        print("the poll stayed pending for 60s", file=sys.stderr)
        sys.exit(1)
    if not got.get("token"):
        print(f"the poll answered no token: {got}", file=sys.stderr)
        sys.exit(1)
    Server(a.router, got["token"], a.ca).call("WorkspaceService/ListMounts", {})
    print(f"PASS: the sign-in started on {a.started} finished with its poll on {a.polled}, as {got.get('subject')}, "
          "and its token signs in through the router")


def cmd_agree(a):
    """Each pod's live heap above idle matches the sum of the profiles of the designs it read: the
    restored run's figure for a design the pod restored from the answers store, and the first
    viewer's for one it built. A pod that read no design holds less than the smallest design does."""
    keys = json.load(open(a.keys))
    built = {k: one_viewer(f"{a.profiles}/{name}.json") for name, k in keys.items()}
    restored = {k: restored_viewer(f"{a.profiles}/{name}.json") for name, k in keys.items()}
    board = {k: name for name, k in keys.items()}
    least = min([v for v in restored.values() if v] + list(built.values()), default=0)
    ok, checked = no_stray_lines(pod_designs(a.logs), keys), 0
    for pod, path in (l.split("=", 1) for l in a.logs):
        ls = lines(path)
        intervals = [l for l in ls if l.get("kind") == "interval"]
        if not intervals:
            print(f"{pod}: no interval line", file=sys.stderr)
            ok = False
            continue
        last = intervals[-1]
        held = last["live_bytes"] - last["idle_live_bytes"]
        reads = {}
        for l in ls:
            if l.get("kind") == "design" and str(l["design"]) in built:
                k = str(l["design"])
                reads[k] = reads.get(k, False) or any(st.get("restored", 0) > 0 for st in l.get("steps", []))
        if not reads:
            if held >= least:
                print(f"{pod} read no design but holds {mib(held)} above idle, at least the smallest design's {mib(least)}", file=sys.stderr)
                ok = False
            else:
                print(f"PASS: {pod} read no design and holds {mib(held)} above idle")
            continue
        want, names = 0, []
        for k, was_restored in sorted(reads.items()):
            if was_restored and restored[k] is not None:
                want += restored[k]
                names.append(f"{board[k]} restored")
            else:
                want += built[k]
                names.append(f"{board[k]} built")
        ok = within(held, want, pod, f"reading {', '.join(names)}, it") and ok
        checked += 1
    if checked == 0:
        print("no pod read a design", file=sys.stderr)
        ok = False
    sys.exit(0 if ok else 1)


def cmd_tap(a):
    """Reads the hub's tap at a.base until every pod in a.pods has named itself in a metrics frame,
    or a.timeout seconds pass (agni issue 2366). A frame is a kind byte, a big-endian four-byte
    length and that many bytes of OTLP protobuf, and a pod's name sits in its resource's
    k8s.pod.name as plain bytes."""
    want = {p.removeprefix("pod/") for p in a.pods}
    seen = set()
    deadline = time.time() + a.timeout
    with urllib.request.urlopen(a.base.rstrip("/") + "/otel/tap", timeout=a.timeout) as r:
        if r.headers.get("Content-Type") != "application/x-otlp-frames":
            print(f"{a.base} answered {r.headers.get('Content-Type')!r}, not a tap", file=sys.stderr)
            sys.exit(1)
        while seen != want and time.time() < deadline:
            head = r.read(5)
            if len(head) < 5:
                break
            body = r.read(int.from_bytes(head[1:], "big"))
            if head[:1] == b"m":
                seen |= {p for p in want if p.encode() in body}
    if seen != want:
        print(f"after {a.timeout}s the tap named {sorted(seen)} in metrics, want {sorted(want)}", file=sys.stderr)
        sys.exit(1)
    print(f"PASS one tap through the hub shows metrics from {len(want)} pods: {', '.join(sorted(want))}")


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(required=True)

    s = sub.add_parser("local")
    for f in ("base", "uri", "diag", "profile", "name"):
        s.add_argument(f)
    s.set_defaults(run=cmd_local)

    def routed(s):
        s.add_argument("--base", required=True)
        s.add_argument("--token")
        s.add_argument("--ca")

    s = sub.add_parser("open")
    routed(s)
    s.add_argument("--id", required=True)
    s.add_argument("--opens", type=int, default=5)
    s.add_argument("--snapshot-id", default="exercise")
    s.set_defaults(run=cmd_open)

    s = sub.add_parser("drop-answers")
    s.add_argument("--s3", required=True)
    s.set_defaults(run=cmd_drop_answers)

    s = sub.add_parser("prepare")
    routed(s)
    s.add_argument("--id", required=True)
    s.add_argument("--snapshot-id", default="exercise-prepare")
    s.set_defaults(run=cmd_prepare)

    s = sub.add_parser("spread")
    s.add_argument("--keys", required=True)
    s.add_argument("logs", nargs="+")
    s.set_defaults(run=cmd_spread)

    s = sub.add_parser("holder")
    s.add_argument("--key", required=True)
    s.add_argument("logs", nargs="+")
    s.set_defaults(run=cmd_holder)

    s = sub.add_parser("recover")
    routed(s)
    s.add_argument("--id", required=True)
    s.add_argument("--key", required=True)
    s.add_argument("--snapshot", required=True)
    s.add_argument("--snapshot-id", default="exercise")
    s.add_argument("--since", type=float, required=True)
    s.add_argument("--limit", type=float, default=30)
    s.set_defaults(run=cmd_recover)

    s = sub.add_parser("login-start")
    s.add_argument("--base", required=True)
    s.set_defaults(run=cmd_login_start)

    s = sub.add_parser("login-poll")
    s.add_argument("--base", required=True)
    s.add_argument("--handle", required=True)
    s.add_argument("--router", required=True)
    s.add_argument("--ca")
    s.add_argument("--started", required=True)
    s.add_argument("--polled", required=True)
    s.set_defaults(run=cmd_login_poll)

    s = sub.add_parser("agree")
    s.add_argument("--keys", required=True)
    s.add_argument("--profiles", required=True)
    s.add_argument("logs", nargs="+")
    s.set_defaults(run=cmd_agree)

    s = sub.add_parser("tap")
    s.add_argument("--base", required=True)
    s.add_argument("--timeout", type=float, default=60)
    s.add_argument("pods", nargs="+")
    s.set_defaults(run=cmd_tap)

    a = p.parse_args()
    try:
        a.run(a)
    except (CallError, urllib.error.URLError) as e:
        print(e, file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
