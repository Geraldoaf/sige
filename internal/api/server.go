package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/time/rate"

	"sige/internal/api/handlers"
	"sige/internal/api/middleware"
	"sige/internal/api/presenter"
	"sige/internal/auth"
	"sige/internal/config"
	"sige/internal/constants"
	"sige/internal/sandbox"
)

const (
	maxPayloadBytes = constants.DefaultMaxPayloadMB << 20 // Padrão de 10MB
	defaultStateDir = "/var/lib/sige"
)

var (
	defaultKeyProvider = auth.NewFileKeyProvider(stateDir(), os.Getenv("SIGE_ALLOW_UNAUTHENTICATED") == "true")

	configMu     sync.RWMutex
	cachedConfig *config.DefaultConfig
)

// SetConfig armazena em cache a configuração padrão do servidor para evitar I/O por requisição.
func SetConfig(cfg config.DefaultConfig) {
	configMu.Lock()
	c := cfg
	cachedConfig = &c
	configMu.Unlock()
}

// ReloadConfig lê e resolve a configuração a partir do disco/ambiente e atualiza o cache.
func ReloadConfig(path string) (config.DefaultConfig, error) {
	cfg, err := config.Resolve(path)
	if err != nil {
		return cfg, err
	}
	SetConfig(cfg)
	return cfg, nil
}

// ResetConfigCache limpa o cache de configuração (útil em testes).
func ResetConfigCache() {
	configMu.Lock()
	cachedConfig = nil
	configMu.Unlock()
}

func getConfig() (config.DefaultConfig, error) {
	configMu.RLock()
	if cachedConfig != nil {
		cfg := *cachedConfig
		configMu.RUnlock()
		return cfg, nil
	}
	configMu.RUnlock()
	return config.Resolve("config.json")
}

// stateDir retorna o diretório de estado do servidor.
func stateDir() string {
	if d := strings.TrimSpace(os.Getenv("SIGE_STATE_DIR")); d != "" {
		return d
	}
	return defaultStateDir
}

// loadAPIKey retorna a chave ativa delegando para o KeyProvider.
func loadAPIKey() string {
	return defaultKeyProvider.ResolveKey()
}

// announceAPIKey exibe no log a forma de autenticação ativa no início do servidor.
func announceAPIKey() {
	key := defaultKeyProvider.ResolveKey()

	if key == "" {
		if os.Getenv("SIGE_ALLOW_UNAUTHENTICATED") == "true" {
			log.Println("[SIGE] Authentication disabled (SIGE_ALLOW_UNAUTHENTICATED=true)")
		} else {
			log.Println("[SIGE] WARNING: no API key configured.")
		}
		return
	}

	if defaultKeyProvider.IsGenerated() {
		fmt.Fprintf(os.Stdout, "[SIGE]   Generated X-API-Key: %s\n", key)
	} else {
		log.Println("[SIGE] API authentication enabled (X-API-Key configured)")
	}
}

// trustedProxies retorna os IPs de proxies confiáveis a partir de SIGE_TRUSTED_PROXIES.
func trustedProxies() []string {
	raw := os.Getenv("SIGE_TRUSTED_PROXIES")
	if raw == "" {
		return nil
	}
	var proxies []string
	for _, p := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(p); t != "" {
			proxies = append(proxies, t)
		}
	}
	return proxies
}

// Bridges para retrocompatibilidade com server_extended_test.go:
func securityHeaders(next http.HandlerFunc) http.HandlerFunc {
	mw := middleware.SecurityHeaders(next)
	return mw.ServeHTTP
}

func realIP(r *http.Request, proxies []string) string {
	remoteIP, _, _ := net.SplitHostPort(r.RemoteAddr)
	if remoteIP == "" {
		remoteIP = r.RemoteAddr
	}
	for _, proxy := range proxies {
		if remoteIP == strings.TrimSpace(proxy) {
			if ip := r.Header.Get("X-Real-IP"); ip != "" {
				return ip
			}
		}
	}
	return remoteIP
}

func rateLimitMiddleware(proxies []string) func(http.HandlerFunc) http.HandlerFunc {
	cfg, _ := config.Resolve("config.json")
	limiter := middleware.NewIPRateLimiterConfigurable(cfg.RateLimitEnabled, rate.Limit(cfg.RateLimitRPS), cfg.RateLimitBurst, proxies).WithMaxEntries(cfg.RateLimitMaxEntries)
	return func(next http.HandlerFunc) http.HandlerFunc {
		mw := limiter.Middleware()(next)
		return mw.ServeHTTP
	}
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	mw := middleware.AuthMiddleware(defaultKeyProvider)(next)
	return mw.ServeHTTP
}

