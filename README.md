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
