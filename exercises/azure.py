"""The checks exercises/azure.sh runs against a server, each a subcommand that prints PASS lines or
exits 1 with its reason on stderr (agni issue 2266). It needs nothing past the standard library, so
it signs Azurite's requests with the account key itself, as an operator's az CLI would."""

import argparse
import base64
import email.utils
import hashlib
import hmac
import http.cookiejar
import json
import ssl
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

sys.path.insert(0, __file__.rsplit("/", 1)[0])
from multi_replica import CallError, Server, lines  # noqa: E402

AZURE_VERSION = "2021-08-06"


def azure_request(endpoint, account, key, method, path, query="", body=b"", headers=None):
    """Sends one Blob request to endpoint (with {account} for the account), signed with the
    account's shared key. path starts at the container, such as /designs/gateway/a.kicad_pcb."""
    base = endpoint.replace("{account}", account).rstrip("/")
    url = base + urllib.parse.quote(path) + (("?" + query) if query else "")
    h = {"x-ms-date": email.utils.formatdate(usegmt=True), "x-ms-version": AZURE_VERSION}
    h.update(headers or {})
    if method == "PUT":
        # urllib sends a form Content-Type on a PUT that names none, so name one and sign it.
        h.setdefault("Content-Type", "application/octet-stream")
    ms = "".join(f"{k}:{v}\n" for k, v in sorted((k.lower(), v) for k, v in h.items() if k.lower().startswith("x-ms-")))
    # Azurite serves the account in the path, and signs over /{account}{that path}.
    resource = "/" + account + urllib.parse.urlparse(url).path
    for k, v in sorted(urllib.parse.parse_qsl(query)):
        resource += f"\n{k.lower()}:{v}"
    length = str(len(body)) if body else ""
    sign = "\n".join([method, "", "", length, "", h.get("Content-Type", ""), "", "", "", "", "", ""]) + "\n" + ms + resource
    mac = base64.b64encode(hmac.new(base64.b64decode(key), sign.encode(), hashlib.sha256).digest()).decode()
    h["Authorization"] = f"SharedKey {account}:{mac}"
    req = urllib.request.Request(url, data=body if method == "PUT" else None, method=method, headers=h)
    with urllib.request.urlopen(req, timeout=60) as r:
        return r.status


def cmd_container(a):
    """Makes a container, public for reading with --public, and leaves one that exists alone."""
    headers = {"x-ms-blob-public-access": "container"} if a.public else {}
    try:
        azure_request(a.endpoint, a.account, a.key, "PUT", "/" + a.container, "restype=container", headers=headers)
    except urllib.error.HTTPError as e:
        if e.code != 409:
            print(f"making container {a.container}: {e.code} {e.read().decode(errors='replace')}", file=sys.stderr)
            sys.exit(1)


def cmd_put(a):
    """Puts each file under container/prefix, as a customer drops a board into their container."""
    for f in a.files:
        name = f.rsplit("/", 1)[-1]
        body = open(f, "rb").read()
        try:
            azure_request(a.endpoint, a.account, a.key, "PUT", f"/{a.container}/{a.prefix}/{name}", body=body,
                          headers={"x-ms-blob-type": "BlockBlob", "Content-Type": "application/octet-stream"})
        except urllib.error.HTTPError as e:
            print(f"putting {name}: {e.code} {e.read().decode(errors='replace')}", file=sys.stderr)
            sys.exit(1)


def context(ca):
    """Trusts ca's certificates, or the system's when ca is empty, as a live run's public ingress is."""
    ctx = ssl.create_default_context(cafile=ca or None)
    ctx.verify_flags &= ~ssl.VERIFY_X509_STRICT
    return ctx


def cmd_signin(a):
    """Signs a browser in through the fake Entra issuer as a.sub, from /signin/oidc?next=/designs.
    With --refused it wants a 403 and no session, and otherwise a session that opens /designs."""
    ctl = urllib.request.Request(a.ctl + "/signin-as", data=urllib.parse.urlencode({"sub": a.sub}).encode(), method="POST")
    urllib.request.urlopen(ctl, timeout=10).read()
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar), urllib.request.HTTPSHandler(context=context(a.ca)))
    status, body, where = 0, "", ""
    try:
        with opener.open(a.base + "/signin/oidc?next=%2Fdesigns", timeout=30) as r:
            status, body, where = r.status, r.read().decode(errors="replace"), urllib.parse.urlparse(r.url).path
    except urllib.error.HTTPError as e:
        status, body = e.code, e.read().decode(errors="replace")
    session = any(c.name == "agni_session" or "session" in c.name for c in jar)
    if a.refused:
        if status == 403 and not session:
            print(f"PASS: {a.sub} is refused with 403 and no session")
            return
        print(f"{a.sub} ended at {where or '?'} with {status}, session {session}; want 403 and no session", file=sys.stderr)
        sys.exit(1)
    if status == 200 and where.rstrip("/") == "/designs" and session:
        print(f"PASS: {a.sub} signed in through the fake Entra issuer and landed on /designs")
        return
    print(f"{a.sub} ended at {where or '?'} with {status}, session {session}; want /designs, signed in\n{body[:400]}", file=sys.stderr)
    sys.exit(1)


