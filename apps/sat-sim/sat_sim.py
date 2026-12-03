"""sat-sim: simulates a small constellation downlinking telemetry to the ground gateway.

Each satellite follows a ~10-minute "orbit": battery charges in sunlight and drains in
eclipse, temperature follows the sun, and the satellite drops to SAFE mode when the
battery gets too low.

Env vars:
  GATEWAY_URL            default http://localhost:8080
  SAT_COUNT              number of satellites (default 4)
  INTERVAL_S             seconds between frames per satellite (default 2)
  METRICS_PORT           Prometheus port (default 9100)
  FAULT_MALFORMED_RATE   0-1 probability to send a corrupted frame (bit-flip on the link)
  FAULT_SEQ_SKIP_RATE    0-1 probability to "lose" frames (sequence gaps)
"""
import json
import logging
import math
import os
import random
import threading
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone

from prometheus_client import Counter, start_http_server

ORBIT_S = 600

frames_sent = Counter("sim_frames_sent_total", "Frames sent by the simulator", ["sat_id", "result"])

logging.basicConfig(level=logging.INFO, format='{"ts":"%(asctime)s","level":"%(levelname)s","msg":"%(message)s"}')
log = logging.getLogger("sat-sim")


class Satellite:
    def __init__(self, sat_id: str, phase: float):
        self.sat_id = sat_id
        self.phase = phase
        self.seq = 0
        self.battery = 28.0

    def in_sunlight(self, t: float) -> bool:
        angle = 2 * math.pi * ((t / ORBIT_S) + self.phase)
        return math.sin(angle) > -0.35  # roughly 1/3 of the orbit in eclipse

    def next_frame(self, t: float) -> dict:
        self.seq += 1
        self.battery += 0.05 if self.in_sunlight(t) else -0.12
        self.battery = max(18.0, min(29.4, self.battery))
        temp = 25 * math.sin(2 * math.pi * ((t / ORBIT_S) + self.phase)) + random.gauss(0, 1.5)
        mode = "SAFE" if self.battery < 22.0 else ("PAYLOAD" if self.in_sunlight(t) and self.battery > 26 else "NOMINAL")
        return {
            "sat_id": self.sat_id,
            "seq": self.seq,
            "ts": datetime.now(timezone.utc).isoformat(),
            "battery_v": round(self.battery, 3),
            "temp_c": round(temp, 2),
            "mode": mode,
        }


def corrupt(payload: bytes) -> bytes:
    """Flip a few bytes, like a noisy RF link would."""
    b = bytearray(payload)
    for _ in range(3):
        i = random.randrange(len(b))
        b[i] = random.randrange(256)
    return bytes(b)


def send(url: str, sat: Satellite, malformed_rate: float, skip_rate: float) -> None:
    frame = sat.next_frame(time.time())
    if random.random() < skip_rate:
        sat.seq += random.randint(1, 5)  # frames lost on the link
    body = json.dumps(frame).encode()
    if random.random() < malformed_rate:
        body = corrupt(body)
    req = urllib.request.Request(url, data=body, method="POST", headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=5) as resp:
            frames_sent.labels(sat.sat_id, str(resp.status)).inc()
    except urllib.error.HTTPError as e:
        frames_sent.labels(sat.sat_id, str(e.code)).inc()
    except Exception as e:  # network error, timeout, DNS, policy drop...
        frames_sent.labels(sat.sat_id, "conn_error").inc()
        log.warning("send failed sat_id=%s err=%s", sat.sat_id, e)


def run_satellite(url: str, sat: Satellite, interval: float, malformed: float, skip: float) -> None:
    time.sleep(random.random() * interval)
    while True:
        send(url, sat, malformed, skip)
        time.sleep(interval)


def main() -> None:
    url = os.getenv("GATEWAY_URL", "http://localhost:8080").rstrip("/") + "/v1/telemetry"
    count = int(os.getenv("SAT_COUNT", "4"))
    interval = float(os.getenv("INTERVAL_S", "2"))
    malformed = float(os.getenv("FAULT_MALFORMED_RATE", "0"))
    skip = float(os.getenv("FAULT_SEQ_SKIP_RATE", "0"))
    start_http_server(int(os.getenv("METRICS_PORT", "9100")))
    log.info("simulating %d satellites -> %s", count, url)
    for i in range(count):
        sat = Satellite(f"sat-{i + 1:02d}", phase=i / max(count, 1))
        threading.Thread(target=run_satellite, args=(url, sat, interval, malformed, skip), daemon=True).start()
    while True:
        time.sleep(3600)


if __name__ == "__main__":
    main()
