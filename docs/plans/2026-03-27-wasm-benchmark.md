# WASM Benchmark - Algoritmos Modulares

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Objetivo:** Construir um sistema de benchmark onde algoritmos CPU-intensivos são módulos desacoplados plugados em uma infraestrutura compartilhada - adicionar um novo algoritmo exige apenas implementar 3 arquivos (js/go/rust) sem alterar o runner.

**Arquitetura:** A árvore `algoritmos/` contém um subdiretório por algoritmo. Cada algoritmo expõe a mesma interface (`executar(n) → resultado`) em todas as linguagens. As APIs backend e os módulos WASM registram algoritmos automaticamente via padrão de registro. O runner é agnóstico ao algoritmo: descobre todos via registro e usa o mesmo harness de temporização para todos. A API HTTP aceita `{ algoritmo, n }` - nenhum endpoint novo é necessário ao adicionar algoritmos.

**Stack:** Node v22, Rust 1.93 + cargo, wasm-pack (instalar), Go 1.24 (instalar), wasm32-unknown-unknown target, actix-web 4 (HTTP Rust), net/http stdlib (HTTP Go), npx http-server (servidor frontend).

---

## Portas

| Serviço        | Porta |
|----------------|-------|
| Backend Go     | 17843 |
| Backend Rust   | 17844 |
| Frontend       | 3000  |

---

## Pré-requisitos

Verificar / instalar ferramentas antes de começar:

```bash
# Instalar Go (WSL/Ubuntu)
wget -q https://go.dev/dl/go1.24.1.linux-amd64.tar.gz -O /tmp/go.tar.gz
sudo tar -C /usr/local -xzf /tmp/go.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version   # esperado: go version go1.24.1 linux/amd64

# Instalar wasm-pack
cargo install wasm-pack
wasm-pack --version   # esperado: wasm-pack 0.13.x

# Adicionar target WASM para Rust
rustup target add wasm32-unknown-unknown

# Verificar Node
node --version   # v22.x
```

---

## Contrato do Algoritmo

Todo algoritmo é uma função pura:

```
entrada:  n  (inteiro, semântica definida pelo algoritmo)
saída:    resultado (inteiro)
```

A infraestrutura de benchmark cuida de toda a temporização. Algoritmos **não devem** fazer I/O nem medir tempo internamente.

### Interface por linguagem

**JS:** `export function executar(n: number): number`

**Go:**
```go
type FuncaoAlgoritmo func(n int) int
// registrada no mapa de registro de algoritmos
```

**Rust (backend):**
```rust
pub fn executar(n: u32) -> u64
```

**Rust (WASM):** exposta via `executar_algoritmo(nome, n)` em `lib.rs`

**Go (WASM):** exposta via `window.wasmGoExecutar(nomeAlgoritmo, n)`

---

## Estrutura do Projeto

```
wasm-compare/
├── algoritmos/
│   └── fibonacci/
│       ├── especificacao.json     # nome, descricao, n_padrao
│       ├── implementacao.js       # implementação JS
│       ├── implementacao.go       # implementação Go (backend + WASM)
│       └── implementacao.rs       # implementação Rust (backend + WASM)
├── frontend/
│   ├── index.html
│   ├── algoritmos.js              # registro JS de algoritmos
│   ├── runner.js                  # orchestrador do benchmark (agnóstico)
│   └── wasm/
│       ├── algoritmos_go.wasm     (compilado)
│       ├── wasm_exec.js           (do Go)
│       └── rust-pkg/              (do wasm-pack)
├── backend-go/
│   ├── go.mod
│   ├── main.go                    # servidor HTTP + carregador de registro
│   └── algoritmos/
│       ├── registro.go            # map[string]FuncaoAlgoritmo + Registrar()
│       └── fibonacci.go           # chama Registrar()
├── backend-rust/
│   ├── Cargo.toml
│   └── src/
│       ├── main.rs                # servidor HTTP
│       └── algoritmos/
│           ├── mod.rs             # HashMap de registro + executar()
│           └── fibonacci.rs       # pub fn executar()
├── wasm-go/
│   ├── go.mod
│   ├── main.go                    # entrada WASM: expõe wasmGoExecutar(nome, n)
│   └── algoritmos/
│       ├── registro.go
│       └── fibonacci.go
├── wasm-rust/
│   ├── Cargo.toml
│   └── src/
│       ├── lib.rs                 # expõe executar_algoritmo(nome, n) via wasm-bindgen
│       └── algoritmos/
│           ├── mod.rs
│           └── fibonacci.rs
└── scripts/
    ├── compilar.sh
    └── iniciar-backends.sh
```

### Como adicionar um novo algoritmo

1. Criar `algoritmos/<nome>/especificacao.json`, `implementacao.js`, `implementacao.go`, `implementacao.rs`
2. `backend-go/algoritmos/<nome>.go` - chama `Registrar("<nome>", executar)`
3. `backend-rust/src/algoritmos/<nome>.rs` - `pub fn executar(n: u32) -> u64`; adicionar entrada em `mod.rs`
4. `wasm-go/algoritmos/<nome>.go` - chama `Registrar("<nome>", executar)`
5. `wasm-rust/src/algoritmos/<nome>.rs` - `pub fn executar(n: u32) -> u64`; adicionar `match arm` em `mod.rs`
6. `frontend/algoritmos.js` - importar e registrar

Nenhuma alteração nos servidores HTTP, pontos de entrada WASM ou no runner.

---

## Tarefa 1: Esqueleto de Diretórios