// StartServer inicia o servidor HTTP e configura o encadeamento de middlewares com graceful shutdown.
func StartServer(port string) {
	announceAPIKey()

	trusted := trustedProxies()
	cfg, err := ReloadConfig("config.json")
	if err != nil {
		log.Fatalf("[SIGE] Error resolving configuration: %v", err)
	}
	rateLimiter := middleware.NewIPRateLimiterConfigurable(cfg.RateLimitEnabled, rate.Limit(cfg.RateLimitRPS), cfg.RateLimitBurst, trusted).WithMaxEntries(cfg.RateLimitMaxEntries)
	defer rateLimiter.Close()
	if !cfg.RateLimitEnabled {
		log.Printf("[SIGE] IP Rate Limiter is DISABLED (SIGE_RATE_LIMIT_ENABLED=false)")
	} else {
		log.Printf("[SIGE] IP Rate Limiter configured: %d req/s, burst %d, max_entries %d", cfg.RateLimitRPS, cfg.RateLimitBurst, cfg.RateLimitMaxEntries)
	}

	authMW := middleware.AuthMiddleware(defaultKeyProvider)

	mux := http.NewServeMux()

	// Rotas Públicas
	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/health", handlers.HandleHealth)
	mux.HandleFunc("/ready", handlers.HandleReady)

	// Rotas Autenticadas
	mux.Handle("/languages", authMW(http.HandlerFunc(handlers.HandleLanguages)))
	mux.Handle("/capacity", authMW(http.HandlerFunc(handlers.HandleCapacity)))
	mux.Handle("/metrics", authMW(http.HandlerFunc(handlers.HandleMetrics)))
	mux.Handle("/validate", authMW(http.HandlerFunc(handlers.HandleValidate)))
	mux.Handle("/execute", authMW(http.HandlerFunc(handleExecute)))

	rootHandler := middleware.SecurityHeaders(rateLimiter.Middleware()(mux))

	addr := port
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}

	writeTimeout := time.Duration(cfg.CeilingTimeoutSec*4+15) * time.Second
	if writeTimeout < 60*time.Second {
		writeTimeout = 60 * time.Second
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           rootHandler,
		ReadHeaderTimeout: 3 * time.Second,  // Proteção contra ataques Slowloris
		ReadTimeout:       10 * time.Second, // Timeout de leitura de body
		WriteTimeout:      writeTimeout,     // Derivado de CeilingTimeoutSec com margem para multi_evaluation e fila
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errChan := make(chan error, 1)
	go func() {
		log.Printf("[SIGE] HTTP server listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		log.Fatalf("[SIGE] Fatal HTTP server error: %v", err)
	case <-ctx.Done():
		log.Println("[SIGE] Shutdown signal received. Gracefully shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("[SIGE] Error during shutdown: %v", err)
		}
	}
}

// HandleHome expõe o handler da rota raiz para testes.
func HandleHome(w http.ResponseWriter, r *http.Request) {
	handleHome(w, r)
}

// HandleExecute expõe o handler de execução para testes.
func HandleExecute(w http.ResponseWriter, r *http.Request) {
	handleExecute(w, r)
}

// handleHome processa requisições para a rota raiz (compatibilidade).
func handleHome(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "API SIGE - Running in API mode")
}

