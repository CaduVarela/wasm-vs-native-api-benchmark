package algoritmos

func init() {
    Registrar("fibonacci", fibonacci)
}

// fibonacci é intencionalmente ingênuo/recursivo — mesma lógica de todas as linguagens.
func fibonacci(n int) int {
    if n <= 1 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}
