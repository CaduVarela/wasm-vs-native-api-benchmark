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
