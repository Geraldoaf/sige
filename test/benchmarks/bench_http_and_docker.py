#!/usr/bin/env python3
"""
bench_http_and_docker.py

Mede:
1. Pipeline C completo via HTTP (POST /execute) no SIGE (N=100 apos 10 de aquecimento)
2. Conteiner Docker convencional (docker run) para Python pass e C minimo (N=30 apos 5 de aquecimento)
   coletando latencia ponta a ponta e memory.peak do cgroup v2 do proprio conteiner.
"""

import csv
import json
import math
import os
import statistics
import subprocess
import sys
import tempfile
import time
import urllib.request


def resolve_api_key():
    if len(sys.argv) > 2 and sys.argv[2]:
        return sys.argv[2]
    env_key = os.environ.get("SIGE_API_KEY", "").strip()
    if env_key:
        return env_key
    return subprocess.check_output(
        ["docker", "exec", "sige-api-server", "cat", "/var/lib/sige/api_key"],
        text=True,
    ).strip()


BASE_URL = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080"
API_KEY = resolve_api_key()
OUT_DIR = os.path.dirname(__file__)


def summarize(vals):
    s = sorted(vals)
    idx = max(0, min(len(s) - 1, math.ceil(0.95 * len(s)) - 1))
    return {
        "mean": statistics.mean(vals),
        "stdev": statistics.stdev(vals) if len(vals) > 1 else 0.0,
        "median": statistics.median(vals),
        "p95": s[idx],
    }


def bench_sige_http(rows):
    payload = json.dumps({
        "language": "c",
        "mode": "interpreter",
        "code": "int main(void){return 0;}\n",
    }).encode("utf-8")

    def one():
        req = urllib.request.Request(
            f"{BASE_URL}/execute",
            data=payload,
            headers={"Content-Type": "application/json", "X-API-Key": API_KEY},
            method="POST",
        )
        t0 = time.perf_counter()
        with urllib.request.urlopen(req, timeout=20) as resp:
            body = json.loads(resp.read().decode("utf-8"))
        t1 = time.perf_counter()
        ex = body["execution"]
        return (t1 - t0) * 1000.0, float(ex["duration_ms"]), float(ex["memory_peak_bytes"]) / (1024.0 * 1024.0)

    for _ in range(10):
        one()

    walls, peaks = [], []
    for i in range(100):
        w_ms, _, p_mb = one()
        walls.append(w_ms)
        peaks.append(p_mb)
        rows.append(["sige_c_http_pipeline", i + 1, f"{w_ms:.6f}", f"{p_mb:.6f}"])

    s = summarize(walls)
    return {
        "benchmark": "sige_c_http_pipeline",
        "n": 100,
        "mean_ms": s["mean"],
        "stdev_ms": s["stdev"],
        "median_ms": s["median"],
        "p95_ms": s["p95"],
        "exec_mem_peak_mean_mb": statistics.mean(peaks),
    }


def bench_docker_run(name, cmd_args, extra_mount, rows):
    base = ["docker", "run", "--rm", "--network", "none", "--cpus", "1.0", "-m", "256m"]
    if extra_mount:
        base += ["-v", extra_mount]
    base += ["--entrypoint"] + cmd_args

    for _ in range(5):
        p = subprocess.run(base, capture_output=True, text=True, check=True)

    lats, peaks = [], []
    for i in range(30):
        t0 = time.perf_counter()
        p = subprocess.run(base, capture_output=True, text=True, check=True)
        t1 = time.perf_counter()
        ms = (t1 - t0) * 1000.0
        peak_bytes = int(p.stdout.strip().splitlines()[-1])
        peak_mb = peak_bytes / (1024.0 * 1024.0)
        lats.append(ms)
        peaks.append(peak_mb)
        rows.append([name, i + 1, f"{ms:.6f}", f"{peak_mb:.6f}"])

    s = summarize(lats)
    return {
        "benchmark": name,
        "n": 30,
        "mean_ms": s["mean"],
        "stdev_ms": s["stdev"],
        "median_ms": s["median"],
        "p95_ms": s["p95"],
        "mem_peak_mean_mb": statistics.mean(peaks),
        "mem_peak_max_mb": max(peaks),
    }


def main():
    rows = []
    vmrss_before = subprocess.check_output(
        ["docker", "exec", "sige-api-server", "sh", "-c", "grep VmRSS /proc/1/status | awk '{print $2}'"],
        text=True,
    ).strip()

    summaries = []
    summaries.append(bench_sige_http(rows))
    summaries.append(
        bench_docker_run(
            "docker_run_python_pass",
            ["python3", "sige-app:latest", "-c", "print(open('/sys/fs/cgroup/memory.peak').read().strip())"],
            None,
            rows,
        )
    )

    with tempfile.TemporaryDirectory() as tmpd:
        c_src = os.path.join(tmpd, "min.c")
        c_bin = os.path.join(tmpd, "min")
        with open(c_src, "w") as f:
            f.write('#include <stdio.h>\nint main(void){FILE*f=fopen("/sys/fs/cgroup/memory.peak","r");char b[64];if(f&&fgets(b,sizeof(b),f))printf("%s",b);if(f)fclose(f);return 0;}\n')
        subprocess.run(["gcc", "-O2", c_src, "-o", c_bin], check=True)
        summaries.append(
            bench_docker_run(
                "docker_run_c_min",
                ["/bench/min", "sige-app:latest"],
                f"{c_bin}:/bench/min:ro",
                rows,
            )
        )

    vmrss_after = subprocess.check_output(
        ["docker", "exec", "sige-api-server", "sh", "-c", "grep VmRSS /proc/1/status | awk '{print $2}'"],
        text=True,
    ).strip()

    with open(os.path.join(OUT_DIR, "raw_http_docker.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["benchmark", "iter", "wall_ms", "mem_peak_mb"])
        w.writerows(rows)

    out = {
        "daemon_vmrss_before_kb": int(vmrss_before),
        "daemon_vmrss_after_kb": int(vmrss_after),
        "summaries": summaries,
    }
    with open(os.path.join(OUT_DIR, "summary_http_docker.json"), "w") as f:
        json.dump(out, f, indent=2)
    print(json.dumps(out, indent=2))


if __name__ == "__main__":
    main()
