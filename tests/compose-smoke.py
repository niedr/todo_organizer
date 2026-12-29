"""From repo root: python3 tests/compose-smoke.py OLD_TAG NEW_TAG (requires pexpect)."""
import json
import os
import secrets
import socket
import subprocess
import sys
import urllib.request as http

import pexpect

old, new = sys.argv[1:]
project = "todo-test-" + secrets.token_hex(10)
restore = project + "-restore"
with socket.socket() as sock:
    sock.bind(("127.0.0.1", 0))
    port = sock.getsockname()[1]
env = dict(os.environ, TODO_PORT=str(port), TODO_TAG=old, APP_COOKIE_SECURE="false")
login = dict(email="compose@example.test", password=secrets.token_hex(16))
tasks = "/api/v1/workspace/tasks"


def command(name):
    return ["docker", "compose", "-f", "compose.yaml", "--env-file", ".env.example", "-p", name]


def compose(*args, name=project):
    return subprocess.check_output(command(name) + list(args), env=env).decode().strip()


def setup():
    proc = pexpect.spawn("docker", command(project)[1:] + ["run", "--rm", "app", "setup"],
                         env=env, encoding="utf-8", timeout=30)
    for prompt, key in [("E-Mail: ", "email"), ("6 Zeichen): ", "password"),
                        ("Passwort wiederholen: ", "password")]:
        if proc.expect_exact([prompt, pexpect.EOF, pexpect.TIMEOUT]):
            proc.close(force=True)
            raise RuntimeError("Missing setup prompt: " + prompt)
        proc.sendline(login[key])
    proc.expect(pexpect.EOF)
    proc.close()
    if proc.exitstatus or "Betreiberkonto angelegt." not in proc.before:
        raise RuntimeError("Operator setup failed")


def verify(stage, task_id=None, name=project):
    compose("up", "-d", "--no-build", "--wait", "--wait-timeout", "60", name=name)
    container = compose("ps", "-q", "app", name=name)
    status = subprocess.check_output(["docker", "inspect", "-f",
                                      "{{.Config.Image}} {{.State.Health.Status}}", container])
    if status.decode().strip() != "todo-organizer:" + env["TODO_TAG"] + " healthy":
        raise RuntimeError("Unexpected image or health")
    client = http.build_opener(http.ProxyHandler({}), http.HTTPCookieProcessor())

    def request(path, data=None):
        body = json.dumps(data).encode() if data else None
        req = http.Request(f"http://127.0.0.1:{port}" + path, body, {"Content-Type": "application/json"})
        with client.open(req, timeout=5) as response:
            if path == "/healthz":
                if response.status != 204:
                    raise RuntimeError("Healthcheck failed")
                return
            return json.load(response)

    request("/healthz")
    user = request("/session", login)
    if user["role"] != "operator":
        raise RuntimeError("Missing operator")
    client.addheaders = [("X-Workspace-Account", user["id"])]
    if not task_id:
        task_id = request(tasks, {"title": project})["id"]
    if request(tasks + "/" + task_id)["title"] != project:
        raise RuntimeError("Task mismatch")
    print(stage, "OK", flush=True)
    return task_id


def archive(name, data=None):
    container = compose("ps", "-aq", "app", name=name)
    mode, args = (":ro", ["-cf", "-", "."]) if data is None else (":rw", ["-xf", "-"])
    return subprocess.check_output([
        "docker", "run", "--rm", "-i", "--network", "none", "--user", "10001:10001",
        "--cap-drop=ALL", "--volumes-from", container + mode, "alpine:3.22",
        "tar", "-C", "/data/store", *args], input=data)


try:
    setup()
    task = verify("setup")
    compose("restart", "app")
    verify("restart", task)
    compose("down")
    verify("recreate", task)
    compose("stop", "app")
    backup = archive(project)
    compose("create", "--no-build", "app", name=restore)
    archive(restore, backup)
    verify("restore", task, restore)
    compose("stop", "app", name=restore)
    env["TODO_TAG"] = new
    verify("update", task)
    compose("stop", "app")
    env["TODO_TAG"] = old
    verify("rollback", task, restore)
finally:
    # Only the two random projects created by this invocation.
    for name in (project, restore):
        compose("down", "--volumes", name=name)