**Passo 1: Criar todos os diretórios**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
mkdir -p \
  algoritmos/fibonacci \
  frontend/wasm \
  backend-go/algoritmos \
  backend-rust/src/algoritmos \
  wasm-go/algoritmos \
  wasm-rust/src/algoritmos \
  scripts
```

**Passo 2: Inicializar módulos Go**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare/backend-go
go mod init wasm-compare/backend-go

cd /home/carlos_almeida/privado/tcc/wasm-compare/wasm-go
go mod init wasm-compare/wasm-go
```

**Passo 3: Criar `backend-rust/Cargo.toml`**

```toml
[package]
name = "backend-rust"
version = "0.1.0"
edition = "2021"

[dependencies]
actix-web = "4"
actix-cors = "0.7"
serde = { version = "1", features = ["derive"] }
serde_json = "1"
```

**Passo 4: Criar `wasm-rust/Cargo.toml`**

```toml
[package]
name = "wasm-rust"
version = "0.1.0"
edition = "2021"

[lib]
crate-type = ["cdylib"]

[dependencies]
wasm-bindgen = "0.2"

[profile.release]
opt-level = 3
```

**Passo 5: Iniciar git e commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git init
touch frontend/wasm/.gitkeep
git add .
git commit -m "chore: esqueleto do projeto com estrutura modular de algoritmos"
```

---

## Tarefa 2: Algoritmo Fibonacci - Especificação e Implementação JS

**Arquivos:**
- Criar: `algoritmos/fibonacci/especificacao.json`
- Criar: `algoritmos/fibonacci/implementacao.js`

**Passo 1: Escrever `algoritmos/fibonacci/especificacao.json`**

```json
{
  "nome": "fibonacci",
  "descricao": "Fibonacci recursivo ingênuo - intencionalmente O(2^n) para estresse de CPU.",
  "n_padrao": 40,
  "tipo_resultado": "inteiro"
}
```

**Passo 2: Escrever `algoritmos/fibonacci/implementacao.js`**

```js
// Fibonacci recursivo ingênuo.
// A mesma lógica deve ser preservada em todas as implementações de linguagem.
export function executar(n) {
  if (n <= 1) return n;
  return executar(n - 1) + executar(n - 2);
}
```

**Passo 3: Verificação de sanidade**

```bash
node -e "
import('./algoritmos/fibonacci/implementacao.js').then(modulo => {
  console.assert(modulo.executar(10) === 55, 'fibonacci(10) deve ser 55');
  console.assert(modulo.executar(0) === 0,   'fibonacci(0) deve ser 0');
  console.assert(modulo.executar(1) === 1,   'fibonacci(1) deve ser 1');
  console.log('fibonacci JS: OK');
});
"
```

Esperado: `fibonacci JS: OK`

**Passo 4: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add algoritmos/fibonacci/
git commit -m "feat(algoritmos): especificação e implementação JS do fibonacci"
```

---

## Tarefa 3: Registro Go de Algoritmos + Fibonacci

**Arquivos:**
- Criar: `backend-go/algoritmos/registro.go`
- Criar: `backend-go/algoritmos/fibonacci.go`

**Passo 1: Escrever `backend-go/algoritmos/registro.go`**

```go
package algoritmos

// FuncaoAlgoritmo é o contrato que todo algoritmo deve satisfazer.
type FuncaoAlgoritmo func(n int) int

var registro = map[string]FuncaoAlgoritmo{}

// Registrar adiciona um algoritmo ao registro.
// Chamar a partir da função init() de cada algoritmo.
func Registrar(nome string, funcao FuncaoAlgoritmo) {
	registro[nome] = funcao
}

// Executar executa um algoritmo registrado pelo nome.
// Retorna (resultado, true) ou (0, false) se não encontrado.
func Executar(nome string, n int) (int, bool) {
	funcao, encontrado := registro[nome]
	if !encontrado {
		return 0, false
	}
	return funcao(n), true
}

// Listar retorna todos os nomes de algoritmos registrados.
func Listar() []string {
	nomes := make([]string, 0, len(registro))
	for nome := range registro {
		nomes = append(nomes, nome)
	}
	return nomes
}
```

**Passo 2: Escrever `backend-go/algoritmos/fibonacci.go`**

```go
package algoritmos

func init() {
	Registrar("fibonacci", fibonacci)
}

// fibonacci é intencionalmente ingênuo/recursivo - mesma lógica de todas as linguagens.
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}
```

