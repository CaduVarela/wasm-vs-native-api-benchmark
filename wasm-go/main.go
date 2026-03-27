//go:build js && wasm

package main

import (
	"syscall/js"
	"time"

	"wasm-compare/wasm-go/algoritmos"
	_ "wasm-compare/wasm-go/algoritmos"
)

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
	select {}
}
