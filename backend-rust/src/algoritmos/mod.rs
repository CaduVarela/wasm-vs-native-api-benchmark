pub mod fibonacci;

use std::collections::HashMap;

pub type FuncaoAlgoritmo = fn(u32) -> u64;

pub fn criar_registro() -> HashMap<&'static str, FuncaoAlgoritmo> {
    let mut registro: HashMap<&'static str, FuncaoAlgoritmo> = HashMap::new();
    registro.insert("fibonacci", fibonacci::executar);
    registro
}
