"""Run live.py against a throwaway guest on loopback without copying tokens by hand."""
import os
from pathlib import Path
import socket
import subprocess
import sys
import time

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or len(sys.argv)!=5:
    raise SystemExit("Disposable VM required. Arguments: amd64|arm64 SSH_PORT TEST_KEY KNOWN_HOSTS")
arch=sys.argv[1]
port=int(sys.argv[2])
if arch not in ("amd64","arm64") or not 1024<=port<=65535:
    raise SystemExit("Use a high port forwarded to a local test guest")
identity,hosts=(str(Path(f).resolve(strict=True)) for f in sys.argv[3:])
opts=["-o","BatchMode=yes","-o","IdentitiesOnly=yes","-o","StrictHostKeyChecking=yes",
      "-o","ConnectTimeout=8","-o","UserKnownHostsFile="+hosts,"-i",identity,"-p",str(port),"pilot@127.0.0.1"]

# Both public-site checks and panel requests stay on the loopback interface.
# Fail closed if either port is busy. Only the child test receives its own token.
with subprocess.Popen(["ssh","-NT","-o","ExitOnForwardFailure=yes",
                       "-L","127.0.0.1:19180:127.0.0.1:9180",
                       "-L","127.0.0.1:19080:127.0.0.1:80",*opts]) as tunnel:
    try:
        key=subprocess.check_output(["ssh",*opts,"sudo sitepilot token"],timeout=30,text=True).strip()
        assert len(key)==48
        for _ in range(60):
            if tunnel.poll() is not None:
                raise RuntimeError("Failed to open the two local forwards")
            try:
                with socket.create_connection(("127.0.0.1",19180),timeout=1):
                    break
            except OSError:
                time.sleep(.2)
        else:
            raise RuntimeError("SSH forward not ready")
        if tunnel.poll() is not None:
            raise RuntimeError("SSH forward closed")
        sys.exit(subprocess.call([sys.executable,"-u",str(Path(__file__).with_name("live.py")),arch],
                   env={**os.environ,"SITEPILOT_TEST_TOKEN":key}))
    finally:
        tunnel.terminate()
