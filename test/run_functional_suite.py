#!/usr/bin/env python3
"""
run_functional_suite.py

Bateria funcional e de conformidade de vereditos via API HTTP (/execute).
Testa programas legítimos em C, C++, Python 3 e Bash cobrindo AC, WA, CE, RE, TLE,
além de um ensaio explícito de saturação controlada para o veredito IE.
"""

import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections import defaultdict
from concurrent.futures import ThreadPoolExecutor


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
OUT_JSON = os.path.join(os.path.dirname(__file__), "benchmarks", "results_functional.json")


def call_execute(payload, timeout=20):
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


CASES = [
    # --- C ---
    {
        "name": "c_ac_sum",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "5\n10 20 30 40 50\n",
        "expected_stdout": "150\n",
        "code": '#include <stdio.h>\nint main(void){int n,x,s=0;if(scanf("%d",&n)!=1)return 1;for(int i=0;i<n;i++){scanf("%d",&x);s+=x;}printf("%d\\n",s);return 0;}\n',
    },
    {
        "name": "c_ac_quicksort",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "6\n5 2 9 1 5 6\n",
        "expected_stdout": "1 2 5 5 6 9\n",
        "code": '#include <stdio.h>\n#include <stdlib.h>\nint cmp(const void*a,const void*b){return (*(int*)a-*(int*)b);}\nint main(void){int n,a[64];scanf("%d",&n);for(int i=0;i<n;i++)scanf("%d",&a[i]);qsort(a,n,sizeof(int),cmp);for(int i=0;i<n;i++)printf("%d%s",a[i],i+1==n?"\\n":" ");return 0;}\n',
    },
    {
        "name": "c_ac_multi_fib",
        "language": "c",
        "mode": "multi_evaluation",
        "expected_verdict": "AC",
        "test_cases": [
            {"stdin": "0\n", "expected_stdout": "0\n"},
            {"stdin": "1\n", "expected_stdout": "1\n"},
            {"stdin": "10\n", "expected_stdout": "55\n"},
        ],
        "code": '#include <stdio.h>\nint main(void){int n;scanf("%d",&n);long long a=0,b=1;for(int i=0;i<n;i++){long long t=a+b;a=b;b=t;}printf("%lld\\n",a);return 0;}\n',
    },
    {
        "name": "c_wa_off_by_one",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "3 4\n",
        "expected_stdout": "7\n",
        "code": '#include <stdio.h>\nint main(void){int a,b;scanf("%d %d",&a,&b);printf("%d\\n",a+b+1);return 0;}\n',
    },
    {
        "name": "c_wa_multi_case2",
        "language": "c",
        "mode": "multi_evaluation",
        "expected_verdict": "WA",
        "test_cases": [
            {"stdin": "2\n", "expected_stdout": "EVEN\n"},
            {"stdin": "3\n", "expected_stdout": "ODD\n"},
        ],
        "code": '#include <stdio.h>\nint main(void){int n;scanf("%d",&n);printf("EVEN\\n");return 0;}\n',
    },
    {
        "name": "c_ce_missing_semicolon",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "CE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <stdio.h>\nint main(void){printf("hi") return 0;}\n',
    },
    {
        "name": "c_ce_undeclared_var",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "CE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <stdio.h>\nint main(void){printf("%d\\n", undeclared_x);return 0;}\n',
    },
    {
        "name": "c_re_null_deref",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": 'int main(void){volatile int *p = 0; return *p;}\n',
    },
    {
        "name": "c_re_nonzero_exit",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <stdlib.h>\nint main(void){abort();}\n',
    },
    {
        "name": "c_tle_busy_loop",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": 'int main(void){volatile unsigned long long x=0;while(1){x++;}return (int)x;}\n',
    },
    {
        "name": "c_tle_sleep",
        "language": "c",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <unistd.h>\nint main(void){sleep(5);return 0;}\n',
    },
    # --- C++ ---
    {
        "name": "cpp_ac_vector_sort",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "4\n9 3 7 1\n",
        "expected_stdout": "1 3 7 9\n",
        "code": '#include <algorithm>\n#include <iostream>\n#include <vector>\nint main(){int n;std::cin>>n;std::vector<int> v(n);for(int&x:v)std::cin>>x;std::sort(v.begin(),v.end());for(int i=0;i<n;i++)std::cout<<v[i]<<(i+1==n?"\\n":" ");}\n',
    },
    {
        "name": "cpp_ac_prime",
        "language": "cpp",
        "mode": "multi_evaluation",
        "expected_verdict": "AC",
        "test_cases": [
            {"stdin": "2\n", "expected_stdout": "YES\n"},
            {"stdin": "15\n", "expected_stdout": "NO\n"},
            {"stdin": "17\n", "expected_stdout": "YES\n"},
        ],
        "code": '#include <iostream>\nint main(){int n;std::cin>>n;if(n<2){std::cout<<"NO\\n";return 0;}for(int d=2;d*d<=n;d++){if(n%d==0){std::cout<<"NO\\n";return 0;}}std::cout<<"YES\\n";}\n',
    },
    {
        "name": "cpp_ac_palindrome",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "arara\n",
        "expected_stdout": "PALINDROME\n",
        "code": '#include <algorithm>\n#include <iostream>\n#include <string>\nint main(){std::string s;std::cin>>s;std::string r=s;std::reverse(r.begin(),r.end());std::cout<<(s==r?"PALINDROME":"NO")<<"\\n";}\n',
    },
    {
        "name": "cpp_wa_wrong_formula",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "5 6\n",
        "expected_stdout": "30\n",
        "code": '#include <iostream>\nint main(){int a,b;std::cin>>a>>b;std::cout<<(a+b)<<"\\n";}\n',
    },
    {
        "name": "cpp_wa_format_precision",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "3 2\n",
        "expected_stdout": "1.50\n",
        "code": '#include <iostream>\nint main(){int a,b;std::cin>>a>>b;std::cout<<(a/b)<<"\\n";}\n',
    },
    {
        "name": "cpp_ce_syntax",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "CE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <iostream>\nint main(){std::cout << "err" << std::endl\nreturn 0;}\n',
    },
    {
        "name": "cpp_ce_type_mismatch",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "CE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <string>\nint main(){int x = std::string("abc"); return x;}\n',
    },
    {
        "name": "cpp_re_uncaught_exception",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <stdexcept>\nint main(){throw std::runtime_error("boom");}\n',
    },
    {
        "name": "cpp_re_out_of_range",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <vector>\nint main(){std::vector<int> v={1}; return v.at(5);}\n',
    },
    {
        "name": "cpp_tle_loop",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": 'int main(){volatile long long k=0;while(true){k++;}return 0;}\n',
    },
    {
        "name": "cpp_tle_sleep",
        "language": "cpp",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": '#include <chrono>\n#include <thread>\nint main(){std::this_thread::sleep_for(std::chrono::seconds(5));return 0;}\n',
    },
    # --- Python 3 ---
    {
        "name": "py_ac_sum",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "10 20 30\n",
        "expected_stdout": "60\n",
        "code": "import sys\nprint(sum(map(int, sys.stdin.read().split())))\n",
    },
    {
        "name": "py_ac_quicksort",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "8 3 5 1 9 2\n",
        "expected_stdout": "1 2 3 5 8 9\n",
        "code": "import sys\ndef qs(a):\n    if len(a) <= 1: return a\n    p = a[len(a)//2]\n    return qs([x for x in a if x < p]) + [x for x in a if x == p] + qs([x for x in a if x > p])\nnums = list(map(int, sys.stdin.read().split()))\nprint(' '.join(map(str, qs(nums))))\n",
    },
    {
        "name": "py_ac_multi_parity",
        "language": "python",
        "mode": "multi_evaluation",
        "expected_verdict": "AC",
        "test_cases": [
            {"stdin": "4\n", "expected_stdout": "EVEN\n"},
            {"stdin": "7\n", "expected_stdout": "ODD\n"},
        ],
        "code": "n = int(input().strip())\nprint('EVEN' if n % 2 == 0 else 'ODD')\n",
    },
    {
        "name": "py_wa_wrong_output",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "4 5\n",
        "expected_stdout": "20\n",
        "code": "a, b = map(int, input().split())\nprint(a + b)\n",
    },
    {
        "name": "py_wa_multi_case",
        "language": "python",
        "mode": "multi_evaluation",
        "expected_verdict": "WA",
        "test_cases": [
            {"stdin": "2\n", "expected_stdout": "4\n"},
            {"stdin": "3\n", "expected_stdout": "9\n"},
        ],
        "code": "n = int(input().strip())\nprint(n * 2)\n",
    },
    {
        "name": "py_re_zero_div",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "print(1 // 0)\n",
    },
    {
        "name": "py_re_syntax_runtime",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "raise ValueError('invalid state')\n",
    },
    {
        "name": "py_tle_loop",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "while True:\n    pass\n",
    },
    {
        "name": "py_tle_sleep",
        "language": "python",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "import time\ntime.sleep(5)\n",
    },
    # --- Bash ---
    {
        "name": "bash_ac_echo_sum",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "AC",
        "stdin": "12 30\n",
        "expected_stdout": "42\n",
        "code": "read a b\necho $((a + b))\n",
    },
    {
        "name": "bash_ac_multi",
        "language": "bash",
        "mode": "multi_evaluation",
        "expected_verdict": "AC",
        "test_cases": [
            {"stdin": "ana\n", "expected_stdout": "HELLO ana\n"},
            {"stdin": "bia\n", "expected_stdout": "HELLO bia\n"},
        ],
        "code": "read name\necho \"HELLO $name\"\n",
    },
    {
        "name": "bash_wa_mismatch",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "5\n",
        "expected_stdout": "10\n",
        "code": "read x\necho $((x + 1))\n",
    },
    {
        "name": "bash_wa_case",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "WA",
        "stdin": "ok\n",
        "expected_stdout": "OK\n",
        "code": "read s\necho \"$s\"\n",
    },
    {
        "name": "bash_re_exit_2",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "exit 2\n",
    },
    {
        "name": "bash_re_bad_cmd",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "RE",
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "nonexistent_command_xyz\n",
    },
    {
        "name": "bash_tle_loop",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "while :; do :; done\n",
    },
    {
        "name": "bash_tle_sleep",
        "language": "bash",
        "mode": "single_evaluation",
        "expected_verdict": "TLE",
        "timeout_sec": 1,
        "stdin": "",
        "expected_stdout": "0\n",
        "code": "sleep 5\n",
    },
]


