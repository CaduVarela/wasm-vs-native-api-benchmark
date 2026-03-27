pub fn executar(n: u32) -> u64 {
    if n <= 1 {
        return n as u64;
    }
    executar(n - 1) + executar(n - 2)
}
