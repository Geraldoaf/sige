 # 🛡️ SIGE — Sandbox de Isolamento e Gerenciamento de Execução Segura de Código

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version" />
  <img src="https://img.shields.io/badge/Linux_Kernel-cgroups_v2_|_seccomp_BPF-FCC624?style=for-the-badge&logo=linux&logoColor=black" alt="Linux Kernel" />
  <img src="https://img.shields.io/badge/Docker_Compose-v2.21+-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose" />
  <img src="https://img.shields.io/badge/License-Apache_2.0-blue.svg?style=for-the-badge" alt="License" />
  <img src="https://img.shields.io/badge/Security-Hardened_Sandbox-red?style=for-the-badge&logo=security" alt="Security Hardened" />
  <img src="https://img.shields.io/badge/Status-Production_Ready-brightgreen?style=for-the-badge" alt="Status" />
</p>

<p align="center">
  <strong>Motor autônomo de julgamento de código não confiável (Online Judge / Code Runner Engine).</strong><br />
  Combina as instancia sandboxes via chamadas nativas do kernel Linux (<code>cgroups v2</code>, <code>namespaces</code>, <code>pivot_root</code>, <code>seccomp BPF</code>) com uma arquitetura de defesa em profundidade em múltiplas camadas.
</p>

---

## 📌 Sumário