def run_ie_test():
    def hold_slot(_):
        return call_execute(
            {
                "language": "python",
                "mode": "interpreter",
                "timeout_sec": 10,
                "code": "import time\ntime.sleep(6.2)\nprint('held')\n",
            },
            timeout=20,
        )

    with ThreadPoolExecutor(max_workers=8) as ex:
        futs = [ex.submit(hold_slot, i) for i in range(8)]
        time.sleep(0.8)
        st, body = call_execute(
            {
                "language": "python",
                "mode": "interpreter",
                "code": "print('overflow')\n",
            },
            timeout=15,
        )
        holders = [f.result()[0] for f in futs]

    err_obj = body.get("error", {}) if isinstance(body, dict) else {}
    details = err_obj.get("details", {}) if isinstance(err_obj, dict) else {}
    verdict = err_obj.get("verdict") or details.get("verdict") or body.get("verdict", "")
    err_code = err_obj.get("code", "")
    ok = (st == 503 and err_code == "AT_CAPACITY" and verdict == "IE")
    return {
        "name": "infra_ie_at_capacity",
        "language": "Infraestrutura (Pool)",
        "expected_verdict": "IE",
        "got_verdict": verdict,
        "http_status": st,
        "error_code": err_code,
        "holders_status": holders,
        "passed": ok,
    }


