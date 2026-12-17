package api

import (
	"encoding/base64"
	"errors"
	"path/filepath"
	"sige/internal/sandbox"
	"strings"
)

// CompilationError é um alias para sandbox.CompilationError garantindo compatibilidade retroativa.
type CompilationError = sandbox.CompilationError

func isSafeFilename(name string) bool {
	return sandbox.IsSafeFilename(name)
}

func compileSource(language, hostWd, sandboxSourcePath, sandboxBinaryPath string) error {
	return sandbox.CompileSource(language, hostWd, sandboxSourcePath, sandboxBinaryPath)
}

// prepareWorkspace prepara o diretório efêmero delegando para sandbox.PrepareWorkspace.
func prepareWorkspace(req *ExecuteRequest, execID string) (command string, args []string, workspace string, compileOutput string, cleanup func(), err error) {
	if req.Filename != "" && !isSafeFilename(req.Filename) && !sandbox.IsSafeRelativePath(req.Filename) {
		return "", nil, "", "", nil, errors.New("Invalid filename in 'filename'")
	}

	spec := sandbox.WorkspaceSpec{
		Language:     req.Language,
		Files:        req.Files,
		Filename:     req.Filename,
		Code:         req.Code,
		FileBase64:   req.FileBase64,
		CompileFlags: req.GetCompileFlags(),
		AutoSanitize: req.AutoSanitize,
		ExecID:       execID,
	}

	res, err := sandbox.PrepareWorkspace(spec)
	if err != nil {
		return "", nil, "", "", nil, err
	}

	return res.Command, res.Args, res.HostWd, res.CompileOutput, res.Cleanup, nil
}

// extractSourceFilesMap extrai o mapa caminhoRelativo -> conteúdo dos arquivos submetidos para uso em heurísticas de diagnóstico.
func extractSourceFilesMap(req *ExecuteRequest) map[string]string {
	if req == nil {
		return nil
	}
	files := make(map[string]string)
	if len(req.Files) > 0 {
		for _, f := range req.Files {
			normName := filepath.ToSlash(strings.TrimSpace(f.Name))
			if normName == "" {
				continue
			}
			if f.Content != "" {
				files[normName] = f.Content
			} else if f.ContentBase64 != "" {
				if decoded, err := base64.StdEncoding.DecodeString(f.ContentBase64); err == nil {
					files[normName] = string(decoded)
				}
			}
		}
		return files
	}
	name := sandbox.ResolveDefaultFilename(strings.ToLower(strings.TrimSpace(req.Language)), req.Filename)
	if req.Code != "" {
		files[name] = req.Code
	} else if req.FileBase64 != "" {
		if decoded, err := base64.StdEncoding.DecodeString(req.FileBase64); err == nil {
			files[name] = string(decoded)
		}
	}
	return files
}
