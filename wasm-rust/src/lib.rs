mod algoritmos;

use wasm_bindgen::prelude::*;

#[wasm_bindgen]
pub fn executar_algoritmo(nome: &str, n: u32) -> u64 {
    algoritmos::executar(nome, n)
        .unwrap_or_else(|| panic!("algoritmo desconhecido: {}", nome))
}
