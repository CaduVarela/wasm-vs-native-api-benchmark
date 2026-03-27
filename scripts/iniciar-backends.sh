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
