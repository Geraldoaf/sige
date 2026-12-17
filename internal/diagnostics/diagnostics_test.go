package diagnostics

import (
	"strings"
	"testing"
)

func TestAnalyze_CCPPCompile(t *testing.T) {
	tests := []struct {
		name     string
		locale   string
		compile  string
		files    map[string]string
		wantCode string
		wantLine int
		wantSub  string
	}{
		{
			name:   "missing semicolon adjusted to previous line pt-BR",
			locale: "pt-BR",
			compile: `/workspace/solution.c: In function 'main':
/workspace/solution.c:5:5: error: expected ';' before 'return'`,
			files: map[string]string{
				"solution.c": "#include <stdio.h>\nint main() {\n    int x = 10\n    \n    return 0;\n}",
			},
			wantCode: "missing_semicolon",
			wantLine: 3,
			wantSub:  "Linha 3: falta um ';'",
		},
		{
			name:   "missing semicolon same line en",
			locale: "en",
			compile: `/workspace/solution.c:3:20: error: expected ';' before 'return'`,
			files: map[string]string{
				"solution.c": "#include <stdio.h>\nint main() {\n    int x = 10 return 0;\n}",
			},
			wantCode: "missing_semicolon",
			wantLine: 3,
			wantSub:  "Line 3: missing ';'",
		},
		{
			name:   "GCC 12 unicode quotes missing semicolon pt-BR",
			locale: "pt-BR",
			compile: `/workspace/solution.c:3:21: error: expected ‘,’ or ‘;’ before ‘return’`,
			files: map[string]string{
				"solution.c": "#include <stdio.h>\nint main() {\n    int x = 10 return 0;\n}",
			},
			wantCode: "missing_semicolon",
			wantLine: 3,
			wantSub:  "Linha 3: falta um ';'",
		},
		{
			name:     "undeclared identifier pt-BR",
			locale:   "pt-BR",
			compile:  `/workspace/solution.c:4:5: error: 'soma' undeclared (first use in this function)`,
			wantCode: "undeclared_identifier",
			wantLine: 4,
			wantSub:  "Linha 4: 'soma' não foi declarado",
		},
		{
			name:     "missing closing brace en",
			locale:   "en",
			compile:  `/workspace/solution.cpp:10:1: error: expected declaration or statement at end of input`,
			wantCode: "missing_closing_brace",
			wantLine: 10,
			wantSub:  "Line 10: missing closing brace '}'",
		},
		{
			name:     "undefined reference to main",
			locale:   "pt-BR",
			compile:  `/usr/bin/ld: /lib/crt1.o: in function '_start': undefined reference to 'main'`,
			wantCode: "missing_main",
			wantLine: 0,
			wantSub:  "Falta a função principal 'main'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := Analyze(Input{
				Language:      "c",
				Locale:        tt.locale,
				Verdict:       "CE",
				CompileOutput: tt.compile,
				Files:         tt.files,
			})
			if len(diags) == 0 {
				t.Fatalf("expected diagnostics, got empty")
			}
			d := diags[0]
			if d.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", d.Code, tt.wantCode)
			}
			if d.Line != tt.wantLine {
				t.Errorf("Line = %d, want %d", d.Line, tt.wantLine)
			}
			if !strings.Contains(d.Message, tt.wantSub) {
				t.Errorf("Message = %q, want substring %q", d.Message, tt.wantSub)
			}
			if strings.Contains(d.File, "/workspace") {
				t.Errorf("File leaked internal path: %q", d.File)
			}
		})
	}
}

func TestAnalyze_CCPPWarningsAndCascade(t *testing.T) {
	compile := `/workspace/solution.c:2:9: warning: unused variable 'x' [-Wunused-variable]
/workspace/solution.c:3:1: error: 'a' undeclared
/workspace/solution.c:3:1: error: 'a' undeclared
/workspace/solution.c:4:1: error: 'b' undeclared
/workspace/solution.c:5:1: error: 'c' undeclared
/workspace/solution.c:6:1: error: 'd' undeclared`

	diags := Analyze(Input{
		Language:      "c",
		Locale:        "pt-BR",
		Verdict:       "CE",
		CompileOutput: compile,
	})
	if len(diags) != 4 {
		t.Fatalf("expected 1 warning + 3 deduplicated errors = 4 diagnostics, got %d: %+v", len(diags), diags)
	}
}