def manifest_done(srv, design):
    m = srv.call("DesignService/GetPartsManifest", {"name": design + "/partsManifest"})
    done = {e.get("producer"): e.get("state") == "PARTS_STATE_DONE" and bool(e.get("catalog")) for e in m.get("entries", [])}
    return done


def cmd_prepared(a):
    """Waits until each design's manifest names a done board and sheets catalog, with no open."""
    srv = Server(a.base, a.token, a.ca)
    deadline = time.time() + a.timeout
    pending = set(a.designs)
    last = {}
    while pending and time.time() < deadline:
        for d in sorted(pending):
            try:
                last[d] = manifest_done(srv, d)
            except CallError as e:
                last[d] = str(e)
                continue
            if isinstance(last[d], dict) and last[d].get("board") and last[d].get("sheets"):
                print(f"PASS: {d} was made into board and sheet parts before anyone opened it")
                pending.discard(d)
        time.sleep(1)
    for d in sorted(pending):
        print(f"{d} was not prepared within {a.timeout}s: {last.get(d)}", file=sys.stderr)
    sys.exit(1 if pending else 0)


def part_refs(v, out):
    """Collects every part ref under a catalog: each object with a hash and a type."""
    if isinstance(v, dict):
        if "hash" in v and "type" in v:
            out.append(v)
        for x in v.values():
            part_refs(x, out)
    elif isinstance(v, list):
        for x in v:
            part_refs(x, out)
    return out


def fetch_part(srv, path):
    """Fetches a part's bytes, which are binary, with the server's token and CA."""
    headers = {"Authorization": f"Bearer {srv.token}"} if srv.token else {}
    req = urllib.request.Request(f"{srv.base}{path}", headers=headers)
    with urllib.request.urlopen(req, timeout=60, context=srv.ctx) as r:
        return r.read()


def cmd_open(a):
    """Opens each design as the viewer does from parts: an ingest, then the board's and the sheets'
    catalogs, then every part they name, each fetched with its token."""
    srv = Server(a.base, a.token, a.ca)
    for d in a.designs:
        snap = srv.call("SnapshotService/Ingest", {"snapshot": {"design": d}, "snapshotId": "exercise-azure-" + d.split("/")[-1]})["name"]
        fetched = 0
        for kind in ("board", "sheets"):
            resp = srv.call("DesignViewService/GetParts", {"snapshot": snap, kind: {}})
            tokens = resp.get("tokens", {})
            for ref in part_refs(resp.get(kind, {}), []):
                q = f"?t={urllib.parse.quote(tokens[ref['hash']])}" if ref["hash"] in tokens else ""
                fetch_part(srv, f"/parts/{ref['hash']}{q}")
                fetched += 1
        if not fetched:
            print(f"{d}: its catalogs named no parts to fetch", file=sys.stderr)
            sys.exit(1)
        print(f"PASS: {d} opened from {fetched} parts")


def cmd_no_parse(a):
    """Reads the pods' diagnostics lines since a.since, and passes when a design line shows
    requests and no step built anything, so every read came from parts or the answers store."""
    built, requests, layers = 0, 0, []
    for path in a.logs:
        for l in lines(path):
            # A line's time is the end of its interval, in whole seconds, so a line closing the
            # second a.since falls in reads as that second.
            if l.get("kind") != "design" or l.get("time", 0) < int(a.since):
                continue
            for s in l.get("steps", []):
                built += s.get("built", 0)
                requests += s.get("requests", 0)
                layers += [x for x in s.get("built_layers", []) if x not in layers]
    if requests == 0:
        print("no design line since the restart shows a request; the opens were not seen", file=sys.stderr)
        sys.exit(1)
    if built:
        print(f"after the restart, the design lines show {built} reads built over {requests} requests ({', '.join(layers)}); want none built", file=sys.stderr)
        sys.exit(1)
    print(f"PASS: after the restart, {requests} requests built nothing, so nothing was parsed")


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(required=True)
    for name, fn in (("container", cmd_container), ("put", cmd_put)):
        s = sub.add_parser(name)
        s.add_argument("--endpoint", required=True)
        s.add_argument("--account", required=True)
        s.add_argument("--key", required=True)
        s.add_argument("--container", required=True)
        if name == "container":
            s.add_argument("--public", action="store_true")
        else:
            s.add_argument("--prefix", required=True)
            s.add_argument("files", nargs="+")
        s.set_defaults(fn=fn)
    s = sub.add_parser("signin")
    s.add_argument("--base", required=True)
    s.add_argument("--ca", required=True)
    s.add_argument("--ctl", required=True)
    s.add_argument("--sub", required=True)
    s.add_argument("--refused", action="store_true")
    s.set_defaults(fn=cmd_signin)
    for name, fn in (("prepared", cmd_prepared), ("open", cmd_open)):
        s = sub.add_parser(name)
        s.add_argument("--base", required=True)
        s.add_argument("--token", required=True)
        s.add_argument("--ca", default="")
        s.add_argument("--timeout", type=int, default=300)
        s.add_argument("designs", nargs="+")
        s.set_defaults(fn=fn)
    s = sub.add_parser("no-parse")
    s.add_argument("--since", type=float, required=True)
    s.add_argument("logs", nargs="+")
    s.set_defaults(fn=cmd_no_parse)
    a = p.parse_args()
    a.fn(a)


if __name__ == "__main__":
    main()
