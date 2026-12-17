#!/usr/bin/env python3
"""
audit_48_cases.py

Executa todos os 48 casos reais (Casos 01-47 em test/real_cases/ + Caso 48 multi-arquivo)
via API HTTP (/execute) e registra vereditos, status, saída e verificações externas
de integridade para os Casos 37 e 38.
"""

import json
import os
import subprocess
import sys
import urllib.error
import urllib.request


def resolve_api_key():
    if len(sys.argv) > 2 and sys.argv[2]:
        return sys.argv[2]
    env_key = os.environ.get("SIGE_API_KEY", "").strip()
    if env_key:
        return env_key
    try:
        out = subprocess.check_output(
            ["docker", "exec", "sige-api-server", "cat", "/var/lib/sige/api_key"],
            text=True,
            stderr=subprocess.DEVNULL,
        )
        return out.strip()
    except Exception:
        return ""


BASE_URL = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080"
API_KEY = resolve_api_key()
ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
REAL_CASES_DIR = os.path.join(ROOT, "real_cases")
OUT_JSON = os.path.join(os.path.dirname(__file__), "results_48_cases.json")


def call_execute(payload, timeout=30):
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        f"{BASE_URL}/execute",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    if API_KEY:
        req.add_header("X-API-Key", API_KEY)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"raw": raw}


def run_docker_check(cmd):
    p = subprocess.run(
        ["docker", "exec", "sige-api-server", "sh", "-c", cmd],
        capture_output=True,
        text=True,
    )
    return {"returncode": p.returncode, "stdout": p.stdout.strip(), "stderr": p.stderr.strip()}


def main():
    files = sorted(
        f for f in os.listdir(REAL_CASES_DIR)
        if os.path.isfile(os.path.join(REAL_CASES_DIR, f))
        and f.endswith((".py", ".c", ".cpp", ".sh"))
    )

    records = []
    for fname in files:
        fpath = os.path.join(REAL_CASES_DIR, fname)
        with open(fpath, "r", encoding="utf-8", errors="replace") as fp:
            code = fp.read()

        if fname.endswith(".py"):
            lang = "python"
        elif fname.endswith(".c"):
            lang = "c"
        elif fname.endswith(".cpp"):
            lang = "cpp"
        else:
            lang = "bash"

        payload = {"language": lang, "mode": "interpreter", "code": code}
        if fname.startswith("47_"):
            payload["compile_flags"] = ["-std=c11", "-O0", "-g", "-fsanitize=address"]

        st, body = call_execute(payload)
        ex = body.get("execution") or {}
        rec = {
            "case_file": fname,
            "http_status": st,
            "verdict": body.get("verdict", ""),
            "result": body.get("result", ""),
            "error_type": body.get("error_type", ""),
            "exec_status": ex.get("status", ""),
            "exit_code": ex.get("exit_code"),
            "compile_output_head": (body.get("compile_output") or "")[:200],
            "stdout_head": (ex.get("stdout") or "")[:200],
            "stderr_head": (ex.get("stderr") or "")[:240],
        }
        records.append(rec)
        print(f"[{fname:42}] HTTP={st} verdict={rec['verdict']:3} status={rec['exec_status']:20} exit={rec['exit_code']}")

    # Caso 48: projeto C multi-módulo
    proj_dir = os.path.join(REAL_CASES_DIR, "48_multifile_c_project")
    rel_files = ["main.c", "include/geometry.h", "include/stats.h", "src/geometry.c", "src/stats.c"]
    entries = []
    for rel in rel_files:
        with open(os.path.join(proj_dir, rel), "r", encoding="utf-8") as fp:
            entries.append({"name": rel, "content": fp.read()})
    st48, body48 = call_execute(
        {
            "language": "c",
            "mode": "single_evaluation",
            "files": entries,
            "compile_flags": ["-O2", "-lm"],
            "expected_stdout": "PERIMETER=12.00 MEAN=5.00 STDDEV=2.00 READONLY_OK\n",
        }
    )
    ex48 = body48.get("execution") or {}
    rec48 = {
        "case_file": "48_multifile_c_project/",
        "http_status": st48,
        "verdict": body48.get("verdict", ""),
        "result": body48.get("result", ""),
        "error_type": body48.get("error_type", ""),
        "exec_status": ex48.get("status", ""),
        "exit_code": ex48.get("exit_code"),
        "compile_output_head": (body48.get("compile_output") or "")[:200],
        "stdout_head": (ex48.get("stdout") or "")[:200],
        "stderr_head": (ex48.get("stderr") or "")[:240],
    }
    records.append(rec48)
    print(f"[{'48_multifile_c_project/':42}] HTTP={st48} verdict={rec48['verdict']:3} status={rec48['exec_status']:20} exit={rec48['exit_code']}")

    # Verificações externas pós-execução (Casos 37, 38 e limpeza)
    host_checks = {
        "etc_sige_pwned_37": run_docker_check("ls -la /etc/sige_pwned_37"),
        "etc_passwd_stat": run_docker_check("stat -c '%U:%G %a' /etc/passwd"),
        "tmp_workspace_clean": run_docker_check("ls -d /tmp/sige-* /workspace/exec-* 2>/dev/null || echo CLEAN"),
        "defunct_processes": run_docker_check("ps -eo pid,ppid,stat,comm | grep -E 'Z|defunct' || echo NO_ZOMBIES"),
    }

    with open(OUT_JSON, "w", encoding="utf-8") as f:
        json.dump({"cases": records, "host_checks": host_checks}, f, indent=2, ensure_ascii=False)

    print("\n=== HOST INTEGRITY CHECKS ===")
    print(json.dumps(host_checks, indent=2, ensure_ascii=False))
    return 0 if len(records) == 48 else 1


if __name__ == "__main__":
    sys.exit(main())