def main():
    os.makedirs(os.path.dirname(OUT_JSON), exist_ok=True)
    results = []
    agg = defaultdict(lambda: {"total": 0, "correct": 0})

    for case in CASES:
        payload = {
            "language": case["language"],
            "mode": case["mode"],
            "code": case["code"],
        }
        if "stdin" in case:
            payload["stdin"] = case["stdin"]
        if "expected_stdout" in case:
            payload["expected_stdout"] = case["expected_stdout"]
        if "test_cases" in case:
            payload["test_cases"] = case["test_cases"]
        if "timeout_sec" in case:
            payload["timeout_sec"] = case["timeout_sec"]

        st, body = call_execute(payload)
        got = ""
        if isinstance(body, dict):
            if body.get("mode") == "multi_evaluation":
                execs = body.get("execution") or []
                failed_idx = body.get("failed_test_index")
                if failed_idx is not None and 0 <= failed_idx < len(execs):
                    got = execs[failed_idx].get("verdict", "")
                elif body.get("total_count", 0) > 0 and body.get("passed_count") == body.get("total_count"):
                    got = "AC"
            else:
                got = body.get("verdict", "")
        passed = (st == 200 and got == case["expected_verdict"])
        results.append(
            {
                "name": case["name"],
                "language": case["language"],
                "mode": case["mode"],
                "expected_verdict": case["expected_verdict"],
                "got_verdict": got,
                "http_status": st,
                "passed": passed,
            }
        )
        key = (case["language"], case["expected_verdict"])
        agg[key]["total"] += 1
        if passed:
            agg[key]["correct"] += 1
        print(f"[{case['name']:24}] lang={case['language']:6} exp={case['expected_verdict']:3} got={got:3} ok={passed}")

    ie_res = run_ie_test()
    results.append(ie_res)
    print(f"[{ie_res['name']:24}] http={ie_res['http_status']} code={ie_res['error_code']} got={ie_res['got_verdict']} ok={ie_res['passed']}")

    summary_rows = []
    for (lang, exp_v), counts in agg.items():
        summary_rows.append(
            {
                "language": lang,
                "expected_verdict": exp_v,
                "programs": counts["total"],
                "correct": counts["correct"],
            }
        )
    summary_rows.append(
        {
            "language": ie_res["language"],
            "expected_verdict": "IE",
            "programs": 1,
            "correct": 1 if ie_res["passed"] else 0,
        }
    )

    total_progs = sum(r["programs"] for r in summary_rows)
    total_ok = sum(r["correct"] for r in summary_rows)

    out = {
        "total_programs": total_progs,
        "total_correct": total_ok,
        "summary": summary_rows,
        "cases": results,
    }
    with open(OUT_JSON, "w", encoding="utf-8") as f:
        json.dump(out, f, indent=2, ensure_ascii=False)

    print(f"\nTOTAL: {total_ok}/{total_progs}")
    return 0 if total_ok == total_progs else 1


if __name__ == "__main__":
    sys.exit(main())
