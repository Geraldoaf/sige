#!/usr/bin/env python3
"""
verify_education_diagnostics.py

Suíte de validação ponta a ponta via API HTTP (/execute) para o modo educacional
(SIGE_EDUCATION_MODE, SIGE_EDUCATION_LANG e auto_sanitize) usando instâncias
efêmeras da imagem Docker sige-app:latest.
"""

import json
import subprocess
import sys
import time
import urllib.error
import urllib.request


IMAGE = "sige-app:latest"


def start_container(name: str, port: int, extra_env: dict[str, str]):
    cmd = [
        "docker", "run", "--rm", "-d",
        "--name", name,
        "-p", f"127.0.0.1:{port}:8080",
        "--cap-add", "SYS_ADMIN",
        "--cap-add", "SETUID",
        "--cap-add", "SETGID",
        "--cap-add", "SETPCAP",
        "--security-opt", "apparmor=unconfined",
        "--security-opt", "seccomp=unconfined",
        "--security-opt", "no-new-privileges=false",
        "--cgroupns=private",
        "--init",
        "-e", "SIGE_ALLOW_UNAUTHENTICATED=true",
        "-e", "SIGE_RATE_LIMIT_ENABLED=false",
        "-e", "SIGE_MEMORY_MB=256",
        "-e", "SIGE_DETECT_LEAKS=true",
    ]
    for k, v in extra_env.items():
        cmd.extend(["-e", f"{k}={v}"])
    cmd.append(IMAGE)

    subprocess.run(cmd, check=True, stdout=subprocess.DEVNULL)

    url = f"http://127.0.0.1:{port}/ready"
    for _ in range(40):
        try:
            with urllib.request.urlopen(url, timeout=2) as resp:
                if resp.status == 200:
                    return
        except Exception:
            time.sleep(0.25)
    raise RuntimeError(f"Container {name} não ficou pronto em {url}")


