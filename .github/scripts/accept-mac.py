"""Validate a launch result against the exact PulseSetup build before publishing."""
import datetime as dt
import hashlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import zipfile

PUBLIC = "EmptyV0id-boop/Pulse"
OWNER = 370434867
WORKFLOW = 470095535
ZIP = "Pulse-Setup-Mac-arm64.zip"
BASE = "repos/" + PUBLIC
ACTIONS = BASE + "/actions"
TAG = r"mac-v([0-9]+\.[0-9]\.[0-9]+)-beta\.[0-9]+"
DIGEST = r"[0-9a-f]{64}"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def api(path):
    return json.loads(subprocess.check_output(["gh", "api", "--hostname", "github.com", path]))


def output(**values):
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        for key, value in values.items():
            require(not re.search(r"[\r\n]", str(value)), "Invalid output")
            print(f"{key}={value}", file=out)


def trusted(run):
    return (run["workflow_id"] == WORKFLOW and run["path"] == ".github/workflows/setup.yml"
            and run["repository"]["id"] == 1501102759 and run["head_repository"]["id"] == 1501102759
            and run["head_branch"] == "main" and run["event"] in ("push", "workflow_dispatch")
            and run["actor"]["id"] == OWNER and run["triggering_actor"]["id"] == OWNER
            and run["status"] == "completed" and run["conclusion"] == "success"
            and re.fullmatch("[0-9a-f]{40}", run["head_sha"])
            and dt.datetime.now(dt.timezone.utc) - dt.datetime.fromisoformat(
                run["created_at"].replace("Z", "+00:00")) < dt.timedelta(days=7))


def request(run):
    require(trusted(run), "Untrusted or expired build")
    sha = run["head_sha"]
    context = f"Pulse Mac/{run['id']}/{run['run_attempt']}"
    statuses = api(f"{BASE}/commits/{sha}/statuses?per_page=100")
    matching = [s for s in statuses if s["context"] == context]
    if not matching:
        return None
    pending = next((s for s in matching if s["state"] == "pending"
                    and s["creator"]["login"] == "github-actions[bot]"), None)
    require(pending is not None, "Missing Actions request")
    mode, tag, digest = pending["description"].split()
    require(mode in ("test", "release") and re.fullmatch(TAG, tag)
            and re.fullmatch(DIGEST, digest), "Malformed request")
    return dict(context=context, mode=mode, tag=tag, digest=digest, sha=sha, latest=matching[0])


def current(run_id):
    require(re.fullmatch(r"[1-9][0-9]+", run_id), "Bad run id")
    run = api(f"{ACTIONS}/runs/{run_id}")
    require(str(run["id"]) == run_id, "Wrong run")
    req = request(run)
    require(req, "No Mac request")
    jobs = api(f"{ACTIONS}/runs/{run_id}/attempts/{run['run_attempt']}/jobs")["jobs"]
    for name in ("build", "request"):
        require(any(j["name"] == name and j["conclusion"] == "success" for j in jobs),
                "Build or Mac request failed")
    return req


def unpack(data, artifact, digest):
    require(artifact["digest"] == "sha256:" + hashlib.sha256(data).hexdigest(),
            "Artifact digest mismatch")
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        require(sorted(archive.namelist()) == [ZIP, ZIP + ".sha256"], "Unexpected artifact files")
        require(archive.getinfo(ZIP).file_size <= 64 * 1024 * 1024
                and archive.getinfo(ZIP + ".sha256").file_size <= 256, "Oversized file")
        body = archive.read(ZIP)
        checksum = archive.read(ZIP + ".sha256")
    require(hashlib.sha256(body).hexdigest() == digest, "Installer digest mismatch")
    require(checksum == f"{digest}  {ZIP}\n".encode(), "Checksum file mismatch")
    return body, checksum


def download(run_id, req):
    items = api(f"{ACTIONS}/runs/{run_id}/artifacts?per_page=100")["artifacts"]
    found = [item for item in items if item["name"] == "PulseSetup" and not item["expired"]]
    require(len(found) == 1 and found[0]["size_in_bytes"] <= 64 * 1024 * 1024,
            "Missing, ambiguous or oversized artifact")
    data = subprocess.check_output(["gh", "api", "--hostname", "github.com",
                                    f"{ACTIONS}/artifacts/{int(found[0]['id'])}/zip"])
    body, checksum = unpack(data, found[0], req["digest"])
    Path(ZIP).write_bytes(body)
    Path(ZIP + ".sha256").write_bytes(checksum)


def accept(event):
    match = re.fullmatch(r"Pulse Mac/([1-9][0-9]*)/([1-9][0-9]*)", event["context"])
    require(match and event["sender"]["id"] == OWNER and event["state"] == "success",
            "Not a successful owner status")
    run_id = match[1]
    req = current(run_id)
    status = req["latest"]
    require(req["context"] == event["context"] and req["sha"] == event["sha"]
            and status["state"] == "success" and status["creator"]["id"] == OWNER
            and status["description"] == event["description"] == "Visible Mac window " + req["digest"]
            and status["id"] == event["id"], "Stale or unrelated result")
    if req["mode"] == "test":
        print("MacBook trial passed. No release changes.")
        return
    require(os.environ.get("ROUTE") == "macbook", "Private release route disabled")
    # Never publish a superseded run, even if a newer build failed or is in progress.
    runs = api(f"{ACTIONS}/workflows/{WORKFLOW}/runs?branch=main&per_page=10")["workflow_runs"]
    latest = next(r for r in runs if r["event"] in ("push", "workflow_dispatch"))
    require(str(latest["id"]) == run_id, "Installer build superseded")
    release = api(f"{BASE}/releases/tags/{req['tag']}")
    require(release["tag_name"] == req["tag"] and release["prerelease"] and not release["draft"]
            and not any(a["name"] in (ZIP, ZIP + ".sha256") for a in release["assets"]),
            "Expected a published beta without an existing installer")
    download(run_id, req)
    output(tag=req["tag"], digest=req["digest"])


if __name__ == "__main__":
    accept(json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text()))
