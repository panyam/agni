"""A client sends each snapshot's routing key as X-Agni-Design (agni issue 2151).

The server logs every request with --slow-request 1ns, and each line names the key the request
carried, so the test reads what reached the server rather than what the client meant to send.
"""

import re
import subprocess
import time
import urllib.request

import pytest

from agni import Client, ConnectTransport

from conftest import DESIGN, MOUNTS, REV_B, _free_port

LINE = re.compile(r"slow request: /agni\.v1\.webapi\.(\w+)/(\w+) took [^;\n]*(?:; routed ([^;\s]+))?")


@pytest.fixture(scope="module")
def logged_server(agni_bin, isolated, tmp_path_factory):
    env, cwd = isolated
    port = _free_port()
    log = tmp_path_factory.mktemp("routing") / "serve.log"
    argv = [agni_bin, "serve", "--addr", f"127.0.0.1:{port}", "--slow-request", "1ns"]
    for name, path in MOUNTS.items():
        argv += ["--mount", f"{name}={path}"]
    out = open(log, "w")
    proc = subprocess.Popen(argv, env=env, cwd=cwd, stdout=out, stderr=subprocess.STDOUT)
    base = f"http://127.0.0.1:{port}"
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            pytest.fail(f"agni serve exited {proc.returncode}:\n{log.read_text()}")
        try:
            with urllib.request.urlopen(base + "/healthz", timeout=1):
                break
        except OSError:
            time.sleep(0.1)
    else:
        proc.kill()
        pytest.fail("agni serve did not answer /healthz within 30s")
    yield base, log
    proc.terminate()
    proc.wait(timeout=10)
    out.close()


def requests_logged(log, since: int):
    """Each rpc the server logged after the first ``since`` lines, as (method, key or "")."""
    found = [(m.group(2), m.group(3) or "") for m in LINE.finditer(log.read_text())]
    return found[since:]


def test_every_request_after_the_first_ingest_names_the_snapshots_key(logged_server):
    base, log = logged_server
    since = len(requests_logged(log, 0))
    c = Client(ConnectTransport(base, strict=True))
    snap = c.ingest_snapshot(snapshot={"uri": DESIGN}, read_board=True)
    key = snap.routing_key
    assert key, "the server issued the snapshot no routing key"
    c.check_design(snapshot=snap.name)
    c.call("DesignViewService", "GetSummary", snapshot=snap.name)
    c.delete_snapshot(snap.name)

    got = requests_logged(log, since)
    assert got == [
        ("Ingest", ""),
        ("DeleteSnapshot", ""),
        ("Ingest", key),
        ("CheckDesign", key),
        ("GetSummary", key),
        ("DeleteSnapshot", key),
    ], got


def test_a_comparison_names_its_newer_snapshots_key(logged_server):
    base, log = logged_server
    c = Client(ConnectTransport(base, strict=True))
    a = c.ingest_snapshot(snapshot={"uri": DESIGN})
    b = c.ingest_snapshot(snapshot={"uri": REV_B})
    assert a.routing_key and b.routing_key and a.routing_key != b.routing_key
    since = len(requests_logged(log, 0))
    c.diff_designs(a_snapshot=a.name, b_snapshot=b.name)
    assert requests_logged(log, since) == [("DiffDesigns", b.routing_key)]