// handleExecute valida a requisição, prepara o workspace e executa o código no sandbox.
func handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		presenter.RenderError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "HTTP method not allowed", nil)
		return
	}

	defaultCfg, err := getConfig()
	if err != nil {
		log.Printf("[SIGE] Error resolving configuration: %v", err)
		presenter.RenderError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Internal server error: configuration failure", nil)
		return
	}

	payloadLimitMB := defaultCfg.MaxPayloadMB
	if payloadLimitMB <= 0 {
		payloadLimitMB = constants.DefaultMaxPayloadMB
	}
	payloadLimitBytes := int64(payloadLimitMB) << 20

	// Limite de payload configurável
	r.Body = http.MaxBytesReader(w, r.Body, payloadLimitBytes)

	var req ExecuteRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		if err.Error() == "http: request body too large" {
			presenter.RenderError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", fmt.Sprintf("Request payload too large (max %dMB)", payloadLimitMB), nil)
			return
		}
		presenter.RenderError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request JSON: "+err.Error(), nil)
		return
	}

	apiMode := strings.ToLower(strings.TrimSpace(req.Mode))
	if apiMode == "" {
		apiMode = strings.ToLower(strings.TrimSpace(defaultCfg.APIMode))
		if apiMode == "" {
			apiMode = "interpreter"
		}
	}
	if err := validateRequest(&req, apiMode); err != nil {
		presenter.RenderError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	resolvedMem, resolvedCPU, resolvedTimeout, resolvedTmpLimit, resolvedFileSize, resolvedOpenFiles := resolveLimits(&req, &defaultCfg, apiMode)

	randomBytes := make([]byte, 6)
	_, _ = rand.Read(randomBytes)
	execID := fmt.Sprintf("exec-%d-%s", time.Now().UnixNano(), hex.EncodeToString(randomBytes))

	command, args, workspace, compileOutput, cleanup, err := prepareWorkspace(&req, execID)
	if err != nil {
		if errors.Is(err, sandbox.ErrAtCapacity) {
			w.Header().Set("Retry-After", "30")
			handlers.RecordExecution("IE")
			presenter.RenderError(w, http.StatusServiceUnavailable, "AT_CAPACITY", "Server at capacity: too many sandboxes running, retry shortly.", map[string]any{
				"verdict": VerdictIE,
			})
			return
		}

		var compErr *CompilationError
		if errors.As(err, &compErr) {
			resResult := "FAIL"
			total := 1
			if apiMode == "multi_evaluation" {
				total = len(req.TestCases)
			}
			response := ExecuteResponse{
				Mode:          apiMode,
				Result:        resResult,
				Verdict:       VerdictCE,
				ErrorType:     "compilation_error",
				PassedCount:   0,
				TotalCount:    total,
				CompileOutput: compErr.Stderr,
				Execution: &GraderExecution{
					Stderr: compErr.Stderr,
					Status: "compilation_error",
				},
			}
			if defaultCfg.EducationMode {
				diags := buildCompileDiagnostics(&req, extractSourceFilesMap(&req), defaultCfg.EducationLang, compErr.Stderr)
				response.Diagnostics = diags
				response.Execution.Diagnostics = diags
			}
			presenter.RenderJSON(w, http.StatusOK, response)
			handlers.RecordExecution("CE")
			return
		}
		log.Printf("[SIGE] Error preparing workspace: %v", err)
		handlers.RecordExecution("IE")
		presenter.RenderError(w, http.StatusInternalServerError, "WORKSPACE_ERROR", "Internal server error: failed to prepare execution workspace", map[string]any{
			"verdict": VerdictIE,
		})
		return
	}
	defer cleanup()
	hasAsan := req.AutoSanitize || sandbox.HasAddressSanitizer(req.GetCompileFlags())

	// Se SIGE_DETECT_LEAKS for false, suprime o LeakSanitizer forçando detect_leaks=0 e NÃO carrega ptrace no seccomp.
	// Se SIGE_DETECT_LEAKS for true, o LeakSanitizer roda ativamente com ptrace restrito no seccomp.
	injectSuppressLeaks := hasAsan && !defaultCfg.DetectLeaks
	allowLsanPtrace := hasAsan && defaultCfg.DetectLeaks
	var sandboxSeq atomic.Uint64
	runSandbox := func(stdinInput string) (sandbox.ExecutionResult, error) {
		cfg := sandbox.Config{
			Name:            fmt.Sprintf("sandbox-%s-%d", execID, sandboxSeq.Add(1)),
			Workspace:       workspace,
			MemoryMB:        resolvedMem,
			CPU:             resolvedCPU,
			TimeoutSec:      resolvedTimeout,
			TmpLimitMB:      resolvedTmpLimit,
			MaxFileSizeMB:   resolvedFileSize,
			MaxOpenFiles:    resolvedOpenFiles,
			PIDLimit:        defaultCfg.PIDLimit,
			MaxOutputBytes:  defaultCfg.MaxOutputBytes,
			Stdin:           stdinInput,
			EnableAsan:      injectSuppressLeaks,
			AllowLsanPtrace: allowLsanPtrace,
		}
		return sandbox.ExecuteContext(r.Context(), cfg, command, args)
	}

	var response ExecuteResponse
	switch apiMode {
	case "interpreter":
		response = runInterpreter(runSandbox, req.Stdin)
	case "single_evaluation":
		response = runSingleEvaluation(runSandbox, req.Stdin, req.ExpectedStdout)
	case "multi_evaluation":
		response = runMultiEvaluationContext(r.Context(), runSandbox, req.TestCases, defaultCfg.MaxConcurrentTestCases)
	}

	if compileOutput != "" {
		response.CompileOutput = compileOutput
	}

	if response.Verdict == "" {
		response.Verdict = DetermineVerdict(response.Result, response.ErrorType, response.Execution)
	}

	handlers.RecordExecution(response.Verdict)

	if response.ErrorType == "at_capacity" {
		w.Header().Set("Retry-After", "30")
		presenter.RenderError(w, http.StatusServiceUnavailable, "AT_CAPACITY", "Server at capacity: too many sandboxes running, retry shortly.", map[string]any{
			"verdict": VerdictIE,
		})
		return
	}
	if response.Verdict == VerdictIE {
		presenter.RenderError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error during code execution", map[string]any{
			"verdict": VerdictIE,
		})
		return
	}

	if defaultCfg.EducationMode {
		enrichExecuteResponseDiagnostics(&response, &req, extractSourceFilesMap(&req), defaultCfg.EducationLang)
	}

	presenter.RenderJSON(w, http.StatusOK, response)
}
