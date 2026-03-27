import { executar as executarFibonacci } from '../algoritmos/fibonacci/implementacao.js';

const registro = {
  fibonacci: executarFibonacci,
};

export function executarAlgoritmoJS(nome, n) {
  const funcao = registro[nome];
  if (!funcao) throw new Error(`Algoritmo desconhecido: ${nome}`);
  return funcao(n);
}

export function listarAlgoritmos() {
  return Object.keys(registro);
}
