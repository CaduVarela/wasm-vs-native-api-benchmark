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

	// Medir APENAS a execução do algoritmo — sem overhead de HTTP/JSON.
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