func TestAnalyze_CCPPExecutionMemory(t *testing.T) {
	tests := []struct {
		name     string
		locale   string
		exitCode int
		stderr   string
		wantCode string
		wantLine int
		wantSub  string
	}{
		{
			name:     "ASan double free pt-BR",
			locale:   "pt-BR",
			exitCode: 1,
			stderr: `==12==ERROR: AddressSanitizer: attempting double-free on 0x602000000010 in thread T0:
    #0 0x7f1234 in __interceptor_free ../../../../src/libsanitizer/asan/asan_malloc_linux.cpp:52
    #1 0x401156 in main /workspace/solution.c:14:5`,
			wantCode: "double_free",
			wantLine: 14,
			wantSub:  "Linha 14: 'free' usado 2 vezes no mesmo ponteiro",
		},
		{
			name:     "ASan buffer overflow en",
			locale:   "en",
			exitCode: 1,
			stderr: `==12==ERROR: AddressSanitizer: heap-buffer-overflow on address 0x602000000014
    #0 0x401188 in main /workspace/solution.c:9:12`,
			wantCode: "buffer_overflow",
			wantLine: 9,
			wantSub:  "Line 9: out-of-bounds memory access",
		},
		{
			name:     "ASan C++ demangled signature with spaces pt-BR",
			locale:   "pt-BR",
			exitCode: 1,
			stderr: `==15==ERROR: AddressSanitizer: heap-buffer-overflow on address 0x602000000014
    #0 0x55e426200188 in gravar(int*, int) /workspace/solution.cpp:5`,
			wantCode: "buffer_overflow",
			wantLine: 5,
			wantSub:  "Linha 5: acesso de memória indevido",
		},
		{
			name:     "LSan memory leak real case 47",
			locale:   "pt-BR",
			exitCode: 1,
			stderr: `==9==ERROR: LeakSanitizer: detected memory leaks
Direct leak of 64 byte(s) in 1 object(s) allocated from:
    #0 0x7f860e77d9cf in __interceptor_malloc ../../../../src/libsanitizer/lsan/lsan_interceptors.cpp:75
    #1 0x555555555169 in aloca_memoria_orfa /workspace/solution.c:10:26`,
			wantCode: "memory_leak",
			wantLine: 10,
			wantSub:  "Linha 10: memória alocada com 'malloc'/'new' não foi liberada",
		},
		{
			name:     "glibc double free without ASan",
			locale:   "pt-BR",
			exitCode: 134,
			stderr:   `free(): double free detected in tcache 2`,
			wantCode: "double_free",
			wantLine: 0,
			wantSub:  "'free' usado 2 vezes",
		},
		{
			name:     "SIGSEGV signal fallback",
			locale:   "en",
			exitCode: 139,
			stderr:   "",
			wantCode: "segfault",
			wantLine: 0,
			wantSub:  "Invalid memory access",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := Analyze(Input{
				Language: "c",
				Locale:   tt.locale,
				Verdict:  "RE",
				ExitCode: tt.exitCode,
				Stderr:   tt.stderr,
			})
			if len(diags) == 0 {
				t.Fatalf("expected diagnostics, got empty")
			}
			d := diags[0]
			if d.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", d.Code, tt.wantCode)
			}
			if d.Line != tt.wantLine {
				t.Errorf("Line = %d, want %d", d.Line, tt.wantLine)
			}
			if !strings.Contains(d.Message, tt.wantSub) {
				t.Errorf("Message = %q, want substring %q", d.Message, tt.wantSub)
			}
		})
	}
}

