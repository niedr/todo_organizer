"""Create the first local operator account using the server beside the data directory."""

import getpass
import http.client
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import time


def main():
    if len(sys.argv) != 2:
        sys.exit("Aufruf: python3 scripts/setup.py /pfad/zum/todo")
    binary = Path(sys.argv[1]).resolve(strict=True)
    address = ("127.0.0.1", 8080)
    with socket.socket() as probe:
        probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            probe.bind(address)
        except OSError:
            sys.exit("Port 8080 ist belegt oder nicht verfügbar. Stoppe den Server vor der Einrichtung.")

    email = input("E-Mail: ").strip()
    password = getpass.getpass("Passwort (mindestens 6 Zeichen): ")
    if password != getpass.getpass("Passwort wiederholen: "):
        sys.exit("Die Passwörter stimmen nicht überein.")

    token = secrets.token_hex(32)
    env = dict(os.environ, APP_ADDR="127.0.0.1:8080", APP_SETUP_TOKEN=token)
    conn = http.client.HTTPConnection(*address, timeout=15)
    server = subprocess.Popen([binary], cwd=binary.parent, env=env)
    try:
        # Wait for the database and listener. Never retry the account creation.
        for _ in range(50):
            time.sleep(0.2)
            if server.poll() is not None:
                sys.exit("Serverstart fehlgeschlagen. Prüfe den Datenpfad und die Dateirechte.")
            try:
                conn.connect()
                break
            except ConnectionRefusedError:
                continue
        else:
            sys.exit("Der lokale Server antwortet nicht.")
        conn.request("POST", "/setup", json.dumps({"email": email, "password": password}),
                     {"Content-Type": "application/json", "X-Setup-Token": token})
        response = conn.getresponse()
        response.read()
        if response.status == 201:
            print("Betreiberkonto angelegt. Starte die App jetzt normal.")
        elif response.status == 409:
            sys.exit("Das Betreiberkonto existiert bereits. Starte die App normal.")
        elif response.status == 400:
            sys.exit("Prüfe E-Mail und Passwort (mindestens 6 Zeichen, ohne Emojis).")
        else:
            sys.exit(f"Einrichtung unklar (HTTP {response.status}). Prüfe zuerst die Anmeldung.")
    finally:
        conn.close()
        server.terminate()
        server.wait()


if __name__ == "__main__":
    main()