def stop_container(name: str):
    subprocess.run(["docker", "rm", "-f", name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def call_execute(port: int, payload: dict) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        f"http://127.0.0.1:{port}/execute",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=25) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        return e.code, json.loads(raw)


def run_case(port: int, title: str, payload: dict, check_fn):
    status, body = call_execute(port, payload)
    print(f"\n=== {title} (HTTP {status}) ===")
    print(json.dumps(body, indent=2, ensure_ascii=False))
    check_fn(status, body)
    print(f"[PASS] {title}")


def main():
    containers = [
        ("sige-test-marathon", 18091, {"SIGE_EDUCATION_MODE": "false"}),
        ("sige-test-edu-pt", 18092, {"SIGE_EDUCATION_MODE": "true", "SIGE_EDUCATION_LANG": "pt-BR"}),
        ("sige-test-edu-en", 18093, {"SIGE_EDUCATION_MODE": "true", "SIGE_EDUCATION_LANG": "en"}),
    ]

    try:
        for name, port, env in containers:
            stop_container(name)
            start_container(name, port, env)

        # ------------------------------------------------------------------
        # PERFIL 1: Modo Maratona (SIGE_EDUCATION_MODE=false)
        # ------------------------------------------------------------------
        def check_marathon(status, body):
            assert status == 200
            assert body.get("verdict") == "CE"
            assert "diagnostics" not in body, "diagnostics não deve existir com education_mode=false"

        run_case(
            18091,
            "Perfil 1 - Maratona (education_mode=false): C sem ';'",
            {
                "language": "c",
                "code": "#include <stdio.h>\nint main() {\n    int x = 10\n    return 0;\n}\n",
            },
            check_marathon,
        )

        # ------------------------------------------------------------------
        # PERFIL 2: Modo Educacional pt-BR (SIGE_EDUCATION_MODE=true)
        # ------------------------------------------------------------------
        def check_c_semicolon_pt(status, body):
            assert status == 200
            assert body["verdict"] == "CE"
            d = body["diagnostics"][0]
            assert d["line"] == 3, f"esperado line 3, obteve {d}"
            assert d["code"] == "missing_semicolon"
            assert "Linha 3: falta um ';'" in d["message"]

        run_case(
            18092,
            "Perfil 2.1 - pt-BR: C falta ';' (heurística linha anterior)",
            {
                "language": "c",
                "code": "#include <stdio.h>\nint main() {\n    int x = 10\n    return 0;\n}\n",
            },
            check_c_semicolon_pt,
        )

        def check_c_double_free_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["line"] == 6, f"esperado line 6, obteve {d}"
            assert d["code"] == "double_free"
            assert "Linha 6: 'free' usado 2 vezes no mesmo ponteiro" in d["message"]

        run_case(
            18092,
            "Perfil 2.2 - pt-BR: C double-free com auto_sanitize=true",
            {
                "language": "c",
                "auto_sanitize": True,
                "code": "#include <stdlib.h>\nint main(void) {\n    int *p = malloc(sizeof(int));\n    *p = 10;\n    free(p);\n    free(p);\n    return 0;\n}\n",
            },
            check_c_double_free_pt,
        )

        def check_cpp_overflow_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["line"] == 3, f"esperado line 3, obteve {d}"
            assert d["code"] == "buffer_overflow"
            assert "acesso de memória indevido" in d["message"]

        run_case(
            18092,
            "Perfil 2.3 - pt-BR: C++ heap-buffer-overflow com auto_sanitize=true",
            {
                "language": "cpp",
                "auto_sanitize": True,
                "code": "#include <cstdlib>\nvoid gravar(int *v, int n) {\n    v[n] = 99;\n}\nint main() {\n    int *v = new int[3];\n    gravar(v, 3);\n    delete[] v;\n    return 0;\n}\n",
            },
            check_cpp_overflow_pt,
        )

        def check_c_leak_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["line"] == 3, f"esperado line 3, obteve {d}"
            assert d["code"] == "memory_leak"
            assert "não foi liberada" in d["message"]

        run_case(
            18092,
            "Perfil 2.4 - pt-BR: C memory leak (LSan) com auto_sanitize=true",
            {
                "language": "c",
                "auto_sanitize": True,
                "code": "#include <stdlib.h>\nint main(void) {\n    int *p = (int *)malloc(64);\n    p[0] = 42;\n    return 0;\n}\n",
            },
            check_c_leak_pt,
        )

        def check_c_segv_no_asan_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            assert body["execution"]["exit_code"] == 139
            d = body["diagnostics"][0]
            assert d["code"] == "segfault"

        run_case(
            18092,
            "Perfil 2.5 - pt-BR: C SIGSEGV sem auto_sanitize (modo maratona)",
            {
                "language": "c",
                "code": "int main(void) {\n    int *p = 0;\n    *p = 42;\n    return 0;\n}\n",
            },
            check_c_segv_no_asan_pt,
        )

        def check_py_syntax_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["line"] == 2
            assert d["code"] == "missing_colon"

        run_case(
            18092,
            "Perfil 2.6 - pt-BR: Python falta ':'",
            {
                "language": "python",
                "code": "x = 10\nif x > 5\n    print(x)\n",
            },
            check_py_syntax_pt,
        )

        def check_py_multifile_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["file"] == "util/calc.py"
            assert d["line"] == 2
            assert d["code"] == "name_not_defined"

        run_case(
            18092,
            "Perfil 2.7 - pt-BR: Python multi-arquivo NameError em util/calc.py",
            {
                "language": "python",
                "filename": "main.py",
                "files": [
                    {"name": "main.py", "content": "from util.calc import aplicar\nprint(aplicar(10))\n"},
                    {"name": "util/calc.py", "content": "def aplicar(v):\n    return v + taxa\n"},
                ],
            },
            check_py_multifile_pt,
        )

        def check_py_multieval_pt(status, body):
            assert status == 200
            assert "diagnostics" not in body["execution"][0]
            d1 = body["execution"][1]["diagnostics"][0]
            assert d1["line"] == 3
            assert d1["code"] == "index_out_of_range"

        run_case(
            18092,
            "Perfil 2.8 - pt-BR: Python multi_evaluation IndexError no caso 2",
            {
                "mode": "multi_evaluation",
                "language": "python",
                "code": "n = int(input())\narr = [10, 20]\nprint(arr[n])\n",
                "test_cases": [
                    {"stdin": "0\n", "expected_stdout": "10\n"},
                    {"stdin": "5\n", "expected_stdout": "99\n"},
                ],
            },
            check_py_multieval_pt,
        )

        def check_bash_pt(status, body):
            assert status == 200
            assert body["verdict"] == "RE"
            d = body["diagnostics"][0]
            assert d["line"] == 3
            assert d["code"] == "command_not_found"

        run_case(
            18092,
            "Perfil 2.9 - pt-BR: Bash comando não encontrado",
            {
                "language": "bash",
                "code": "#!/bin/bash\necho ok\ncomando_inexistente_123\n",
            },
            check_bash_pt,
        )

        # ------------------------------------------------------------------
        # PERFIL 3: Modo Educacional en (SIGE_EDUCATION_MODE=true)
        # ------------------------------------------------------------------
        def check_c_semicolon_en(status, body):
            assert status == 200
            d = body["diagnostics"][0]
            assert d["message"] == "Line 3: missing ';'"

        run_case(
            18093,
            "Perfil 3.1 - en: C missing ';'",
            {
                "language": "c",
                "code": "#include <stdio.h>\nint main() {\n    int x = 10\n    return 0;\n}\n",
            },
            check_c_semicolon_en,
        )

        def check_c_double_free_en(status, body):
            assert status == 200
            d = body["diagnostics"][0]
            assert d["message"] == "Line 6: 'free' called twice on the same pointer"

        run_case(
            18093,
            "Perfil 3.2 - en: C double-free with auto_sanitize=true",
            {
                "language": "c",
                "auto_sanitize": True,
                "code": "#include <stdlib.h>\nint main(void) {\n    int *p = malloc(sizeof(int));\n    *p = 10;\n    free(p);\n    free(p);\n    return 0;\n}\n",
            },
            check_c_double_free_en,
        )

        def check_py_index_en(status, body):
            assert status == 200
            d = body["diagnostics"][0]
            assert d["message"] == "Line 2: list index out of range"

        run_case(
            18093,
            "Perfil 3.3 - en: Python IndexError",
            {
                "language": "python",
                "code": "arr = [1, 2]\nprint(arr[9])\n",
            },
            check_py_index_en,
        )

        print("\nTODAS AS ASSERÇÕES PASSARAM COM SUCESSO!")
    finally:
        for name, _, _ in containers:
            stop_container(name)


if __name__ == "__main__":
    main()