**Passo 3: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add backend-go/algoritmos/
git commit -m "feat(backend-go): registro de algoritmos + fibonacci"
```

---

## Tarefa 4: Servidor HTTP Go

**Arquivos:**
- Criar: `backend-go/main.go`

**Passo 1: Escrever `backend-go/main.go`**

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"wasm-compare/backend-go/algoritmos"
	_ "wasm-compare/backend-go/algoritmos" // efeito colateral: registra todos os algoritmos
)

type requisicaoExecutar struct {
	Algoritmo string `json:"algoritmo"`
	N         int    `json:"n"`
}

type respostaExecutar struct {
	Algoritmo            string  `json:"algoritmo"`
	Resultado            int     `json:"resultado"`
	TempoProcessamentoMs float64 `json:"tempo_processamento_ms"`
}

func manipuladorExecutar(escritor http.ResponseWriter, requisicao *http.Request) {
	if requisicao.Method != http.MethodPost {
		http.Error(escritor, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	var corpo requisicaoExecutar
	if erro := json.NewDecoder(requisicao.Body).Decode(&corpo); erro != nil {
		http.Error(escritor, "requisição inválida", http.StatusBadRequest)
		return
	}

	// Medir APENAS a execução do algoritmo - sem overhead de HTTP/JSON.
	inicio := time.Now()
	resultado, encontrado := algoritmos.Executar(corpo.Algoritmo, corpo.N)
	decorrido := time.Since(inicio)

	if !encontrado {
		http.Error(escritor, "algoritmo não encontrado: "+corpo.Algoritmo, http.StatusNotFound)
		return
	}

	escritor.Header().Set("Content-Type", "application/json")
	json.NewEncoder(escritor).Encode(respostaExecutar{
		Algoritmo:            corpo.Algoritmo,
		Resultado:            resultado,
		TempoProcessamentoMs: float64(decorrido.Nanoseconds()) / 1e6,
	})
}

func manipuladorListar(escritor http.ResponseWriter, requisicao *http.Request) {
	escritor.Header().Set("Content-Type", "application/json")
	json.NewEncoder(escritor).Encode(map[string][]string{"algoritmos": algoritmos.Listar()})
}

func adicionarCORS(proximo http.HandlerFunc) http.HandlerFunc {
	return func(escritor http.ResponseWriter, requisicao *http.Request) {
		escritor.Header().Set("Access-Control-Allow-Origin", "*")
		escritor.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		escritor.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if requisicao.Method == http.MethodOptions {
			escritor.WriteHeader(http.StatusNoContent)
			return
		}
		proximo(escritor, requisicao)
	}
}

func main() {
	http.HandleFunc("/executar", adicionarCORS(manipuladorExecutar))
	http.HandleFunc("/algoritmos", adicionarCORS(manipuladorListar))
	log.Println("Backend Go escutando em :17843")
	log.Fatal(http.ListenAndServe(":17843", nil))
}
```

**Passo 2: Compilar e testar**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare/backend-go
go build -o servidor-go .
./servidor-go &
sleep 0.5
curl -s -X POST http://localhost:17843/executar \
  -H "Content-Type: application/json" \
  -d '{"algoritmo":"fibonacci","n":10}'
# Esperado: {"algoritmo":"fibonacci","resultado":55,"tempo_processamento_ms":...}
curl -s http://localhost:17843/algoritmos
# Esperado: {"algoritmos":["fibonacci"]}
kill %1
```

**Passo 3: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add backend-go/
git commit -m "feat(backend-go): servidor HTTP na porta 17843 com despacho por registro"
```

---

## Tarefa 5: Registro Rust de Algoritmos + Fibonacci

**Arquivos:**
- Criar: `backend-rust/src/algoritmos/mod.rs`
- Criar: `backend-rust/src/algoritmos/fibonacci.rs`

**Passo 1: Escrever `backend-rust/src/algoritmos/mod.rs`**

```rust
pub mod fibonacci;

use std::collections::HashMap;

pub type FuncaoAlgoritmo = fn(u32) -> u64;

pub fn criar_registro() -> HashMap<&'static str, FuncaoAlgoritmo> {
    let mut registro: HashMap<&'static str, FuncaoAlgoritmo> = HashMap::new();
    registro.insert("fibonacci", fibonacci::executar);
    // Para adicionar novo algoritmo: registro.insert("nome", modulo::executar);
    registro
}
```

**Passo 2: Escrever `backend-rust/src/algoritmos/fibonacci.rs`**

```rust
// Fibonacci recursivo ingênuo - mesma lógica de todas as linguagens.
pub fn executar(n: u32) -> u64 {
    if n <= 1 {
        return n as u64;
    }
    executar(n - 1) + executar(n - 2)
}
```

**Passo 3: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add backend-rust/src/algoritmos/
git commit -m "feat(backend-rust): registro de algoritmos + fibonacci"
```

---

## Tarefa 6: Servidor HTTP Rust

**Arquivos:**
- Criar: `backend-rust/src/main.rs`

**Passo 1: Escrever `backend-rust/src/main.rs`**

```rust
mod algoritmos;

use actix_cors::Cors;
use actix_web::{get, post, web, App, HttpResponse, HttpServer};
use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Deserialize)]
struct RequisicaoExecutar {
    algoritmo: String,
    n: u32,
}

#[derive(Serialize)]
struct RespostaExecutar {
    algoritmo: String,
    resultado: u64,
    tempo_processamento_ms: f64,
}

#[post("/executar")]
async fn manipulador_executar(corpo: web::Json<RequisicaoExecutar>) -> HttpResponse {
    let registro = algoritmos::criar_registro();
    match registro.get(corpo.algoritmo.as_str()) {
        None => HttpResponse::NotFound()
            .body(format!("algoritmo não encontrado: {}", corpo.algoritmo)),
        Some(funcao_algoritmo) => {
            // Medir APENAS a execução do algoritmo - sem overhead de HTTP/JSON.
            let inicio = Instant::now();
            let resultado = funcao_algoritmo(corpo.n);
            let decorrido_ms = inicio.elapsed().as_nanos() as f64 / 1_000_000.0;

            HttpResponse::Ok().json(RespostaExecutar {
                algoritmo: corpo.algoritmo.clone(),
                resultado,
                tempo_processamento_ms: decorrido_ms,
            })
        }
    }
}

