pub mod fibonacci;

pub fn executar(nome: &str, n: u32) -> Option<u64> {
    match nome {
        "fibonacci" => Some(fibonacci::executar(n)),
        _ => None,
    }
}
