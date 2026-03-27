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