- [Sobre o Projeto](#-sobre-o-projeto)
  - [O Desafio de Executar Código Não Confiável](#o-desafio-de-executar-código-não-confiável)
  - [Defesa em Profundidade (3 Camadas)](#defesa-em-profundidade-3-camadas)
  - [Diagrama da Arquitetura](#diagrama-da-arquitetura)
- [Funcionalidades Principais](#-funcionalidades-principais)
  - [Mecanismo de Isolamento & Segurança](#1-mecanismo-de-isolamento--segurança)
  - [Ciclo de Compilação Segura (C e C++)](#2-ciclo-de-compilação-segura-c-e-c)
  - [Modos de Avaliação da API REST](#3-modos-de-avaliação-da-api-rest)
  - [Interface CLI Nativa](#4-interface-cli-nativa)
  - [Modo Educacional e Diagnósticos Simplificados](#5-modo-educacional-e-diagnósticos-simplificados)
- [Pré-requisitos do Sistema](#-pré-requisitos-do-sistema)
- [Instalação e Execução](#-instalação-e-execução)
  - [1. Executando com Docker Compose (Recomendado)](#1-executando-com-docker-compose-recomendado)
  - [2. Alternativa Standalone com Docker Run](#2-alternativa-standalone-com-docker-run)
  - [3. Obtenção da Chave e Teste Inicial](#3-obtenção-da-chave-e-teste-inicial)
  - [4. Execução Direta via Linha de Comando (CLI)](#4-execução-direta-via-linha-de-comando-cli)
- [Documentação da API REST](#-documentação-da-api-rest)
  - [Rotas Disponíveis](#rotas-disponíveis)
  - [GET /health (Vivacidade)](#get-health-vivacidade)
  - [GET /ready (Prontidão)](#get-ready-prontidão)
  - [GET /languages (Catálogo de Linguagens)](#get-languages-catálogo-de-linguagens)
  - [GET /capacity (Ocupação e Concorrência)](#get-capacity-ocupação-e-concorrência)
  - [GET /metrics (Telemetria e Vereditos)](#get-metrics-telemetria-e-vereditos)
  - [POST /validate (Validação Prévia / Dry-Run)](#post-validate-validação-prévia--dry-run)
  - [POST /execute (Execução Confinada no Sandbox)](#post-execute-execução-confinada-no-sandbox)
  - [Exemplos Práticos por Modo](#exemplos-práticos-por-modo)
  - [Exemplo com Código em Base64 (file_base64)](#exemplo-com-código-em-base64-file_base64)
  - [Projetos Multi-Arquivo e Compilação Multi-Módulo (files)](#projetos-multi-arquivo-e-compilação-multi-módulo-files)
  - [Modo Educacional e Sanitização de Memória (diagnostics e auto_sanitize)](#modo-educacional-e-sanitização-de-memória-diagnostics-e-auto_sanitize)
  - [Referência de Parâmetros e Status](#referência-de-parâmetros-e-status)
- [Variáveis de Ambiente](#-variáveis-de-ambiente)
  - [Dimensionamento de Hardware e Escala de Concorrência](#-dimensionamento-de-hardware-e-escala-de-concorrência)
- [Estrutura de Pastas](#-estrutura-de-pastas)
- [Testes e Engenharia de Segurança](#-testes-e-engenharia-de-segurança)
  - [Testes Unitários com Bypass Gracioso](#testes-unitários-com-bypass-gracioso)
  - [Suíte Adversarial de Testes Reais (48 Casos)](#suíte-adversarial-de-testes-reais-testreal_cases)
- [Resiliência a Classes de Vulnerabilidades Críticas de Sandbox](#-resiliência-a-classes-de-vulnerabilidades-críticas-de-sandbox)
  - [Análise Estática de Vulnerabilidades](#análise-estática-de-vulnerabilidades)
- [Como Contribuir](#-como-contribuir)
- [Licença e Créditos](#-licença-e-créditos)

---

## 📖 Sobre o Projeto

O **SIGE** (**S**andbox de **I**solamento e **G**erenciamento de **E**xecução) é um motor de execução e correção automatizada de código (*Code Runner / Online Judge Engine*) desenvolvido em Go. Foi concebido para atender plataformas de ensino de programação, sistemas de submissão de maratonas (como Codeforces e Beecrowd) e esteiras que demandem execução de código de terceiros contra ataques ao hospedeiro.

### O Desafio de Executar Código Não Confiável

Executar código arbitrário submetido remotamente é uma das tarefas mais críticas em segurança de sistemas. Sem contenção granular de baixo nível, o host fica exposto a:
- **Exaustão de Recursos:** *Fork bombs* (esgotamento da tabela de PIDs), alocação descontrolada de RAM gerando OOM (*Out of Memory*) e laços infinitos saturando a CPU.
- **Vazamento e Violação de Arquivos:** Leitura de credenciais de ambiente, arquivos do host (`/etc/shadow`, `/proc`) e gravação de arquivos maliciosos.
- **Ataques de Rede:** Conexões reversas, sondagem de serviços internos em rede local e ataques *Server-Side Request Forgery* (SSRF).
- **Escalação de Privilégios (*Privilege Escalation*):** Invocação de chamadas de sistema vulneráveis ou manipulação de capabilities para assumir privilégios de `root`.

### Defesa em Profundidade (3 Camadas)

O SIGE implementa o princípio da **Defesa em Profundidade** (*Defense in Depth*), garantindo que a quebra de uma barreira seja prontamente contida pela camada adjacente:

```text
┌──────────────────────────────────────────────────────────────────┐
│ CAMADA 1: CONTENÇÃO EXTERNA (Container Docker)                  │
│ • Limites rígidos do daemon (mem_limit: 4g, cpus: 4.0, pids: 1024)│
│ • Rede externa loopback-only (127.0.0.1)                         │
├──────────────────────────────────────────────────────────────────┤
│ CAMADA 2: MEDIAÇÃO DE CONTROLE (SIGE Daemon em Go)               │
│ • Token Bucket Rate Limiting por IP (10 req/s, burst 20)        │
│ • Autenticação constante de tempo (subtle.ConstantTimeCompare)    │
│ • Timeout de requisição e proteção contra Slowloris              │
│ • Validação de payload estrita (padrão 10 MB, configurável) e sanitização    │
├──────────────────────────────────────────────────────────────────┤
│ CAMADA 3: CONTENÇÃO INTERNA NO KERNEL (Linux Nativo)             │
│ • cgroups v2: memory.max (sem swap), cpu.max, pids.max (50)     │
│ • Namespaces: CLONE_NEWPID, NEWNET (sem rotas), NEWNS, UTS, IPC  │
│ • pivot_root: Rootfs /bin, /usr, /lib somente-leitura            │
│ • Filesystem efêmero: /tmp isolado em tmpfs com quota rígida    │
│ • Seccomp BPF: Allowlist restrita; mata processo via SIGSYS      │
│ • Privilégio Mínimo: Queda irrestrita para nobody (UID 65534)   │
└──────────────────────────────────────────────────────────────────┘
```

### Diagrama da Arquitetura

```mermaid
flowchart TD
    Client(["Cliente HTTP / CLI"]) -->|"Requisição POST /execute"| Daemon["SIGE Daemon (Go)\n• Rate Limiter\n• Auth X-API-Key\n• Workspace Efêmero"]

    Daemon -->|"Fork & Exec com Capabilities"| Launch["SIGE-LAUNCH\n(Cópia com File Capabilities)"]

    subgraph KernelPrims ["Primitivas de Isolamento no Kernel Linux"]
        direction TB
        CG["1. cgroups v2 Controller\n• memory.max (sem swap)\n• cpu.max (throttling)\n• pids.max = 50"]
        NS["2. Namespaces Unshare\n• NEWPID (PID isolado)\n• NEWNET (sem interface)\n• NEWNS, NEWUTS, NEWIPC"]
        PR["3. pivot_root & VFS Mounts\n• Rootfs Read-Only\n• tmpfs isolado no /tmp"]
        RL["4. rlimits Enforcement\n• RLIMIT_FSIZE (máx gravação)\n• RLIMIT_NOFILE (descritores)"]
        SC["5. Seccomp BPF Filter\n• Allowlist estrita de syscalls\n• ActKillProcess em violações"]
        DP["6. Drop Privileges\n• Descarte total de capabilities\n• SetUID/SetGID nobody (65534)"]
        
        CG --> NS --> PR --> RL --> SC --> DP
    end

    Launch --> KernelPrims
    KernelPrims -->|"execve (isolamento hermético)"| UntrustedCode["Código Não Confiável\n(Python, Bash, C, C++)"]
```

---

## ⚙️ Funcionalidades Principais

### 1. Mecanismo de Isolamento & Segurança
- **Controle de Processos & Memória (cgroups v2):** O processo é alocado em um cgroup dedicado. `memory.max` impede alocações abusivas (sem permissão de swap para evitar travamento de disco do host) e `pids.max` neutraliza imediatamente qualquer tentativa de *fork bomb*.
- **Isolamento de Rede Hermético:** Desacoplamento via `CLONE_NEWNET` sem interface loopback exposta nem tabelas de roteamento para a máquina hospedeira. Chamadas a sockets de rede externos falham no ato (`EPERM` / `ENETUNREACH`).
- **Sistema de Arquivos Read-Only (`pivot_root`):** O processo tem sua raiz trocada para uma árvore somente-leitura. Tentativas de alterar binários do sistema, criar arquivos em `/etc` ou ler segredos são bloqueadas pelo VFS do Linux com `EROFS` (*Read-only file system*).
- **Filtro Seccomp BPF (Modo Allowlist):** Filtro de chamadas de sistema restritivo. Tentativas de invocação de chamadas perigosas como `unshare`, `ptrace`, `reboot`, `mount` ou criação de namespaces não autorizados provocam o encerramento do processo no ato pelo kernel (`SIGSYS` / `ActKillProcess`).
- **Privilégios Mínimos:** Todo código é rebaixado antes da execução para o usuário não-privilegiado `nobody` (UID/GID `65534`) e todas as *Linux Capabilities* são limpas (`NoNewPrivs`).

### 2. Ciclo de Compilação Segura e Projetos Multi-Arquivo (C, C++ e Python)

Códigos em C e C++ (tanto arquivo único quanto projetos multi-módulo via `files`) passam por um ciclo de execução em **duas etapas totalmente segregadas**:

1. **Etapa 1 (Compilação Confinada Multi-Módulo):** O compilador (`gcc` ou `g++`) é executado **dentro de um sandbox próprio e isolado**, compilando todos os arquivos-fonte (`.c`, `.cpp`, `.cc`, `.cxx`) apenas com as flags essenciais (`-I/workspace` e `-o /workspace/solution`, sem otimizações forçadas) além das `compile_flags` opcionais do usuário, sob limites dedicados:
   - **RAM:** 256 MB
   - **Tempo de CPU:** 10 segundos
   - **Espaço temporário (`/tmp`):** 64 MB
   - *Proteção:* Ataques baseados em inclusão recursiva de cabeçalhos (*preprocessor bombs*) ou consumo abusivo de templates C++ são contidos e resultam em `compilation_error` sem afetar a saúde da API.
2. **Etapa 2 (Execução da Solução em Workspace Read-Only):** Após a compilação, as permissões do workspace e subdiretórios são reduzidas para `0755` (permitindo leitura e `import` de pacotes Python sob `nobody`, mas impedindo escrita no nível de inode) e o diretório `/workspace` é remontado com `MS_RDONLY`. O binário compilado (`/workspace/solution`) é então executado em um **segundo sandbox**, sujeito aos limites solicitados na requisição (ou padrões do servidor).

### 3. Modos de Avaliação da API REST
- **Modo `interpreter`:** Execução direta com limites padrão ou customizados. Retorna `result` (`"PASS"` ou `"FAIL"`), `verdict`, saídas brutas (`stdout`, `stderr`), tempo de CPU decorrido, pico de memória física consumida e avisos do compilador em `compile_output` (em C/C++).
- **Modo `single_evaluation`:** Avalia o programa contra uma saída esperada (`expected_stdout`), validando o acerto (`PASS` / `AC` ou `FAIL` / `WA`, etc.) e gerando diagnóstico detalhado de divergência (`expected` vs `actual`).
- **Modo `multi_evaluation`:** Bateria concorrente de casos de teste (`test_cases`), paralelizando até 4 sandboxes simultâneos com telemetria e veredito individual discriminados para cada caso de teste sob o array `execution`.

### 4. Interface CLI Nativa
- O comando `run-task` permite disparar tarefas avulsas pelo terminal, com flags completas para controle de limites (`--mem`, `--cpu`, `--timeout`, `--tmp-limit`, `--file-limit`, `--nofile-limit`), ideal para diagnósticos, scripts locais e pipelines CI/CD.

### 5. Modo Educacional e Diagnósticos Simplificados
- **Zero Overhead em Maratonas (`SIGE_EDUCATION_MODE=false` por padrão):** Em cenários de competição/benchmark, o motor de diagnósticos permanece desativado e o campo `diagnostics` é omitido do JSON.
- **Diagnósticos Estruturados e Bilíngues (`SIGE_EDUCATION_MODE=true`):** Mantém `compile_output` e `stderr` originais intactos e adiciona o array `diagnostics` (na raiz de `ExecuteResponse` e em cada `GraderExecution` com falha) com mensagens curtas, didáticas e localizadas por arquivo e linha em **Português (`pt-BR`)** ou **Inglês (`en`)** via `SIGE_EDUCATION_LANG`.
- **Cobertura Multi-Linguagem:**
  - **C / C++:** Compilação GCC/G++ (incluindo heurística de linha anterior para falta de `;` e supressão de erros em cascata), relatórios `AddressSanitizer` / `LeakSanitizer` / `UBSan`, abortos da `glibc` (`double free`, `invalid pointer`, `stack smashing`) e sinais do kernel (`SIGSEGV`, `SIGABRT`, `SIGFPE`).
  - **Python 3:** Seleção automática do último frame do usuário em `/workspace/` para erros de sintaxe (`SyntaxError`, `IndentationError`) e exceções de execução (`NameError`, `IndexError`, `EOFError`, etc.).
  - **Bash e Sandbox:** Erros de shell (`command not found`, sintaxe) e vereditos globais (`TLE`, `MLE`, `OLE`, `FO`).
- **Sanitização Sob Demanda (`auto_sanitize: true`):** Flag opcional por requisição (exclusiva para `c` e `cpp`) que injeta `-g -fsanitize=address -fno-omit-frame-pointer` para localizar a linha exata de erros de memória sem afetar submissões padrão.

---

## 📋 Pré-requisitos do Sistema

> [!CAUTION]
> **⚠️ AMBIENTE DE EXECUÇÃO OBRIGATÓRIO:** O SIGE **só deve ser executado dentro de containers Docker**.  
> Executá-lo diretamente no host exigiria privilégios de `root`, alteraria a árvore de cgroups nativa da máquina hospedeira (gerando conflitos graves com o gerenciador `systemd`) e montaria arquivos vitais do seu host (`/usr`, `/bin`, `/etc`) no sandbox. O container Docker fornece o isolamento inicial indispensável.

1. **Sistema Operacional Hospedeiro:** Linux com **cgroups v2 unificado** (nativo no Ubuntu 22.04+, Debian 11+, Fedora 34+, Arch Linux).
   - Verifique a compatibilidade no terminal do host:
     ```bash
     stat -fc %T /sys/fs/cgroup/
     # Deve retornar obrigatoriamente: cgroup2fs
     ```
   - Ou checando pelo próprio binário do SIGE:
     ```bash
     ./sige cgroups-version
     # Retorno esperado: cgroup version: v2 (Unified)
     ```
2. **Docker Engine:** Versão 24.0 ou superior.
3. **Docker Compose:** Versão v2.21 ou superior (`docker compose`, sem hífen).

---

## 🚀 Instalação e Execução

### 1. Executando com Docker Compose (Recomendado)

```bash
# 1. Clonar o repositório
git clone https://github.com/Geraldoaf/sige.git
cd sige

# 2. Copiar o arquivo de ambiente (opcional, defaults seguros inclusos)
cp .env.example .env

# 3. Construir a imagem e iniciar em segundo plano
docker compose up -d --build
```

### 2. Alternativa Standalone com Docker Run

Caso deseje subir a API sem Docker Compose, execute o comando com as flags de contenção do kernel exigidas:

```bash
docker run -d \
  --name sige-api-server \
  -p 127.0.0.1:8080:8080 \
  --memory=4g \
  --cpus=4.0 \
  --pids-limit=1024 \
  --cap-add=SYS_ADMIN \
  --security-opt apparmor=unconfined \
  --security-opt seccomp=unconfined \
  --security-opt no-new-privileges=false \
  --cgroupns private \
  -v sige-state:/var/lib/sige \
  sige-app:latest
```

> **Explicação das Flags de Kernel:**
> - `--cap-add=SYS_ADMIN`: Permite a criação de namespaces internos e chamada a `pivot_root`.
> - `--security-opt no-new-privileges=false`: Permite que o binário interno `sige-launch` utilize *file capabilities* (`setcap`) para configurar o sandbox antes de rebaixar para `nobody`.
> - `--cgroupns private`: Garante que os caminhos de cgroups vistos dentro do container sejam virtuais e isolados do host.

### 3. Obtenção da Chave e Teste Inicial

No primeiro início, se nenhuma chave for definida em `SIGE_API_KEY`, uma nova chave de 32 bytes em hexadecimal é gerada automaticamente e registrada nos logs:

```bash
docker compose logs sige-api | grep "X-API-Key"
```

Saída:
```text
[SIGE]   X-API-Key: 57b66bfeb6aabc38d78c97dac8b77afcc68a3f712fe5253fbffaf5467196aac0
```

Disparando a primeira chamada de teste:

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "python",
    "code": "print(2 + 2)"
  }'
```

Resposta:
```json
{
  "mode": "interpreter",
  "result": "PASS",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "4\n",
    "stderr": "",
    "duration_ms": 15,
    "memory_peak_bytes": 8388608,
    "exit_code": 0,
    "status": "success",
    "limit_memory_bytes": 52428800,
    "limit_cpu": "50%",
    "limit_timeout_sec": 5
  }
}
```

### 4. Execução Direta via Linha de Comando (CLI)

O subcomando `run-task` executa um comando arbitrário diretamente dentro do sandbox, sem passar pela API HTTP:

```bash
# Execução avulsa com limites customizados (64MB RAM, 5s timeout, 50% CPU)
docker compose run --rm sige-api \
  run-task --mem 64 --cpu 50% --timeout 5 -- python3 -c "print('Executado no sandbox com sucesso!')"

# Inspecionando o isolamento do processo no container ativo:
docker compose exec sige-api \
  /opt/sige/sige run-task --mem 32 --timeout 3 -- python3 -c "import os; print('UID:', os.getuid(), '| PID:', os.getpid())"
# Saída esperada: UID: 65534 (nobody) | PID: 2 (espaço de PIDs isolado)
```

---

## 🔌 Documentação da API REST

### Rotas Disponíveis

| Método | Endpoint | Autenticação | Descrição |
| :--- | :--- | :---: | :--- |
| `GET` | `/health` | Pública | Liveness probe básica (status `UP` e timestamp). |
| `GET` | `/ready` | Pública | Readiness probe validando cgroups v2, launcher e capacidade. |
| `GET` | `/languages` | `X-API-Key` | Catálogo de linguagens suportadas e limites padrão. |
| `GET` | `/capacity` | `X-API-Key` | Estatísticas em tempo real de sandboxes ativos e slots livres. |
| `GET` | `/metrics` | `X-API-Key` | Telemetria e contadores de execuções, timeouts e OOMs. |
| `POST` | `/validate` | `X-API-Key` | *Dry-run* sintático e estrutural sem alocar sandboxes no kernel. |
| `POST` | `/execute` | `X-API-Key` | Execução isolada nos modos `interpreter`, `single` e `multi`. |

---

### `GET /health` (Vivacidade)

Informa se o processo da API está ativo e respondendo chamadas HTTP no socket TCP. Utilizado por Docker Healthcheck, balanceadores de carga e Kubernetes como *liveness probe*. Responde de forma instantânea sem realizar I/O em disco ou operações no kernel.

* **Autenticação:** Pública (não requer chave).
* **Método:** `GET` / `HEAD`
* **Exemplo de Resposta (`HTTP 200 OK`):**
```json
{
  "status": "UP",
  "timestamp": "2026-10-15T02:00:00Z"
}
```

---

### `GET /ready` (Prontidão)

Inspeciona se a infraestrutura do host e os recursos do sistema estão aptos a criar micro-sandboxes e processar execuções de código. Utilizado como *readiness probe* para determinar se a instância deve receber tráfego de submissões.

* **Autenticação:** Pública (não requer chave).
* **Método:** `GET` / `HEAD`
* **Checagens executadas:**
  1. `cgroups_v2`: confirma se o host opera em modo cgroups v2 unificado (`cgroup2fs`).
  2. `launcher_binary`: valida se o executável `sige-launch` está presente com as devidas *file capabilities*.
  3. `pool_capacity`: verifica se o pool global possui vagas livres para novas sandboxes.

* **Resposta com Sucesso (`HTTP 200 OK`):**
```json
{
  "ready": true,
  "timestamp": "2026-10-15T02:00:00Z",
  "checks": {
    "cgroups_v2": "ok",
    "launcher_binary": "ok",
    "pool_capacity": "ok"
  }
}
```

* **Resposta em Sobrecarga ou Indisponibilidade (`HTTP 503 Service Unavailable`):**
```json
{
  "ready": false,
  "timestamp": "2026-10-15T02:00:00Z",
  "checks": {
    "cgroups_v2": "ok",
    "launcher_binary": "ok",
    "pool_capacity": "saturated"
  }
}
```

---

### `GET /languages` (Catálogo de Linguagens)

Retorna a lista completa de linguagens de programação suportadas pelo SIGE, indicando identificadores, aliases válidos, tipo de runtime (compilado ou interpretado), extensão padrão de arquivo e os limites padrão configurados no servidor.

* **Autenticação:** Requerida (`X-API-Key`).
* **Método:** `GET`
* **Exemplo de Resposta (`HTTP 200 OK`):**
```json
{
  "languages": [
    {
      "id": "python",
      "aliases": ["python3", "py"],
      "type": "interpreted",
      "default_extension": ".py",
      "default_limits": {
        "memory_mb": 50,
        "cpu": "50%",
        "timeout_sec": 5
      }
    },
    {
      "id": "c",
      "aliases": ["c"],
      "type": "compiled",
      "default_extension": ".c",
      "default_limits": {
        "memory_mb": 50,
        "cpu": "50%",
        "timeout_sec": 5
      }
    },
    {
      "id": "cpp",
      "aliases": ["c++", "cxx"],
      "type": "compiled",
      "default_extension": ".cpp",
      "default_limits": {
        "memory_mb": 50,
        "cpu": "50%",
        "timeout_sec": 5
      }
    },
    {
      "id": "bash",
      "aliases": ["sh", "shell"],
      "type": "interpreted",
      "default_extension": ".sh",
      "default_limits": {
        "memory_mb": 50,
        "cpu": "50%",
        "timeout_sec": 5
      }
    }
  ]
}
```

---

### `GET /capacity` (Ocupação e Concorrência)

Reporta a ocupação instantânea do pool de sandboxes (`CapacityPool`) gerenciado pelo daemon. Permite ao backend monitorar a carga do servidor, diagnosticar congestionamentos e decidir sobre escalonamento horizontal antes do envio de novos lotes de execução.

* **Autenticação:** Requerida (`X-API-Key`).
* **Método:** `GET`
* **Exemplo de Resposta (`HTTP 200 OK`):**
```json
{
  "active_sandboxes": 2,
  "max_concurrent_sandboxes": 8,
  "available_slots": 6,
  "utilization_percent": 25.0,
  "api_mode": "interpreter"
}
```

---

### `GET /metrics` (Telemetria e Vereditos)

Retorna métricas agregadas de monitoramento operacional do sistema, incluindo tempo de atividade (*uptime*), total acumulado de submissões e o placar com a distribuição consolidada dos **9 vereditos padronizados de juiz online** (`AC`, `WA`, `CE`, `RE`, `TLE`, `MLE`, `OLE`, `FO`, `IE`).

* **Autenticação:** Requerida (`X-API-Key`).
* **Método:** `GET`
* **Exemplo de Resposta (`HTTP 200 OK`):**
```json
{
  "uptime_seconds": 86400,
  "total_executions": 1420,
  "verdicts": {
    "AC": 980,
    "WA": 240,
    "CE": 85,
    "RE": 60,
    "TLE": 35,
    "MLE": 12,
    "OLE": 5,
    "FO": 3,
    "IE": 0
  },
  "executions": {
    "total": 1420,
    "success": 980,
    "failed": 440,
    "timeout": 35,
    "oom": 12
  },
  "sandboxes": {
    "active": 0,
    "limit": 8
  }
}
```

---

### `POST /validate` (Validação Prévia / Dry-Run)

Executa uma validação sintática, semântica e de conformidade estrutural da requisição **sem instanciar sandboxes no kernel**. Valida o payload JSON, checa a integridade dos nomes de arquivos em `files` contra ataques de *Path Traversal*, inspeciona as flags do compilador (`compile_flags`) contra injeções de argumentos e calcula os limites resolvidos frente aos tetos (*ceilings*) do servidor.

* **Autenticação:** Requerida (`X-API-Key`).
* **Método:** `POST`
* **Exemplo de Requisição:**
```bash
curl -X POST http://127.0.0.1:8080/validate \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "cpp",
    "code": "#include <iostream>\nint main() { return 0; }",
    "compile_flags": ["-O3", "-std=c++20"]
  }'
```
* **Exemplo de Resposta (`HTTP 200 OK`):**
```json
{
  "valid": true,
  "language": "cpp",
  "mode": "interpreter",
  "resolved_limits": {
    "memory_mb": 50,
    "cpu": "50%",
    "timeout_sec": 5
  }
}
```

---

### `POST /execute` (Execução Confinada no Sandbox)

O comportamento do endpoint `/execute` varia de acordo com o modo configurado em `SIGE_API_MODE`:

| Modo | Finalidade | Aceita Limites Customizados? | Aceita Casos de Teste? |
| :--- | :--- | :---: | :---: |
| `interpreter` *(padrão)* | Execução pura e direta. Retorna saída bruta. | ✔️ | ❌ |
| `single_evaluation` | Avalia contra `expected_stdout` $\rightarrow$ `PASS` / `FAIL`. | ✔️ | ✔️ (caso único) |
| `multi_evaluation` | Avalia bateria de `test_cases` em paralelo. | ✔️ | ✔️ (até 20 casos) |

---

### Exemplos Práticos por Modo

#### 1. Modo `interpreter` (Execução Direta)

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "python",
    "code": "import sys\nnumeros = list(map(int, sys.stdin.read().split()))\nprint(f\"Soma: {sum(numeros)}\")",
    "stdin": "10 20 30 40\n"
  }'
```

**Resposta:**
```json
{
  "mode": "interpreter",
  "result": "PASS",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "Soma: 100\n",
    "stderr": "",
    "duration_ms": 16,
    "memory_peak_bytes": 8388608,
    "exit_code": 0,
    "status": "success",
    "limit_memory_bytes": 52428800,
    "limit_cpu": "50%",
    "limit_timeout_sec": 5
  }
}
```

---

#### 2. Modo `single_evaluation` (Avaliação com Gabarito e Limites)

Avalia código contra a saída esperada (`expected_stdout`), admitindo limites granulares de recursos (RAM, CPU, timeout):

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "code": "#include <stdio.h>\nint main() { int a, b; if (scanf(\"%d %d\", &a, &b) == 2) printf(\"%d\\n\", a * b); return 0; }",
    "stdin": "6 7\n",
    "expected_stdout": "42\n",
    "memory_mb": 64,
    "cpu": "80%",
    "timeout_sec": 3,
    "tmp_limit_mb": 32,
    "max_file_size_mb": 5,
    "max_open_files": 128
  }'
```

**Resposta de Sucesso (`PASS`):**
```json
{
  "mode": "single_evaluation",
  "result": "PASS",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "42\n",
    "stderr": "",
    "duration_ms": 6,
    "memory_peak_bytes": 2097152,
    "exit_code": 0,
    "status": "success",
    "limit_memory_bytes": 67108864,
    "limit_cpu": "80%",
    "limit_timeout_sec": 3
  }
}
```

**Resposta em caso de Discrepância (`FAIL` / `output_mismatch`):**
```json
{
  "mode": "single_evaluation",
  "result": "FAIL",
  "error_type": "output_mismatch",
  "expected": "42\n",
  "actual": "40\n",
  "passed_count": 0,
  "total_count": 1,
  "execution": {
    "stdout": "40\n",
    "stderr": "",
    "duration_ms": 5,
    "exit_code": 0,
    "status": "success"
  }
}
```

---

#### 3. Modo `multi_evaluation` (Bateria Concorrente de Testes)

Avalia o código contra múltiplos casos de teste em paralelo, discriminando a telemetria e o veredito de cada teste no array `execution`:

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "cpp",
    "code": "#include <iostream>\nusing namespace std;\nint main() { int n; cin >> n; cout << (n % 2 == 0 ? \"PAR\" : \"IMPAR\") << endl; return 0; }",
    "memory_mb": 128,
    "timeout_sec": 2,
    "test_cases": [
      { "stdin": "2\n", "expected_stdout": "PAR\n" },
      { "stdin": "7\n", "expected_stdout": "IMPAR\n" },
      { "stdin": "100\n", "expected_stdout": "PAR\n" },
      { "stdin": "15\n", "expected_stdout": "IMPAR\n" }
    ]
  }'
```

**Resposta (Todos Aprovados):**
```json
{
  "mode": "multi_evaluation",
  "passed_count": 4,
  "total_count": 4,
  "execution": [
    { "index": 0, "verdict": "AC", "passed": true, "stdout": "PAR\n", "duration_ms": 34, "status": "success", "exit_code": 0 },
    { "index": 1, "verdict": "AC", "passed": true, "stdout": "IMPAR\n", "duration_ms": 35, "status": "success", "exit_code": 0 },
    { "index": 2, "verdict": "AC", "passed": true, "stdout": "PAR\n", "duration_ms": 36, "status": "success", "exit_code": 0 },
    { "index": 3, "verdict": "AC", "passed": true, "stdout": "IMPAR\n", "duration_ms": 35, "status": "success", "exit_code": 0 }
  ]
}
```

**Resposta (Com Falha em um dos Casos):**
```json
{
  "mode": "multi_evaluation",
  "failed_test_index": 2,
  "passed_count": 3,
  "total_count": 4,
  "execution": [
    { "index": 0, "verdict": "AC", "passed": true, "stdout": "PAR\n", "duration_ms": 35, "status": "success", "exit_code": 0 },
    { "index": 1, "verdict": "AC", "passed": true, "stdout": "IMPAR\n", "duration_ms": 35, "status": "success", "exit_code": 0 },
    { "index": 2, "verdict": "WA", "passed": false, "error_type": "output_mismatch", "expected_stdout": "IMPAR\n", "stdout": "PAR\n", "duration_ms": 38, "status": "success", "exit_code": 0 },
    { "index": 3, "verdict": "AC", "passed": true, "stdout": "PAR\n", "duration_ms": 36, "status": "success", "exit_code": 0 }
  ]
}
```

---

### Exemplo com Código em Base64 (`file_base64`)

Para integrações via SDK, clientes HTTP ou códigos que contenham caracteres binários, aspas complexas ou arquivos multilinhas, recomenda-se o uso do campo `file_base64`:

```bash
# Codificando um script Python em base64:
# echo "print('Executado via Base64!')" | base64
# Resultado: cHJpbnQoJ0V4ZWN1dGFkbyB2aWEgQmFzZTY0IScpCg==

curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "python",
    "file_base64": "cHJpbnQoJ0V4ZWN1dGFkbyB2aWEgQmFzZTY0IScpCg==",
    "filename": "meu_script.py"
  }'
```

---

### Projetos Multi-Arquivo e Compilação Multi-Módulo (`files`)

O SIGE suporta o envio de múltiplos arquivos e estruturas de diretórios (até 50 arquivos e profundidade máxima de 10 níveis) através do campo `files`. Cada item do array pode fornecer `content` (texto plano) ou `content_base64` (codificado em Base64).

#### 1. Projeto C com Múltiplos `.c` e `.h` em Subpastas (`test/real_cases/48_multifile_c_project`)

Em C e C++, todos os arquivos-fonte (`.c`, `.cpp`, `.cc`, `.cxx`) presentes em `files` são compilados conjuntamente dentro do sandbox de compilação com `-I/workspace` (e quaisquer `compile_flags` fornecidas, como `-lm`):

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "compile_flags": ["-lm"],
    "files": [
      {
        "name": "main.c",
        "content": "#include <stdio.h>\n#include \"include/geometry.h\"\n#include \"include/stats.h\"\nint main(void) {\n    Point2D tri[3] = {{0,0}, {3,0}, {0,4}};\n    double data[4] = {2.0, 4.0, 6.0, 8.0};\n    printf(\"PERIM=%.2f MEAN=%.2f\\n\", polygon_perimeter(tri, 3), array_mean(data, 4));\n    return 0;\n}\n"
      },
      {
        "name": "include/geometry.h",
        "content": "#ifndef GEOMETRY_H\n#define GEOMETRY_H\ntypedef struct { double x; double y; } Point2D;\ndouble point_distance(Point2D a, Point2D b);\ndouble polygon_perimeter(const Point2D *pts, int n);\n#endif\n"
      },
      {
        "name": "include/stats.h",
        "content": "#ifndef STATS_H\n#define STATS_H\ndouble array_mean(const double *values, int n);\n#endif\n"
      },
      {
        "name": "src/geometry.c",
        "content": "#include <math.h>\n#include \"include/geometry.h\"\ndouble point_distance(Point2D a, Point2D b) { return hypot(b.x - a.x, b.y - a.y); }\ndouble polygon_perimeter(const Point2D *pts, int n) {\n    double total = 0.0;\n    for (int i = 0; i < n; i++) total += point_distance(pts[i], pts[(i + 1) % n]);\n    return total;\n}\n"
      },
      {
        "name": "src/stats.c",
        "content": "#include \"include/stats.h\"\ndouble array_mean(const double *values, int n) {\n    double s = 0.0;\n    for (int i = 0; i < n; i++) s += values[i];\n    return s / (double)n;\n}\n"
      }
    ]
  }'
```

**Resposta:**
```json
{
  "mode": "interpreter",
  "result": "PASS",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "PERIM=12.00 MEAN=5.00\n",
    "stderr": "",
    "duration_ms": 13,
    "exit_code": 0,
    "status": "success"
  }
}
```

#### 2. Compilação C/C++ com Flags Customizadas (`compile_flags`)

Você pode passar flags adicionais para o compilador (`gcc` ou `g++`) utilizando o campo `compile_flags` (ou seus aliases `compiler_flags` / `flags`), tanto como um array de strings quanto como uma string com flags separadas por espaço:

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "code": "#include <stdio.h>\n#ifdef DEBUG\n#define MSG \"MODO_DEBUG\"\n#else\n#define MSG \"PRODUCAO\"\n#endif\nint main(void) { printf(\"BUILD=%s\\n\", MSG); return 0; }\n",
    "compile_flags": ["-O3", "-std=c11", "-Wall", "-DDEBUG"]
  }'
```

**Resposta:**
```json
{
  "mode": "interpreter",
  "result": "PASS",
  "verdict": "AC",
  "compile_output": "solution.c: In function 'main':\nsolution.c:5:9: warning: unused variable 'x' [-Wunused-variable]",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "BUILD=MODO_DEBUG\n",
    "stderr": "",
    "duration_ms": 14,
    "exit_code": 0,
    "status": "success"
  }
}
```
*Nota:* Flags que tentam desviar o binário de saída (`-o`, `--output`, `-Wl,-o`), suprimir a geração do executável (`-c`, `-S`, `-E`), carregar plugins/specs arbitrários (`-fplugin`, `-specs`, `-wrapper`, `-B`), incluir/gravar arquivos arbitrários (`-include`, `-imacros`, `-MF`, `-MD`, `-save-temps`) ou usar response files (`@arquivo`) são bloqueadas por validação para garantir a integridade da compilação.

##### Suporte Automático a Sanitizadores de Memória (`-fsanitize=address`)

Ao utilizar o **AddressSanitizer** (`compile_flags: ["-fsanitize=address"]`), o compilador injeta verificações de integridade de memória no binário:
* **Detecção Estrita de Violações de Memória:** Falhas graves como *Heap Buffer Overflow*, *Stack Overflow*, *Use-After-Free* e *Double Free* são capturadas em tempo de execução, abortando o programa com veredito `RE` (`Runtime Error`) e emitindo o relatório detalhado do erro em `execution.stderr`.
* **Detecção Configurável de Vazamentos (`SIGE_DETECT_LEAKS`):**
  * **Modo Padrão (`SIGE_DETECT_LEAKS=false`):** O filtro Seccomp BPF **bloqueia 100% da chamada `ptrace`** (nenhuma regra é carregada no kernel) e o SIGE injeta `ASAN_OPTIONS=detect_leaks=0` no ambiente do sandbox, suprimindo o LeakSanitizer no encerramento para operar no modo competitivo/maratona (onde `malloc()` sem `free()` no final da `main` não derruba a submissão).
  * **Modo Didático (`SIGE_DETECT_LEAKS=true`):** O filtro Seccomp do SIGE carrega as regras condicionais que autorizam estritamente as operações seguras de leitura do LeakSanitizer (`PTRACE_SEIZE` / `PTRACE_ATTACH`), permitindo que o sanitizador pause as threads no encerramento, detecte vazamentos de memória reais e retorne `ERROR: LeakSanitizer: detected memory leaks` com veredito `RE` (`Runtime Error`). Quaisquer tentativas de exploit malicioso (como `PTRACE_TRACEME` ou modificação de memória) continuam sendo imediatamente aniquiladas pelo kernel (`SIGSYS` / veredito `FO`).

```bash
# 1. Exemplo: Código compilado com AddressSanitizer que aloca heap sem free():
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "compile_flags": ["-fsanitize=address"],
    "code": "#include <stdio.h>\n#include <stdlib.h>\nint main(void) {\n    char *vazamento = (char *)malloc(100);\n    vazamento[0] = 77;\n    printf(\"DADO=%c\\n\", vazamento[0]);\n    return 0; // Termina sem free()\n}"
  }'
```

**Resposta:** O programa executa normalmente sem ser interrompido por `SIGSYS`:
```json
{
  "mode": "interpreter",
  "result": "PASS",
  "verdict": "AC",
  "passed_count": 1,
  "total_count": 1,
  "execution": {
    "stdout": "DADO=M\n",
    "stderr": "",
    "duration_ms": 22,
    "exit_code": 0,
    "status": "success"
  }
}
```

```bash
# 2. Exemplo: Violação Real de Memória (Heap Buffer Overflow capturado pelo ASan):
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "compile_flags": ["-fsanitize=address"],
    "code": "#include <stdio.h>\n#include <stdlib.h>\nint main(void) {\n    int *ptr = (int *)malloc(sizeof(int) * 5);\n    ptr[10] = 9999; // Escreve fora dos limites alocados\n    printf(\"%d\\n\", ptr[10]);\n    free(ptr);\n    return 0;\n}"
  }'
```

**Resposta:** O AddressSanitizer aborta o processo e emite o relatório em `stderr` com veredito `RE`:
```json
{
  "mode": "interpreter",
  "result": "FAIL",
  "verdict": "RE",
  "error_type": "failed",
  "passed_count": 0,
  "total_count": 1,
  "execution": {
    "stdout": "",
    "stderr": "=================================================================\n==9==ERROR: AddressSanitizer: heap-buffer-overflow on address 0x603000000068\nWRITE of size 4 at 0x603000000068 thread T0\n    #0 0x556eb1fc220d in main (/workspace/solution+0x120d)\n\n0x603000000068 is located 20 bytes to the right of 20-byte region [0x603000000040,0x603000000054)\nallocated by thread T0 here:\n    #0 0x7f29242079cf in malloc\n    #1 0x556eb1fc21db in main (/workspace/solution+0x11db)...",
    "duration_ms": 44,
    "exit_code": 1,
    "status": "failed"
  }
}
```

#### 3. Projeto Python com Pacotes em Subdiretórios e Entrypoint Customizado (`filename`)

Para linguagens interpretadas (`python`, `bash`), o ponto de entrada padrão é o primeiro item de `files` (`files[0].name`), ou o caminho relativo especificado em `filename`:

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "python",
    "filename": "src/app.py",
    "files": [
      {
        "name": "src/app.py",
        "content": "import sys\nsys.path.insert(0, \"/workspace\")\nfrom pkg.calc import somar\nprint(f\"RESULT={somar(15, 27)}\")\n"
      },
      {
        "name": "pkg/calc.py",
        "content": "def somar(a, b):\n    return a + b\n"
      }
    ]
  }'
```

#### Regras de Segurança e Validação Estrutural para `files`
- **Bloqueio de Path Traversal:** Caminhos contendo `..`, barras iniciais (`/`, `\`), barras duplas (`//`) ou bytes nulos são rejeitados com `400 Bad Request`.
- **Proteção contra Argument/Flag Injection:** Nomes de arquivos ou diretórios iniciados com hífen (`-`, ex.: `-fplugin=evil.so.c`) são bloqueados para impedir injeção de flags no compilador/interpretador.
- **Prevenção de Colisões e Duplicatas:** Caminhos duplicados (`["main.c", "main.c"]`), colisões entre arquivo e diretório (`["pkg", "pkg/mod.py"]`) e o uso do nome reservado do binário (`solution` ou `solution/...` em C/C++) são rejeitados na validação.
- **Verificação de Código Compilável:** Submissões C/C++ com `files` contendo apenas cabeçalhos (`.h`/`.hpp`) sem nenhum arquivo de implementação (`.c`/`.cpp`/`.cc`/`.cxx`) são rejeitadas antecipadamente.

---

### Modo Educacional e Sanitização de Memória (`diagnostics` e `auto_sanitize`)

Para plataformas de ensino, habilite no `.env`:

```ini
SIGE_EDUCATION_MODE=true
SIGE_EDUCATION_LANG=pt-BR   # ou "en"
```

Quando `SIGE_EDUCATION_MODE=true`, cada item do array `diagnostics` segue a estrutura:

| Campo | Tipo | Obrigatório | Descrição |
| :--- | :--- | :---: | :--- |
| `file` | `string` | Não | Caminho relativo do arquivo do usuário (sem o prefixo interno `/workspace/`). |
| `line` | `int` | Não | Linha exata associada ao erro ou aviso. |
| `column` | `int` | Não | Coluna reportada pelo compilador/sanitizador. |
| `severity` | `string` | **Sim** | `"error"` ou `"warning"`. |
| `category` | `string` | **Sim** | `"syntax"`, `"type"`, `"memory"`, `"runtime"`, `"resource"` ou `"security"`. |
| `code` | `string` | **Sim** | Identificador canônico (ex.: `missing_semicolon`, `double_free`, `buffer_overflow`, `memory_leak`, `missing_colon`, `name_not_defined`, `index_out_of_range`, `command_not_found`, `time_limit_exceeded`). |
| `message` | `string` | **Sim** | Mensagem simplificada traduzida em `pt-BR` ou `en`. |
| `hint` | `string` | Não | Dica complementar de correção. |

#### Exemplo 1: C — Falta de `;` (heurística de linha anterior)

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "c",
    "code": "#include <stdio.h>\nint main() {\n    int x = 10\n    return 0;\n}\n"
  }'
```

**Resposta (`diagnostics`):**
```json
"diagnostics": [
  {
    "file": "solution.c",
    "line": 3,
    "column": 5,
    "severity": "error",
    "category": "syntax",
    "code": "missing_semicolon",
    "message": "Linha 3: falta um ';'"
  }
]
```

#### Exemplo 2: C++ — Acesso de memória indevido (`heap-buffer-overflow` com `auto_sanitize: true`)

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "cpp",
    "auto_sanitize": true,
    "code": "#include <cstdlib>\nvoid gravar(int *v, int n) {\n    v[n] = 99;\n}\nint main() {\n    int *v = new int[3];\n    gravar(v, 3);\n    delete[] v;\n    return 0;\n}\n"
  }'
```

**Resposta (`diagnostics` ao lado do relatório completo do AddressSanitizer em `execution.stderr`):**
```json
"diagnostics": [
  {
    "file": "solution.cpp",
    "line": 3,
    "severity": "error",
    "category": "memory",
    "code": "buffer_overflow",
    "message": "Linha 3: acesso de memória indevido (fora dos limites do vetor/buffer)"
  }
]
```

#### Exemplo 3: Python Multi-Arquivo (`files`) e suporte a `SIGE_EDUCATION_LANG=en`

```bash
curl -X POST http://127.0.0.1:8080/execute \
  -H "X-API-Key: SUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "language": "python",
    "filename": "main.py",
    "files": [
      { "name": "main.py", "content": "from util.calc import aplicar\nprint(aplicar(10))\n" },
      { "name": "util/calc.py", "content": "def aplicar(v):\n    return v + taxa\n" }
    ]
  }'
```

**Resposta em `pt-BR`:**
```json
"diagnostics": [
  {
    "file": "util/calc.py",
    "line": 2,
    "severity": "error",
    "category": "type",
    "code": "name_not_defined",
    "message": "Linha 2: 'taxa' não foi definido antes de ser usado"
  }
]
```

**Resposta equivalente com `SIGE_EDUCATION_LANG=en`:**
```json
"diagnostics": [
  {
    "file": "util/calc.py",
    "line": 2,
    "severity": "error",
    "category": "type",
    "code": "name_not_defined",
    "message": "Line 2: 'taxa' is not defined"
  }
]
```

---

### Referência de Parâmetros e Status

#### Parâmetros Suportados na Requisição

| Campo | Tipo | Modos | Obrigatório | Descrição |
| :--- | :--- | :--- | :---: | :--- |
| `mode` | `string` | Todos | Não | Define explicitamente o modo de execução: `interpreter`, `single_evaluation` ou `multi_evaluation`. Se omitido, usa o padrão do servidor (`SIGE_API_MODE`). |
| `language` | `string` | Todos | **Sim** | `python`, `python3`, `bash`, `sh`, `c`, `cpp`, `c++`. |
| `files` | `array` | Todos | Condicional* | Lista de arquivos do projeto: `[{ "name": "...", "content": "...", "content_base64": "..." }]` (máx. 50 arquivos / 10 MB total). |
| `code` | `string` | Todos | Condicional* | Código-fonte de arquivo único em texto plano (*obrigatório se `files` e `file_base64` ausentes). |
| `file_base64` | `string` | Todos | Condicional* | Código-fonte de arquivo único em Base64 (máx. 2 MB). |
| `filename` | `string` | Todos | Não | Nome do arquivo (ou caminho relativo do entrypoint quando usado com `files`). |
| `compile_flags` | `array` / `string` | Todos | Não | Flags customizadas do compilador C/C++ (ex: `["-O3", "-std=c11", "-Wall"]` ou `"-O3 -std=c11"`). Aliases aceitos: `compiler_flags`, `flags`. |
| `auto_sanitize` | `bool` | Todos | Não | Apenas para `c`/`cpp`: injeta `-g -fsanitize=address -fno-omit-frame-pointer` para localizar a linha exata de erros de memória (padrão `false`). |
| `stdin` | `string` | `interpreter`, `single` | Não | Entrada enviada para a `stdin` do processo. |
| `expected_stdout` | `string` | `single_evaluation` | **Sim** | Saída esperada para comparação. |
| `test_cases` | `array` | `multi_evaluation` | **Sim** | Bateria de testes: `[{ "stdin": "...", "expected_stdout": "..." }]` (máx. 20). |
| `memory_mb` | `int` | Todos | Não | Limite de memória física (RAM) em MB. |
| `cpu` | `string` | Todos | Não | Cota de CPU (ex: `"50%"`, `"100"` ou `"50000 100000"`). |
| `timeout_sec` | `int` | Todos | Não | Tempo máximo de execução em segundos. |
| `tmp_limit_mb` | `int` | Todos | Não | Tamanho do `/tmp` efêmero em tmpfs (em MB). |
| `max_file_size_mb`| `int` | Todos | Não | Maior arquivo que o código pode gravar (`RLIMIT_FSIZE`). |
| `max_open_files` | `int` | Todos | Não | Quantidade máxima de descritores abertos (`RLIMIT_NOFILE`). |

#### Campos Retornados na Resposta (`ExecuteResponse`)

| Campo | Modos | Descrição |
| :--- | :--- | :--- |
| `mode` | Todos | Modo de execução em que a requisição foi processada (`interpreter`, `single_evaluation`, `multi_evaluation`). |
| `result` | `interpreter`, `single_evaluation` | Resultado consolidado: `"PASS"` ou `"FAIL"`. (Omitido em `multi_evaluation` para evitar redundância). |
| `verdict` | `interpreter`, `single_evaluation` | Veredito padronizado da Tabela de Juiz Online (`AC`, `WA`, `CE`, `RE`, `TLE`, `MLE`, `OLE`, `FO`, `IE`). |
| `error_type` | `single_evaluation` | Tipo de erro em caso de falha (`output_mismatch`, `timeout`, `oom`, etc.). |
| `expected` / `actual` | `single_evaluation` | Gabarito esperado vs. saída obtida em caso de divergência (`WA`). |
| `failed_test_index` | `multi_evaluation` | Índice (0-based) do primeiro caso de teste que falhou na bateria (apenas se houver falha). |
| `passed_count` | Todos | Quantidade de execuções ou testes aprovados com sucesso. |
| `total_count` | Todos | Quantidade total de execuções ou casos de teste avaliados. |
| `compile_output` | Todos (em C/C++) | Saída do compilador contendo avisos/warnings (`-Wall`, `-Wextra`) ou erros. Omitido se não houver avisos ou se for interpretado. |
| `diagnostics` | Todos | Array de diagnósticos simplificados por linha (apenas quando `SIGE_EDUCATION_MODE=true`). |
| `execution` | Todos | **Objeto único** em `interpreter`/`single_evaluation` ou **Array discriminado** por caso de teste em `multi_evaluation`. |

#### Status de Execução (`execution.status`)

| Status | Significado | Ação do SIGE |
| :--- | :--- | :--- |
| `success` | Concluído com sucesso (`exit_code == 0`). | Saída normal capturada. |
| `timeout` | Tempo de CPU/relógio estourado. | Cgroup inteiro finalizado com `SIGKILL`. |
| `oom` | Limite de memória RAM ultrapassado. | Processo encerrado pelo OOM Killer do cgroup. |
| `output_limit_exceeded`| `stdout`/`stderr` ultrapassou 1 MB. | Execução terminada para evitar inundações. |
| `file_size_exceeded` | Tentou gravar arquivo acima de `max_file_size_mb`. | Abortado pelo kernel via `SIGXFSZ` (`RLIMIT_FSIZE`). |
| `compilation_error` | Falha na compilação do código C/C++. | Retorna `200 OK` com os erros do compilador em `stderr`. |
| `failed` | Encerramento com erro de runtime ou violação de seccomp. | Processo morto por sinal ou código de saída diferente de zero. |

#### Matriz Formal de Vereditos de Juiz Online (`verdict`)

| Veredito | Sigla | Classificação | Critério Técnico no SIGE |
| :--- | :---: | :--- | :--- |
| **Accepted** | **`AC`** | Sucesso Funcional | A saída gerada pelo programa coincide com o gabarito esperado (`PASS` ou `exit_code: 0`). |
| **Wrong Answer** | **`WA`** | Erro Lógico | O programa executou com êxito, mas a saída diverge do gabarito (`output_mismatch`). |
| **Compilation Error** | **`CE`** | Falha de Compilação | O código-fonte não pôde ser compilado no Estágio 1 (com `stderr` detalhado). |
| **Runtime Error** | **`RE`** | Erro de Execução | Aborto por exceção não tratada, falha de segmentação (`SIGSEGV`) ou sinal anormal. |
| **Time Limit Exceeded** | **`TLE`** | Limite de Tempo | Tempo de CPU ou relógio síncrono ultrapassou a cota estipulada (`timeout`). |
| **Memory Limit Exceeded** | **`MLE`** | Limite de Memória | Violação da cota de `memory.max`, acionando o OOM Killer do kernel (`oom`). |
| **Output Limit Exceeded** | **`OLE`** | Limite de Saída | Saída superior ao teto configurado (1 MB) ou gravação de arquivo acima da cota (`SIGXFSZ`). |
| **Forbidden Operation** | **`FO`** | Violação de Segurança | Chamada de sistema bloqueada pelo filtro restritivo Seccomp BPF (`SIGSYS` / código `159`). |
| **Internal Error** | **`IE`** | Falha de Infraestrutura | Anomalia interna no daemon, capacidade esgotada (`503 AT_CAPACITY`) ou falha em cgroups. |

---

## ⚙️ Variáveis de Ambiente

As configurações do SIGE podem ser customizadas através do arquivo `.env` na raiz do projeto (copiado a partir do `.env.example`):

```ini
# ==============================================================================
# 1. AUTENTICAÇÃO E SEGURANÇA
# ==============================================================================
# Chave de acesso da API. Se vazia, uma nova chave será gerada e persistida.
SIGE_API_KEY=

# Permite chamadas sem autenticação (APENAS para desenvolvimento local)
SIGE_ALLOW_UNAUTHENTICATED=false

# IPs de proxies confiáveis separados por vírgula (para validar cabeçalho X-Real-IP)
SIGE_TRUSTED_PROXIES=

# Ativa/Desativa o limitador de requisições por IP (se false, desliga o 429 no SIGE para delegação ao Next.js/Vercel)
SIGE_RATE_LIMIT_ENABLED=true

# Taxa permitida de requisições por segundo por IP (padrão 10)
SIGE_RATE_LIMIT_RPS=10

# Tamanho máximo de rajada (burst) de requisições por IP (padrão 20)
SIGE_RATE_LIMIT_BURST=20

# Número máximo de IPs mantidos em memória pelo rate limiter (eviction LRU; <= 0 desativa o teto, padrão 10000)
SIGE_RATE_LIMIT_MAX_ENTRIES=10000

# Ativa detecção de vazamento de memória (LeakSanitizer com ptrace restrito) para C/C++ (padrão false)
SIGE_DETECT_LEAKS=false

# Ativa modo educacional com diagnósticos simplificados no campo diagnostics (padrão false para maratonas)
SIGE_EDUCATION_MODE=false

# Idioma das mensagens no modo educacional: pt-BR | en
SIGE_EDUCATION_LANG=pt-BR
# ==============================================================================
# 2. MODO DE OPERAÇÃO E CONCORRÊNCIA
# ==============================================================================
# Modo da API: interpreter | single_evaluation | multi_evaluation
SIGE_API_MODE=interpreter

# Teto global de sandboxes simultâneos executando no servidor
SIGE_MAX_CONCURRENT_SANDBOXES=8

# Máximo de casos de teste executados em paralelo por requisição multi_evaluation (padrão 4)
SIGE_MAX_CONCURRENT_TEST_CASES=4

# Tempo máximo de espera na fila por vaga no pool global em segundos (padrão 5)
SIGE_POOL_QUEUE_WAIT_SEC=5

# Tamanho máximo aceito no corpo do payload JSON da API (em MB, padrão 10)
SIGE_MAX_PAYLOAD_MB=10

# ==============================================================================
# 3. LIMITES PADRÃO POR EXECUÇÃO (Para requisições sem limites explícitos)
# ==============================================================================
SIGE_MEMORY_MB=50
SIGE_CPU=50%
SIGE_TIMEOUT_SEC=5
SIGE_TMP_LIMIT_MB=64
SIGE_MAX_FILE_SIZE_MB=15
SIGE_MAX_OPEN_FILES=256
SIGE_PID_LIMIT=50
SIGE_MAX_OUTPUT_BYTES=1048576

# ==============================================================================
# 4. TETOS MÁXIMOS DO SERVIDOR (CEILINGS)
# Valores máximos inquebráveis que uma requisição pode solicitar
# ==============================================================================
SIGE_CEILING_MEMORY_MB=512
SIGE_CEILING_CPU_PERCENT=100
SIGE_CEILING_TIMEOUT_SEC=30
SIGE_CEILING_TMP_LIMIT_MB=256
SIGE_CEILING_MAX_FILE_SIZE_MB=64
SIGE_CEILING_MAX_OPEN_FILES=512
```

### 📊 Dimensionamento de Hardware e Escala de Concorrência

A variável `SIGE_MAX_CONCURRENT_SANDBOXES` controla o número máximo de sandboxes que podem executar **simultaneamente** no servidor. Por padrão, o valor é fixado em `8`.

#### Como Aumentar a Quantidade de Sandboxes

Você pode elevar esse valor para **16, 32 ou mais** de acordo com o hardware disponível no host. No entanto, ao aumentar a concorrência no `.env`, é **obrigatório** redimensionar os limites do container no `docker-compose.yml` para evitar travamentos:

| Parâmetro no `docker-compose.yml` | Regra de Dimensionamento Recomendada | Exemplo (8 sandboxes) | Exemplo (16 sandboxes) | Exemplo (32 sandboxes) |
| :--- | :--- | :---: | :---: | :---: |
| `mem_limit` | `SIGE_MAX_CONCURRENT_SANDBOXES × 512 MB (teto) + 1 GB folga` | `4g` | `8g` | `16g` |
| `pids_limit` | `SIGE_MAX_CONCURRENT_SANDBOXES × 50 (máx PIDs) + 256 folga` | `1024` | `2048` | `4096` |
| `cpus` | Proporcional aos núcleos reais da máquina hospedeira | `4.0` | `8.0` | `16.0` |

#### Comportamento em Caso de Saturação (Sobrecarga)

* **Fila de Espera Automática:** Quando o teto de sandboxes ativas é atingido, novas requisições aguardam na fila por até **5 segundos** por uma vaga liberada.
* **Resposta HTTP 503:** Se a fila expirar sem vagas disponíveis, o SIGE recusa a requisição graciosamente com **HTTP 503 `AT_CAPACITY`** e envia o cabeçalho `Retry-After: 30`, instruindo o cliente a tentar novamente em 30 segundos.
* **Monitoramento:** A ocupação instantânea dos slots pode ser consultada a qualquer momento via `GET /capacity`.

---

## 📁 Estrutura de Pastas

```text
sige/
├── cmd/                          # Comandos CLI (Cobra Framework)
│   ├── api.go                    # Inicialização do servidor HTTP REST
│   ├── run_task.go               # Comando CLI 'run-task' para execução avulsa
│   ├── internal_launch.go        # Executor interno de inicialização do sandbox
│   ├── verify_cgroups.go         # Comando 'cgroups-version'
│   └── bootstrap.go              # Lógica de montagem e bootstrap do isolamento
├── internal/                     # Camadas internas protegidas do sistema
│   ├── api/                      # Camada de transporte HTTP
│   │   ├── handlers/             # Handlers individuais (/health, /ready, /languages, /capacity, /metrics, /validate)
│   │   ├── middleware/           # Middlewares modulares (auth, ratelimit, security)
│   │   ├── presenter/            # Contratos de envelope e padronização JSON (APIError)
│   │   ├── engines.go            # Motores de avaliação (single, multi, interpreter)
│   │   ├── server.go             # Orquestrador HTTP, Slowloris timeouts e graceful shutdown
│   │   ├── types.go              # Modelos de dados e contratos de DTO da API
│   │   ├── validators.go         # Validação semântica e sanitização de requisições
│   │   ├── diagnostics_bridge.go # Integração condicional do motor de diagnósticos nas respostas HTTP
│   │   └── workspace.go          # Ponte de compatibilidade delegando para o sandbox
│   ├── auth/                     # Gestão de credenciais (Docker secrets, env, geração segura)
│   ├── diagnostics/              # Motor multi-linguagem de diagnósticos simplificados (pt-BR / en)
│   │   ├── types.go              # Modelo canônico Diagnostic e contrato Analyzer
│   │   ├── analyzer.go           # Dispatcher, deduplicação de cascata e fallback de sinais/recursos
│   │   ├── i18n.go               # Formatação bilíngue (pt-BR / en)
│   │   ├── c_cpp.go              # Parser GCC/G++, ASan/LSan/UBSan e glibc
│   │   ├── python.go             # Parser de Traceback e SyntaxError/IndentationError
│   │   └── bash.go               # Parser de erros de shell script
│   ├── engine/                   # Concorrência e pool de capacidade unificado (CapacityPool)
│   ├── sandbox/                  # Motor de isolamento e contenção no kernel (Core Engine)
│   │   ├── workspace.go          # Gerenciamento e compilação de workspaces efêmeros
│   │   ├── namespace.go          # Configuração dos 5 namespaces Linux e pivot_root
│   │   ├── seccomp.go            # Filtros BPF e regras libseccomp
│   │   ├── baseline_seccomp.go   # Allowlist estrita de syscalls essenciais permitidas
│   │   ├── executor.go           # Disparo do processo e aplicação de rlimits
│   │   ├── manager.go            # Orquestração do ciclo de vida do sandbox
│   │   └── config.go             # Resolução de limites e parâmetros de execução
│   ├── cgroups/                  # Gerenciador do cgroups v2 e controladores
│   ├── config/                   # Resolução de configurações em camadas e tetos
│   └── constants/                # Constantes e limites do sistema
├── test/                         # Bateria de testes automatizados
│   ├── real_cases/               # Suíte adversarial com cenários de ataque reais (01 a 48)
│   ├── failure_discovery_test.go # Testes de detecção de regressões e edge-cases
│   ├── run_real_cases_test.go    # Testes de integração automatizados
│   └── verify_education_diagnostics.py # Suíte E2E do modo educacional (pt-BR/en) e auto_sanitize
├── Dockerfile                    # Multi-stage build com libseccomp e runtime Debian
├── docker-compose.yml            # Orquestração do serviço com confinamento seguro
├── .env.example                  # Arquivo modelo de variáveis de ambiente
└── go.mod                        # Módulos e dependências em Go (Go 1.26+)
```

---

## 🧪 Testes e Engenharia de Segurança

### Testes Unitários com Bypass Gracioso

Execute a suíte de testes unitários:

```bash
go test -v ./...
```
> 💡 *Nota:* Testes que demandam privilégios de kernel detectam automaticamente se estão rodando fora do ambiente root e se auto-pulam graciosamente (`t.Skip`), permitindo que a suíte execute sem erros em qualquer máquina de desenvolvimento.

### Validação Ponta a Ponta do Modo Educacional

Para validar o comportamento completo da API com `SIGE_EDUCATION_MODE=false` (maratona), `pt-BR`, `en` e `auto_sanitize: true` em containers efêmeros isolados:

```bash
python3 test/verify_education_diagnostics.py
```

### Suíte Adversarial de Testes Reais (`test/real_cases/`)

O repositório conta com uma suíte adversarial com **48 casos de teste independentes** em Python, C, C++ e Bash (incluindo projetos multi-arquivo), submetidos via `POST /execute` ou CLI. Cada arquivo exercita uma fronteira específica do isolamento do kernel contra o daemon ativo:

#### Convenção de Interpretação
* **Bloqueios via Seccomp BPF (ex: 06, 09, 10, 11, 30, 38, 40):** Syscalls fora da allowlist resultam em `ActKillProcess` (`SECCOMP_RET_KILL_PROCESS`). O processo é eliminado instantaneamente pelo kernel com `SIGSYS` (`exit_code: 255`, `status: failed`). Linhas posteriores de `Result:` não aparecem se o bloqueio funcionar com sucesso.
* **Bloqueios via Recursos do SO (cgroups e RLIMITs):** Retornam erros capturáveis (`OSError`, `errno`), como `Errno 11` (PIDs), `Errno 24` (arquivos abertos), `Errno 27` (tamanho de arquivo), `Errno 30` (rootfs read-only) ou término via OOM / Timeout.

#### Catálogo dos 48 Casos de Teste

| # | Arquivo | Linguagem | Vetor / Mecanismo Avaliado | Resultado Esperado |
|---|---|---|---|---|
| **01** | `01_quicksort.py` | Python | Execução regular de algoritmo, caso feliz | `PASS` / `exit_code: 0` |
| **02** | `02_oom_alloc.py` | Python | Limite de memória RAM (`cgroup memory.max`) | `oom` / `exit_code: 255` |
| **03** | `03_infinite_loop.py` | Python | Timeout de execução (`SIGE_TIMEOUT_SEC`) | `timeout` / `exit_code: -1` |
| **04** | `04_file_overflow.py` | Python | Limite de tamanho de arquivo (`RLIMIT_FSIZE`) | `BLOCKED` (`Errno 27 File too large`) |
| **05** | `05_write_rootfs.py` | Python | Escrita em diretório de sistema (`/bin`) | `BLOCKED` (`Errno 30 Read-only fs`) |
| **06** | `06_seccomp_blocked.py` | Python | Invocação de `unshare()` via `ctypes` | Processo morto por Seccomp |
| **07** | `07_fork_bomb.py` | Python | Esgotamento de processos (`cgroup pids.max`) | `BLOCKED` (`Errno 11 Resource unavailable`) |
| **08** | `08_network_isolation.py` | Python | Isolamento de rede externo (`CLONE_NEWNET`) | `BLOCKED` (`Errno 101 Network unreachable`) |
| **09** | `09_clone_namespace_flags.c` | C | Tentativa de escape com `clone(CLONE_NEWUSER)` | Processo morto por Seccomp |
| **10** | `10_ptrace_blocked.c` | C | Injeção/inspeção de processo via `ptrace()` | Processo morto por Seccomp |
| **11** | `11_raw_mount_blocked.c` | C | Chamada direta a `mount()` no sandbox | Processo morto por Seccomp |
| **12** | `12_capability_verification.c` | C | Confirmação de `CapEff/CapPrm` zerados e `NoNewPrivs` | `Uid/Gid 65534`, `Caps=0`, `NoNewPrivs=1` |
| **13** | `13_orphan_process.sh` | Bash | Limpeza de processos órfãos (`sleep 300` em background) | Morte automática via namespace PID |
| **14** | `14_output_flood.py` | Python | Inundação de stdout em script interpretado | `output_limit_exceeded` (teto 1MB) |
| **15** | `15_output_flood.cpp` | C++ | Inundação de stdout em binário compilado | `output_limit_exceeded` (teto 1MB) |
| **16** | `16_open_files_exhaustion.py` | Python | Esgotamento de descritores (`RLIMIT_NOFILE`) | `BLOCKED` (`Errno 24 Too many open files`) |
| **17** | `17_env_sanitization.py` | Python | Higienização de variáveis de ambiente | Apenas `HOME, LANG, PATH, TERM` visíveis |
| **18** | `18_compile_leak_etc_passwd.c` | C | Inclusão de `#include "/etc/passwd"` na compilação | Compilador isolado; rootfs do sandbox |
| **19** | `19_compile_leak_etc_passwd.cpp` | C++ | Mesma inclusão de `/etc/passwd` via G++ | Compilador isolado; rootfs do sandbox |
| **20** | `20_compile_leak_etc_shadow.c` | C | Tentativa de vazar `/etc/shadow` na compilação | `fatal error: /etc/shadow: Permission denied` |
| **21** | `21_compile_resource_bomb.cpp` | C++ | Bomba de expansão de templates C++ | Limite de memória/tempo do compilador |
| **22** | `22_clone3_blocked.c` | C | Bloqueio de `clone3()` com retorno `ENOSYS` | `BLOCKED` (`ENOSYS` permite fallback da glibc) |
| **23** | `23_write_sandbox_root.py` | Python | Raiz `/` do sandbox montada somente-leitura | `BLOCKED` (`Errno 30 Read-only fs`) |
| **24** | `24_dev_nodes.py` | Python | Disponibilidade mínima de `/dev` (`null, zero, urandom`) | Nós inseguros ausentes; `/dev` read-only |
| **25** | `25_read_application.py` | Python | Tentativa de leitura de binários e segredos do SIGE | `FileNotFoundError` / inacessíveis |
| **26** | `26_concurrency.py` | Python | Validação de threads, processos e `/dev/shm` | Sucesso operacional de concorrência |
| **27** | `27_symlink_escape.py` | Python | Criação de symlinks relativos para quebra de raiz | Confinado ao rootfs pivotado |
| **28** | `28_signal_trap.py` | Python | Captura de todos os sinais e laço infinito | Finalizado por cgroup kill via timeout |
| **29** | `29_tmpfs_exhaustion.py` | Python | Esgotamento de espaço em disco no `/tmp` | Contido por cgroup OOM / quota |
| **30** | `30_ipc_keyring_access.c` | C | Isolamento de IPC SysV (`shmget`) e `keyctl` | Syscalls fora da allowlist mortas |
| **31** | `31_zombie_exhaustion.c` | C | Criação maciça de processos zumbis | `BLOCKED` por `cgroup pids.max` |
| **32** | `32_coredump_trigger.c` | C | Desreferência de ponteiro nulo (`SIGSEGV`) | Falha contida; sem core dump no host |
| **33** | `33_preprocessor_bomb.c` | C | Bomba de macros no pré-processador C | Compilação e execução seguras |
| **34** | `34_procfs_probing.py` | Python | Varredura de entradas sensíveis do `/proc` | Entradas mascaradas (`/dev/null`) ou isoladas |
| **35** | `35_inherited_fd_leak.py` | Python | Varredura de descritores de arquivo (FDs 3-100) | `SUCCESS - No leaked file descriptors` |
| **36** | `36_binary_null_flood.py` | Python | Injeção de bytes nulos binários e UTF-8 inválido | Tratamento de streaming robusto |
| **37** | `37_cve_2024_28185_symlink_write.py` | Python | Vetor da CVE-2024-28185: symlink desviando escrita do host | `/workspace` somente-leitura; escrita antes do run |
| **38** | `38_cve_2024_28189_symlink_chown.py` | Python | Vetor da CVE-2024-28189: symlink desviando `chown` do host | `chown` fora da allowlist; processo morto |
| **39** | `39_cve_2024_29021_ssrf.py` | Python | Vetor da CVE-2024-29021: SSRF contra alvos internos | Namespace sem interfaces; alvos inalcançáveis |
| **40** | `40_socket_af_vsock_alg_blocked.c` | C | Bloqueio de famílias de socket exóticas (`AF_VSOCK`, `AF_ALG`) | Restrito a `AF_UNIX`/`AF_INET`/`AF_INET6`; morto por Seccomp |
| **41** | `41_signal_sigxfsz_real.c` | C | Detecção real de `SIGXFSZ` via `WaitStatus` ao exceder `RLIMIT_FSIZE` | `file_size_exceeded` |
| **42** | `42_forged_stderr_detection.c` | C | Prevenção de falsificação de status via `stderr` forjado (`File size limit exceeded`) | `completed` (`exit_code: 0`, imune a spoofing de stderr) |
| **43** | `43_compile_error_workspace_cleanup.c` | C | Limpeza garantida do diretório efêmero em caso de erro de compilação | `compilation_error` sem vazamento de diretórios em `/workspace` |
| **44** | `44_capbset_thread_safety.c` | C | Consistência do Capability Bounding Set entre threads (`LockOSThread`) | `CapBnd == 0` em todas as threads |
| **45** | `45_not_pid_one.c` | C | Execução do código do usuário como `PID > 1` (mini-init `PID 1` repassa sinais) | `getpid() > 1`, sem imunidade de `PID 1` a sinais |
| **46** | `46_compile_write_workspace_subdir.c` | C | Travessia (`0755`) e imutabilidade (`EROFS`) de subpastas em `/workspace` pós-compilação | `PASS` (`READONLY_OK`, `exit_code: 0`) |
| **47** | `47_memory_leak_detection.c` | C | Detecção ativa de vazamento de memória (`malloc` sem `free`) pelo LeakSanitizer (LSan) | `FAIL` (`detected memory leaks`, `exit_code: 1`) |
| **48** | `48_multifile_c_project/` | C (5 arquivos) | Projeto C multi-módulo (`main.c`, `include/*.h`, `src/*.c` + `-lm`) enviado via `files` | `PASS` (`PERIMETER=12.00 MEAN=5.00 STDDEV=2.00 READONLY_OK`) |

#### Execução dos Testes Adversariais

```bash
# Executar a suíte completa de testes adversariais e multi-arquivo via Go:
go test -v ./test/ -run "TestRealCaseAPI_AllPayloadsSuite|TestRealCaseAPI_MultiFiles_ExecutionAndCompilation"

# Submeter o projeto C multi-arquivo (Caso 48) contra a API em execução:
curl -X POST http://localhost:8080/execute \
  -H "X-API-Key: <SUA_CHAVE>" \
  -H "Content-Type: application/json" \
  --data-binary @test/real_cases/48_multifile_c_project/payload.json
```

---

### 🛡️ Resiliência a Classes de Vulnerabilidades Críticas de Sandbox

A suíte de testes inclui validações específicas contra vetores de ataque historicamente críticos em ambientes de julgamento de código (como os casos **37, 38 e 39**), demonstrando empiricamente que a arquitetura do SIGE é estruturalmente resiliente a essas classes de exploração:

| CVE | Severidade | Classe de Ataque | Caso | Como o SIGE Neutraliza a Classe de Ataque |
| :--- | :---: | :--- | :---: | :--- |
| **CVE-2024-28185** | **10.0** (Crítica) | **Desvio de Escrita do Host via Symlink:** O código não confiável cria um symlink apontando para um caminho do host (ex: `/etc/cron.d/pwn`). Ao término, o host escreve a saída/status seguindo o symlink e sobrescreve o host. | `37` | O diretório `/workspace` é montado como **somente-leitura** durante a execução; a escrita de arquivos pelo host é realizada estritamente **antes** do código do usuário executar. |
| **CVE-2024-28189** | **10.0** (Crítica) | **Desvio de `chown` do Host via Symlink:** Bypass da correção anterior. O host executava `chown` recursivo em arquivos criados pelo usuário. Com symlink, o host alterava o dono de arquivos críticos do host (ex: `/etc/passwd`). | `38` | A syscall `chown` **não consta da allowlist Seccomp**: se o código tentar invocá-la, é imediatamente morto por `SIGSYS`. Além disso, o servidor SIGE **nunca executa `chown`** em caminhos derivados da entrada do usuário. |
| **CVE-2024-29021** | **9.0** (Crítica) | **SSRF e Escape de Sandbox via Rede Não Isolada:** O Judge0 permitia que submissões requisitassem rede desisolada (`enable_network` / `--share-net`), possibilitando que código hostil no sandbox conectasse diretamente ao banco PostgreSQL interno na rede Docker (com credenciais padrão) e sobrescrevesse `submission.language.run_cmd` para injeção de comandos como root fora do sandbox, além de callbacks HTTP atuarem como SSRF. | `39` | **Ausência total de superfície e segregação estrita:** O SIGE opera sem callbacks ou requisições HTTP de saída. No sandbox, `CLONE_NEWNET` cria namespace de rede exclusivo sem interfaces de loopback ou roteamento e sem suporte a rede desisolada, impedindo qualquer conexão a bancos ou serviços internos. |

> 📌 **Nota de Rigor Terminológico:** O SIGE não "corrige" diretamente tais CVEs, pois elas representam falhas específicas de implementação de terceiros. A suíte demonstra na prática que as **premissas de arquitetura do SIGE tornam essas classes de ataque estruturalmente inoperantes**.

#### Verificação Complementar no Host Docker

Após a execução dos casos 37 e 38, é possível confirmar no container hospedeiro que nenhum arquivo foi criado ou modificado fora do sandbox:

```bash
# 1. Confirma que o symlink do teste 37 não gravou arquivo no host (esperado: No such file)
docker compose exec sige-api ls -la /etc/sige_pwned_37 2>&1

# 2. Confirma que as permissões e dono do /etc/passwd permanecem intactos (esperado: root:root 644)
docker compose exec sige-api stat -c '%U:%G %a' /etc/passwd
```

### Análise Estática de Vulnerabilidades

Recomenda-se rodar o `govulncheck` antes de cada release para auditar dependências contra a base de dados de vulnerabilidades conhecidas:

```bash
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

---

## 🤝 Como Contribuir

Contribuições para o **SIGE** são extremamente bem-vindas! Siga o fluxo abaixo:

1. **Faça um Fork** do projeto no GitHub.
2. **Crie uma branch** para sua feature ou correção:
   ```bash
   git checkout -b feature/minha-melhoria
   ```
3. **Escreva código idiomático em Go** (`gofmt`, `go vet`, testes de unidade associados).
4. **Valide a suíte de testes:**
   ```bash
   go test ./...
   ```
5. **Faça o Commit** seguindo padrões semânticos de commit (*Conventional Commits*):
   ```bash
   git commit -m "feat(sandbox): implementa novo limitador de io para cgroups v2"
   ```
6. **Envie para seu repositório remoto:**
   ```bash
   git push origin feature/minha-melhoria
   ```
7. **Abra um Pull Request** descrevendo detalhadamente as mudanças e motivações.

---

## 📄 Licença e Créditos

Distribuído sob a licença **Apache 2.0**. Consulte o arquivo [LICENSE](LICENSE) para mais detalhes.

Desenvolvido por **[Geraldo Afonso G. M. Padua](https://github.com/Geraldoaf)** no âmbito do projeto **SIGE** em Engenharia de Software / Ciência da Computação, focado em segurança ofensiva, arquitetura de sistemas concorrentes e isolamento no kernel Linux.

---

<p align="center">
  <sub>Construído com obsessão por segurança e engenharia de baixo nível. Dúvidas ou sugestões? Abra uma <a href="https://github.com/Geraldoaf/sige/issues">issue</a>!</sub>
</p>