#[get("/algoritmos")]
async fn manipulador_listar() -> HttpResponse {
    let registro = algoritmos::criar_registro();
    let nomes: Vec<&str> = registro.keys().copied().collect();
    HttpResponse::Ok().json(serde_json::json!({ "algoritmos": nomes }))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    println!("Backend Rust escutando em :17844");
    HttpServer::new(|| {
        let cors = Cors::default()
            .allow_any_origin()
            .allow_any_method()
            .allow_any_header();
        App::new()
            .wrap(cors)
            .service(manipulador_executar)
            .service(manipulador_listar)
    })
    .bind("0.0.0.0:17844")?
    .run()
    .await
}
```

**Passo 2: Compilar e testar**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare/backend-rust
cargo build --release 2>&1 | tail -5
./target/release/backend-rust &
sleep 1
curl -s -X POST http://localhost:17844/executar \
  -H "Content-Type: application/json" \
  -d '{"algoritmo":"fibonacci","n":10}'
# Esperado: {"algoritmo":"fibonacci","resultado":55,"tempo_processamento_ms":...}
kill %1
```

**Passo 3: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add backend-rust/
git commit -m "feat(backend-rust): servidor HTTP na porta 17844 com despacho por registro"
```

---

## Tarefa 7: Módulo WASM Go

**Arquivos:**
- Criar: `wasm-go/algoritmos/registro.go`
- Criar: `wasm-go/algoritmos/fibonacci.go`
- Criar: `wasm-go/main.go`

**Passo 1: Escrever `wasm-go/algoritmos/registro.go`**

```go
package algoritmos

type FuncaoAlgoritmo func(n int) int

var registro = map[string]FuncaoAlgoritmo{}

func Registrar(nome string, funcao FuncaoAlgoritmo) {
	registro[nome] = funcao
}

func Executar(nome string, n int) (int, bool) {
	funcao, encontrado := registro[nome]
	if !encontrado {
		return 0, false
	}
	return funcao(n), true
}
```

**Passo 2: Escrever `wasm-go/algoritmos/fibonacci.go`**

```go
package algoritmos

func init() {
	Registrar("fibonacci", fibonacci)
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}
```

**Passo 3: Escrever `wasm-go/main.go`**

```go
//go:build js && wasm

package main

import (
	"syscall/js"
	"time"

	"wasm-compare/wasm-go/algoritmos"
	_ "wasm-compare/wasm-go/algoritmos"
)

// wasmGoExecutar é exposta ao JavaScript como window.wasmGoExecutar(nomeAlgoritmo, n).
// Retorna { resultado, tempo_processamento_ms } ou null se algoritmo desconhecido.
func wasmGoExecutar(this js.Value, argumentos []js.Value) interface{} {
	nome := argumentos[0].String()
	n := argumentos[1].Int()

	inicio := time.Now()
	resultado, encontrado := algoritmos.Executar(nome, n)
	decorridoMs := float64(time.Since(inicio).Nanoseconds()) / 1e6

	if !encontrado {
		js.Global().Get("console").Call("error", "algoritmo desconhecido: "+nome)
		return nil
	}

	return js.ValueOf(map[string]interface{}{
		"resultado":              resultado,
		"tempo_processamento_ms": decorridoMs,
	})
}

func main() {
	js.Global().Set("wasmGoExecutar", js.FuncOf(wasmGoExecutar))
	select {} // manter o runtime Go ativo
}
```

**Passo 4: Compilar**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare/wasm-go
GOOS=js GOARCH=wasm go build -o ../frontend/wasm/algoritmos_go.wasm .
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" ../frontend/wasm/wasm_exec.js
ls -lh ../frontend/wasm/
# Esperado: algoritmos_go.wasm, wasm_exec.js
```

**Passo 5: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add wasm-go/ frontend/wasm/algoritmos_go.wasm frontend/wasm/wasm_exec.js
git commit -m "feat(wasm-go): módulo WASM com despacho por registro de algoritmos"
```

---

## Tarefa 8: Módulo WASM Rust

**Arquivos:**
- Criar: `wasm-rust/src/algoritmos/mod.rs`
- Criar: `wasm-rust/src/algoritmos/fibonacci.rs`
- Criar: `wasm-rust/src/lib.rs`

**Passo 1: Escrever `wasm-rust/src/algoritmos/mod.rs`**

```rust
pub mod fibonacci;

pub fn executar(nome: &str, n: u32) -> Option<u64> {
    match nome {
        "fibonacci" => Some(fibonacci::executar(n)),
        // Para adicionar novo algoritmo: "nome" => Some(modulo::executar(n)),
        _ => None,
    }
}
```

**Passo 2: Escrever `wasm-rust/src/algoritmos/fibonacci.rs`**

```rust
// Fibonacci recursivo ingênuo - mesma lógica de todas as linguagens.
pub fn executar(n: u32) -> u64 {
    if n <= 1 {
        return n as u64;
    }
    executar(n - 1) + executar(n - 2)
}
```

**Passo 3: Escrever `wasm-rust/src/lib.rs`**

```rust
mod algoritmos;

use wasm_bindgen::prelude::*;

/// executar_algoritmo é o único ponto de entrada exposto ao JavaScript.
/// nome: nome do algoritmo (ex: "fibonacci")
/// n:    entrada do algoritmo
/// Retorna o resultado. A temporização é medida pelo caller JS via performance.now().
/// Lança exceção JS se o nome do algoritmo for desconhecido.
#[wasm_bindgen]
pub fn executar_algoritmo(nome: &str, n: u32) -> u64 {
    algoritmos::executar(nome, n)
        .unwrap_or_else(|| panic!("algoritmo desconhecido: {}", nome))
}
```

**Passo 4: Compilar**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare/wasm-rust
wasm-pack build --target web --out-dir ../frontend/wasm/rust-pkg
ls ../frontend/wasm/rust-pkg/
# Esperado: wasm_rust.js, wasm_rust_bg.wasm
```

