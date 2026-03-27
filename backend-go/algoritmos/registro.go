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