func TestAnalyze_Python(t *testing.T) {
	tests := []struct {
		name     string
		locale   string
		stderr   string
		wantCat  Category
		wantCode string
		wantFile string
		wantLine int
		wantSub  string
	}{
		{
			name:   "SyntaxError missing colon pt-BR",
			locale: "pt-BR",
			stderr: `  File "/workspace/main.py", line 3
    if x > 0
            ^
SyntaxError: expected ':'`,
			wantCat:  CategorySyntax,
			wantCode: "missing_colon",
			wantFile: "main.py",
			wantLine: 3,
			wantSub:  "Linha 3: falta ':'",
		},
		{
			name:   "IndentationError en",
			locale: "en",
			stderr: `  File "/workspace/main.py", line 4
    print(x)
    ^
IndentationError: expected an indented block after 'if' statement on line 3`,
			wantCat:  CategorySyntax,
			wantCode: "indentation_error",
			wantFile: "main.py",
			wantLine: 4,
			wantSub:  "Line 4: indentation error",
		},
		{
			name:   "NameError multifile",
			locale: "pt-BR",
			stderr: `Traceback (most recent call last):
  File "/workspace/main.py", line 2, in <module>
    calcular()
  File "/workspace/lib/helper.py", line 7, in calcular
    return total + 1
NameError: name 'total' is not defined`,
			wantCat:  CategoryType,
			wantCode: "name_not_defined",
			wantFile: "lib/helper.py",
			wantLine: 7,
			wantSub:  "Linha 7: 'total' não foi definido",
		},
		{
			name:   "EOFError online judge",
			locale: "pt-BR",
			stderr: `Traceback (most recent call last):
  File "/workspace/main.py", line 1, in <module>
    n = int(input())
EOFError: EOF when reading a line`,
			wantCat:  CategoryRuntime,
			wantCode: "eof_error",
			wantFile: "main.py",
			wantLine: 1,
			wantSub:  "'input()' tentou ler dados",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := Analyze(Input{
				Language: "python",
				Locale:   tt.locale,
				Verdict:  "RE",
				ExitCode: 1,
				Stderr:   tt.stderr,
			})
			if len(diags) == 0 {
				t.Fatalf("expected diagnostics, got empty")
			}
			d := diags[0]
			if d.Category != tt.wantCat {
				t.Errorf("Category = %q, want %q", d.Category, tt.wantCat)
			}
			if d.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", d.Code, tt.wantCode)
			}
			if d.File != tt.wantFile {
				t.Errorf("File = %q, want %q", d.File, tt.wantFile)
			}
			if d.Line != tt.wantLine {
				t.Errorf("Line = %d, want %d", d.Line, tt.wantLine)
			}
			if !strings.Contains(d.Message, tt.wantSub) {
				t.Errorf("Message = %q, want substring %q", d.Message, tt.wantSub)
			}
		})
	}
}

func TestAnalyze_BashAndResources(t *testing.T) {
	diags := Analyze(Input{
		Language: "bash",
		Locale:   "pt-BR",
		Verdict:  "RE",
		ExitCode: 127,
		Stderr:   "/workspace/script.sh: line 5: foobar: command not found",
	})
	if len(diags) != 1 || diags[0].Code != "command_not_found" || diags[0].Line != 5 {
		t.Fatalf("unexpected bash diagnostics: %+v", diags)
	}

	tle := Analyze(Input{
		Language:        "c",
		Locale:          "en",
		Verdict:         "TLE",
		LimitTimeoutSec: 2,
	})
	if len(tle) != 1 || tle[0].Code != "time_limit_exceeded" || !strings.Contains(tle[0].Message, "2s") {
		t.Fatalf("unexpected TLE diagnostics: %+v", tle)
	}

	fo := Analyze(Input{
		Language: "c",
		Locale:   "pt-BR",
		Verdict:  "FO",
		ExitCode: 159,
	})
	if len(fo) != 1 || fo[0].Code != "forbidden_operation" {
		t.Fatalf("unexpected FO diagnostics: %+v", fo)
	}
}