**Passo 5: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add wasm-rust/ frontend/wasm/rust-pkg/
git commit -m "feat(wasm-rust): módulo WASM com despacho por registro de algoritmos"
```

---

## Tarefa 9: Frontend - Registro JS de Algoritmos

**Arquivos:**
- Criar: `frontend/algoritmos.js`

**Passo 1: Escrever `frontend/algoritmos.js`**

```js
// algoritmos.js - registro JS de algoritmos.
// Importar cada módulo de algoritmo e registrá-lo aqui.
// Este é o ÚNICO arquivo a atualizar (no lado JS) ao adicionar um novo algoritmo.

import { executar as executarFibonacci } from '../algoritmos/fibonacci/implementacao.js';

const registro = {
  fibonacci: executarFibonacci,
};

/**
 * executarAlgoritmoJS - executa um algoritmo JS registrado.
 * @param {string} nome
 * @param {number} n
 * @returns {number} resultado
 */
export function executarAlgoritmoJS(nome, n) {
  const funcao = registro[nome];
  if (!funcao) throw new Error(`Algoritmo desconhecido: ${nome}`);
  return funcao(n);
}

export function listarAlgoritmos() {
  return Object.keys(registro);
}
```

**Passo 2: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add frontend/algoritmos.js
git commit -m "feat(frontend): registro JS de algoritmos"
```

---

## Tarefa 10: Frontend - Runner de Benchmark

**Arquivos:**
- Criar: `frontend/runner.js`

**Passo 1: Escrever `frontend/runner.js`**

```js
// runner.js - orquestrador agnóstico de benchmark.
// Carregado como script clássico; recebe dependências injetadas pelo index.html.

const EXECUCOES_AQUECIMENTO = 10;
const EXECUCOES_BENCHMARK = 30;
const URL_BACKEND_GO   = 'http://localhost:17843/executar';
const URL_BACKEND_RUST = 'http://localhost:17844/executar';

// ── Construtor de resultado ────────────────────────────────────────────────────

function criarResultado(metodo, linguagem, ambiente, algoritmo, entrada, tempoTotal, tempoProcessamento) {
  return {
    metodo,
    linguagem,
    ambiente,
    algoritmo,
    entrada,
    tempo_total_ms: tempoTotal,
    tempo_processamento_ms: tempoProcessamento,
    tempo_rede_ms: ambiente === 'backend' ? tempoTotal - tempoProcessamento : 0,
  };
}

// ── Executores por método ──────────────────────────────────────────────────────

function executarJS(algoritmo, entrada, executarAlgoritmoJS) {
  const tempoInicio = performance.now();
  executarAlgoritmoJS(algoritmo, entrada);
  const decorrido = performance.now() - tempoInicio;
  return criarResultado('js', 'js', 'frontend', algoritmo, entrada, decorrido, decorrido);
}

function executarWasmGo(algoritmo, entrada) {
  const tempoInicio = performance.now();
  const retorno = window.wasmGoExecutar(algoritmo, entrada);
  const tempoTotal = performance.now() - tempoInicio;
  const tempoProcessamento = retorno?.tempo_processamento_ms ?? tempoTotal;
  return criarResultado('wasm_go', 'go', 'frontend', algoritmo, entrada, tempoTotal, tempoProcessamento);
}

function executarWasmRust(algoritmo, entrada, funcaoWasmRust) {
  // WASM Rust é síncrono; performance.now() em torno da chamada É o tempo de processamento.
  const tempoInicio = performance.now();
  funcaoWasmRust(algoritmo, entrada);
  const decorrido = performance.now() - tempoInicio;
  return criarResultado('wasm_rust', 'rust', 'frontend', algoritmo, entrada, decorrido, decorrido);
}

async function executarBackend(url, metodo, linguagem, algoritmo, entrada) {
  const tempoInicio = performance.now();
  const resposta = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ algoritmo, n: entrada }),
  });
  const dados = await resposta.json();
  const tempoTotal = performance.now() - tempoInicio;
  return criarResultado(metodo, linguagem, 'backend', algoritmo, entrada, tempoTotal, dados.tempo_processamento_ms);
}

// ── Exportação pública ─────────────────────────────────────────────────────────

/**
 * executarBenchmark - executa os 5 métodos para um algoritmo e entrada dados.
 *
 * @param {object} opcoes
 * @param {string}   opcoes.algoritmo           - nome do algoritmo (ex: "fibonacci")
 * @param {number}   opcoes.entrada             - entrada do algoritmo
 * @param {function} opcoes.executarAlgoritmoJS - de algoritmos.js
 * @param {function} opcoes.funcaoWasmRust      - executar_algoritmo(nome, n) do wasm-rust
 * @param {function} [opcoes.aoProgresso]       - callback(nomeMetodo, iteracao, total)
 * @returns {Promise<Array>}
 */
async function executarBenchmark({ algoritmo, entrada, executarAlgoritmoJS, funcaoWasmRust, aoProgresso = () => {} }) {
  const total = EXECUCOES_AQUECIMENTO + EXECUCOES_BENCHMARK;

  const metodos = [
    { rotulo: 'js',           executar: () => executarJS(algoritmo, entrada, executarAlgoritmoJS) },
    { rotulo: 'wasm_go',      executar: () => executarWasmGo(algoritmo, entrada) },
    { rotulo: 'wasm_rust',    executar: () => executarWasmRust(algoritmo, entrada, funcaoWasmRust) },
    { rotulo: 'backend_go',   executar: () => executarBackend(URL_BACKEND_GO,   'backend_go',   'go',   algoritmo, entrada) },
    { rotulo: 'backend_rust', executar: () => executarBackend(URL_BACKEND_RUST, 'backend_rust', 'rust', algoritmo, entrada) },
  ];

  const todosResultados = [];

  for (const metodo of metodos) {
    aoProgresso(metodo.rotulo, 0, total);

    // Aquecimento: executar e descartar.
    for (let iteracao = 0; iteracao < EXECUCOES_AQUECIMENTO; iteracao++) {
      await metodo.executar();
      aoProgresso(metodo.rotulo, iteracao + 1, total);
    }

    // Iterações medidas.
    for (let iteracao = 0; iteracao < EXECUCOES_BENCHMARK; iteracao++) {
      const resultado = await metodo.executar();
      todosResultados.push(resultado);
      aoProgresso(metodo.rotulo, EXECUCOES_AQUECIMENTO + iteracao + 1, total);
    }
  }

  return todosResultados;
}

/**
 * exportarResultadosJSON - dispara download no navegador com o array de resultados.
 */
function exportarResultadosJSON(resultados, nomeArquivo = 'benchmark-resultados.json') {
  const blob = new Blob([JSON.stringify(resultados, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const ancora = document.createElement('a');
  ancora.href = url;
  ancora.download = nomeArquivo;
  ancora.click();
  URL.revokeObjectURL(url);
}
```

