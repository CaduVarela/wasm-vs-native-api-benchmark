// Fibonacci recursivo ingênuo.
// A mesma lógica deve ser preservada em todas as implementações de linguagem.
export function executar(n) {
  if (n <= 1) return n;
  return executar(n - 1) + executar(n - 2);
}
