const EXECUCOES_AQUECIMENTO = 10;
const EXECUCOES_BENCHMARK = 30;
const URL_BACKEND_GO   = 'http://localhost:17843/executar';
const URL_BACKEND_RUST = 'http://localhost:17844/executar';

function criarResultado(metodo, linguagem, ambiente, algoritmo, entrada, tempoTotal, tempoProcessamento) {
  return {
    metodo,
    linguagem,
    ambiente,
    algoritmo,
    entrada,
    tempo_total_ms: tempoTotal,
    tempo_processamento_ms: tempoProcessamento,
    tempo_rede_ms: ambiente === 'backend' ? tempoTotal - tempoProcessamento : 0,
  };
}

function executarJS(algoritmo, entrada, executarAlgoritmoJS) {
  const tempoInicio = performance.now();
  executarAlgoritmoJS(algoritmo, entrada);
  const decorrido = performance.now() - tempoInicio;
  return criarResultado('js', 'js', 'frontend', algoritmo, entrada, decorrido, decorrido);
}

function executarWasmGo(algoritmo, entrada) {
  const tempoInicio = performance.now();
  const retorno = window.wasmGoExecutar(algoritmo, entrada);
  const tempoTotal = performance.now() - tempoInicio;
  const tempoProcessamento = retorno?.tempo_processamento_ms ?? tempoTotal;
  return criarResultado('wasm_go', 'go', 'frontend', algoritmo, entrada, tempoTotal, tempoProcessamento);
}

function executarWasmRust(algoritmo, entrada, funcaoWasmRust) {
  const tempoInicio = performance.now();
  funcaoWasmRust(algoritmo, entrada);
  const decorrido = performance.now() - tempoInicio;
  return criarResultado('wasm_rust', 'rust', 'frontend', algoritmo, entrada, decorrido, decorrido);
}

async function executarBackend(url, metodo, linguagem, algoritmo, entrada) {
  const tempoInicio = performance.now();
  const resposta = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ algoritmo, n: entrada }),
  });
  const dados = await resposta.json();
  const tempoTotal = performance.now() - tempoInicio;
  return criarResultado(metodo, linguagem, 'backend', algoritmo, entrada, tempoTotal, dados.tempo_processamento_ms);
}

async function executarBenchmark({ algoritmo, entrada, executarAlgoritmoJS, funcaoWasmRust, aoProgresso = () => {} }) {
  const total = EXECUCOES_AQUECIMENTO + EXECUCOES_BENCHMARK;

  const metodos = [
    { rotulo: 'js',           executar: () => executarJS(algoritmo, entrada, executarAlgoritmoJS) },
    { rotulo: 'wasm_go',      executar: () => executarWasmGo(algoritmo, entrada) },
    { rotulo: 'wasm_rust',    executar: () => executarWasmRust(algoritmo, entrada, funcaoWasmRust) },
    { rotulo: 'backend_go',   executar: () => executarBackend(URL_BACKEND_GO,   'backend_go',   'go',   algoritmo, entrada) },
    { rotulo: 'backend_rust', executar: () => executarBackend(URL_BACKEND_RUST, 'backend_rust', 'rust', algoritmo, entrada) },
  ];

  const todosResultados = [];

  for (const metodo of metodos) {
    aoProgresso(metodo.rotulo, 0, total);

    for (let iteracao = 0; iteracao < EXECUCOES_AQUECIMENTO; iteracao++) {
      await metodo.executar();
      aoProgresso(metodo.rotulo, iteracao + 1, total);
    }

    for (let iteracao = 0; iteracao < EXECUCOES_BENCHMARK; iteracao++) {
      const resultado = await metodo.executar();
      todosResultados.push(resultado);
      aoProgresso(metodo.rotulo, EXECUCOES_AQUECIMENTO + iteracao + 1, total);
    }
  }

  return todosResultados;
}

function exportarResultadosJSON(resultados, nomeArquivo = 'benchmark-resultados.json') {
  const blob = new Blob([JSON.stringify(resultados, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const ancora = document.createElement('a');
  ancora.href = url;
  ancora.download = nomeArquivo;
  ancora.click();
  URL.revokeObjectURL(url);
}