**Passo 2: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add frontend/runner.js
git commit -m "feat(frontend): runner agnóstico de benchmark de algoritmos"
```

---

## Tarefa 11: Frontend - HTML

**Arquivos:**
- Criar: `frontend/index.html`

**Passo 1: Escrever `frontend/index.html`**

```html
<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>WASM Benchmark</title>
  <style>
    body { font-family: monospace; max-width: 960px; margin: 2rem auto; padding: 0 1rem; background: #0d1117; color: #c9d1d9; }
    h1 { color: #58a6ff; margin-bottom: 0.25rem; }
    p.subtitulo { color: #8b949e; margin-top: 0; }
    label { display: block; margin: 0.8rem 0 0.2rem; font-size: 0.9rem; color: #8b949e; }
    select, input[type=number] { background: #161b22; color: #c9d1d9; border: 1px solid #30363d; padding: 0.4rem 0.6rem; }
    button { background: #238636; color: white; border: none; padding: 0.55rem 1.3rem; cursor: pointer; margin-top: 1rem; }
    button:disabled { background: #3d444d; cursor: not-allowed; }
    #botao-exportar { background: #1f6feb; display: none; margin-left: 0.5rem; }
    #progresso { margin-top: 0.8rem; min-height: 1.2rem; color: #8b949e; font-size: 0.85rem; }
    .estatisticas { display: flex; gap: 1rem; flex-wrap: wrap; margin-top: 1rem; }
    .card-estatistica { background: #161b22; border: 1px solid #30363d; padding: 0.5rem 0.9rem; min-width: 130px; }
    .card-estatistica strong { display: block; color: #58a6ff; font-size: 0.75rem; text-transform: uppercase; }
    .card-estatistica span { font-size: 1.05rem; }
    table { width: 100%; border-collapse: collapse; margin-top: 1.2rem; font-size: 0.82rem; }
    th { background: #161b22; border: 1px solid #30363d; padding: 0.35rem 0.6rem; text-align: left; color: #58a6ff; }
    td { border: 1px solid #30363d; padding: 0.35rem 0.6rem; }
    tr:nth-child(even) td { background: #0d1117; }
  </style>
</head>
<body>
  <h1>WASM Benchmark</h1>
  <p class="subtitulo">JS &middot; WASM Go &middot; WASM Rust &middot; Backend Go (:17843) &middot; Backend Rust (:17844)</p>

  <label for="seletor-algoritmo">Algoritmo:</label>
  <select id="seletor-algoritmo"><option value="fibonacci">fibonacci</option></select>

  <label for="entrada-n">Entrada n (recomendado: 35–45):</label>
  <input type="number" id="entrada-n" value="40" min="1" max="50" />

  <br />
  <button id="botao-executar">Executar Benchmark</button>
  <button id="botao-exportar">Exportar JSON</button>

  <div id="progresso">Carregando módulos WASM...</div>
  <div id="estatisticas" class="estatisticas"></div>
  <div id="container-tabela"></div>

  <!-- Runtime WASM Go -->
  <script src="wasm/wasm_exec.js"></script>

  <script type="module">
    import init, { executar_algoritmo } from './wasm/rust-pkg/wasm_rust.js';
    import { executarAlgoritmoJS, listarAlgoritmos } from './algoritmos.js';

    // Expor para scripts clássicos via window
    window._executarAlgoritmoJS = executarAlgoritmoJS;
    window._listarAlgoritmos = listarAlgoritmos;

    // ── Carregar WASM Go ──────────────────────────────────────────────────────
    async function carregarWasmGo() {
      const runtime = new Go();
      const modulo = await WebAssembly.instantiateStreaming(
        fetch('wasm/algoritmos_go.wasm'),
        runtime.importObject
      );
      runtime.run(modulo.instance);
      // window.wasmGoExecutar agora disponível
    }

    let funcaoWasmRust = null;

    try {
      await Promise.all([
        carregarWasmGo(),
        init().then(() => { funcaoWasmRust = executar_algoritmo; }),
      ]);
      definirProgresso('Módulos WASM prontos.');
    } catch (erro) {
      definirProgresso('Erro ao carregar WASM: ' + erro.message);
      console.error(erro);
      document.getElementById('botao-executar').disabled = true;
    }

    // Preencher seletor de algoritmos
    const seletorAlgoritmo = document.getElementById('seletor-algoritmo');
    seletorAlgoritmo.innerHTML = listarAlgoritmos()
      .map(algoritmo => `<option value="${algoritmo}">${algoritmo}</option>`)
      .join('');

    // ── Auxiliares de UI ──────────────────────────────────────────────────────
    let todosResultados = [];

    function definirProgresso(mensagem) {
      document.getElementById('progresso').textContent = mensagem;
    }

    function renderizarEstatisticas(resultados) {
      const porMetodo = {};
      for (const resultado of resultados) {
        (porMetodo[resultado.metodo] = porMetodo[resultado.metodo] || []).push(resultado.tempo_total_ms);
      }
      document.getElementById('estatisticas').innerHTML = Object.entries(porMetodo)
        .map(([metodo, tempos]) => {
          const media = (tempos.reduce((acumulador, valor) => acumulador + valor, 0) / tempos.length).toFixed(2);
          return `<div class="card-estatistica"><strong>${metodo}</strong><span>${media} ms</span></div>`;
        }).join('');
    }

    function renderizarTabela(resultados) {
      const colunas = ['metodo','linguagem','ambiente','algoritmo','entrada',
                       'tempo_total_ms','tempo_processamento_ms','tempo_rede_ms'];
      const cabecalho = colunas.map(coluna => `<th>${coluna}</th>`).join('');
      const linhas = resultados.map(resultado =>
        `<tr>${colunas.map(coluna => `<td>${typeof resultado[coluna] === 'number' ? resultado[coluna].toFixed(3) : resultado[coluna]}</td>`).join('')}</tr>`
      ).join('');
      document.getElementById('container-tabela').innerHTML =
        `<table><thead><tr>${cabecalho}</tr></thead><tbody>${linhas}</tbody></table>`;
    }

    // ── Botão executar ────────────────────────────────────────────────────────
    document.getElementById('botao-executar').addEventListener('click', async () => {
      const algoritmo = document.getElementById('seletor-algoritmo').value;
      const entrada = parseInt(document.getElementById('entrada-n').value, 10);
      const botaoExecutar = document.getElementById('botao-executar');
      botaoExecutar.disabled = true;
      document.getElementById('botao-exportar').style.display = 'none';
      document.getElementById('estatisticas').innerHTML = '';
      document.getElementById('container-tabela').innerHTML = '';
      todosResultados = [];

      try {
        todosResultados = await executarBenchmark({
          algoritmo,
          entrada,
          executarAlgoritmoJS: window._executarAlgoritmoJS,
          funcaoWasmRust,
          aoProgresso: (metodo, iteracao, total) =>
            definirProgresso(`[${metodo}] ${iteracao}/${total}`),
        });
        definirProgresso(`Concluído - ${todosResultados.length} medições.`);
        renderizarEstatisticas(todosResultados);
        renderizarTabela(todosResultados);
        document.getElementById('botao-exportar').style.display = 'inline';
      } catch (erro) {
        definirProgresso('Erro: ' + erro.message);
        console.error(erro);
      } finally {
        botaoExecutar.disabled = false;
      }
    });

    document.getElementById('botao-exportar').addEventListener('click', () => {
      const algoritmo = document.getElementById('seletor-algoritmo').value;
      exportarResultadosJSON(todosResultados, `benchmark-${algoritmo}.json`);
    });
  </script>

  <!-- runner.js como script clássico (executarBenchmark + exportarResultadosJSON como globais) -->
  <script src="runner.js"></script>
</body>
</html>
```

**Passo 2: Commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add frontend/index.html
git commit -m "feat(frontend): HTML conectado ao runner modular de algoritmos"
```

---

## Tarefa 12: Scripts de Compilação e README

**Arquivos:**
- Criar: `scripts/compilar.sh`
- Criar: `scripts/iniciar-backends.sh`
- Criar: `README.md`

**Passo 1: Escrever `scripts/compilar.sh`**

```bash
#!/usr/bin/env bash
set -e
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"

echo "==> [1/4] Compilando WASM Go..."
cd "$RAIZ/wasm-go"
GOOS=js GOARCH=wasm go build -o ../frontend/wasm/algoritmos_go.wasm .
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" ../frontend/wasm/wasm_exec.js

echo "==> [2/4] Compilando WASM Rust..."
cd "$RAIZ/wasm-rust"
wasm-pack build --target web --out-dir ../frontend/wasm/rust-pkg

echo "==> [3/4] Compilando backend Go..."
cd "$RAIZ/backend-go"
go build -o servidor-go .

echo "==> [4/4] Compilando backend Rust..."
cd "$RAIZ/backend-rust"
cargo build --release

echo ""
echo "Compilação completa."
echo "  Terminal 1: ./scripts/iniciar-backends.sh"
echo "  Terminal 2: npx http-server frontend -p 3000 --cors"
echo "  Navegador:  http://localhost:3000"
```

**Passo 2: Escrever `scripts/iniciar-backends.sh`**

```bash
#!/usr/bin/env bash
set -e
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"

echo "Iniciando backend Go em :17843..."
"$RAIZ/backend-go/servidor-go" &
PID_GO=$!

echo "Iniciando backend Rust em :17844..."
"$RAIZ/backend-rust/target/release/backend-rust" &
PID_RUST=$!

echo "PIDs: Go=$PID_GO Rust=$PID_RUST"
echo "Pressione Ctrl+C para encerrar ambos."
trap "kill $PID_GO $PID_RUST 2>/dev/null; exit" INT TERM
wait
```

**Passo 3: Escrever `README.md`**

```markdown
# WASM Benchmark

Compara o mesmo algoritmo em 5 ambientes de execução:

| Método        | Linguagem | Ambiente | Porta |
|---------------|-----------|----------|-------|
| `js`          | JS        | frontend | -     |
| `wasm_go`     | Go        | frontend | -     |
| `wasm_rust`   | Rust      | frontend | -     |
| `backend_go`  | Go        | backend  | 17843 |
| `backend_rust`| Rust      | backend  | 17844 |

## Requisitos

- Go 1.24+ (`go version`)
- Rust 1.93+ (`rustc --version`)
- wasm-pack (`cargo install wasm-pack`)
- `rustup target add wasm32-unknown-unknown`
- Node v22+ (`node --version`)

## Compilar e Executar

```bash
chmod +x scripts/*.sh
./scripts/compilar.sh

# Terminal 1
./scripts/iniciar-backends.sh

# Terminal 2
npx http-server frontend -p 3000 --cors
# Abrir http://localhost:3000
```

## Adicionar um Novo Algoritmo

1. Criar `algoritmos/<nome>/especificacao.json`, `implementacao.js`, `implementacao.go`, `implementacao.rs`
2. `backend-go/algoritmos/<nome>.go` - chama `Registrar("<nome>", executar)`
3. `backend-rust/src/algoritmos/<nome>.rs` - `pub fn executar(n: u32) -> u64`; adicionar entrada em `mod.rs`
4. `wasm-go/algoritmos/<nome>.go` - chama `Registrar("<nome>", executar)`
5. `wasm-rust/src/algoritmos/<nome>.rs` - `pub fn executar(n: u32) -> u64`; adicionar `match arm` em `mod.rs`
6. `frontend/algoritmos.js` - importar e registrar

Nenhuma alteração nos servidores HTTP, pontos de entrada WASM ou no runner.

## Formato de Saída

```json
{
  "metodo": "wasm_rust",
  "linguagem": "rust",
  "ambiente": "frontend",
  "algoritmo": "fibonacci",
  "entrada": 40,
  "tempo_total_ms": 123.456,
  "tempo_processamento_ms": 123.456,
  "tempo_rede_ms": 0
}
```

- Aquecimento: 10 execuções descartadas por método
- Medido: 30 execuções por método → 150 resultados no total
- `tempo_rede_ms` é relevante apenas para métodos backend
```

**Passo 4: Tornar scripts executáveis e commit**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
chmod +x scripts/compilar.sh scripts/iniciar-backends.sh
git add scripts/ README.md
git commit -m "chore: scripts de compilação e README"
```

---

## Tarefa 13: Verificação End-to-End

**Passo 1: Compilação completa**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
./scripts/compilar.sh
```

Esperado: 4 etapas de compilação concluídas sem erros.

**Passo 2: Verificar backend Go**

```bash
./backend-go/servidor-go &
sleep 0.5
curl -s -X POST http://localhost:17843/executar \
  -H "Content-Type: application/json" \
  -d '{"algoritmo":"fibonacci","n":35}'
# Esperado: {"algoritmo":"fibonacci","resultado":9227465,"tempo_processamento_ms":...}
curl -s http://localhost:17843/algoritmos
# Esperado: {"algoritmos":["fibonacci"]}
kill %1
```

**Passo 3: Verificar backend Rust**

```bash
./backend-rust/target/release/backend-rust &
sleep 1
curl -s -X POST http://localhost:17844/executar \
  -H "Content-Type: application/json" \
  -d '{"algoritmo":"fibonacci","n":35}'
# Esperado: {"algoritmo":"fibonacci","resultado":9227465,"tempo_processamento_ms":...}
kill %1
```

**Passo 4: Verificar artefatos WASM**

```bash
ls -lh frontend/wasm/
# Deve conter: algoritmos_go.wasm, wasm_exec.js, rust-pkg/wasm_rust_bg.wasm, rust-pkg/wasm_rust.js
```

**Passo 5: Servir frontend e testar no navegador**

```bash
npx http-server frontend -p 3000 --cors
# Abrir http://localhost:3000
# Selecionar fibonacci, definir n=40, clicar "Executar Benchmark"
# Esperado: 150 linhas na tabela, média ms exibida por método
# Clicar "Exportar JSON" - baixar benchmark-fibonacci.json com 150 objetos
```

**Passo 6: Commit final**

```bash
cd /home/carlos_almeida/privado/tcc/wasm-compare
git add .
git commit -m "chore: verificação end-to-end concluída"
```

---

## Referência Rápida

| O quê                    | Comando / Valor                                                          |
|--------------------------|--------------------------------------------------------------------------|
| Compilação completa      | `./scripts/compilar.sh`                                                  |
| Iniciar backends         | `./scripts/iniciar-backends.sh`                                          |
| Iniciar frontend         | `npx http-server frontend -p 3000 --cors`                                |
| Backend Go               | `:17843` - `POST /executar` `{"algoritmo":"fibonacci","n":40}`           |
| Backend Rust             | `:17844` - `POST /executar` `{"algoritmo":"fibonacci","n":40}`           |
| Listar algoritmos        | `GET /algoritmos` em qualquer backend                                    |
