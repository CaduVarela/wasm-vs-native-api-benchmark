mod algoritmos;

use actix_cors::Cors;
use actix_web::{get, post, web, App, HttpResponse, HttpServer};
use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Deserialize)]
struct RequisicaoExecutar {
    algoritmo: String,
    n: u32,
}

#[derive(Serialize)]
struct RespostaExecutar {
    algoritmo: String,
    resultado: u64,
    tempo_processamento_ms: f64,
}

#[post("/executar")]
async fn manipulador_executar(corpo: web::Json<RequisicaoExecutar>) -> HttpResponse {
    let registro = algoritmos::criar_registro();
    match registro.get(corpo.algoritmo.as_str()) {
        None => HttpResponse::NotFound()
            .body(format!("algoritmo não encontrado: {}", corpo.algoritmo)),
        Some(funcao_algoritmo) => {
            let inicio = Instant::now();
            let resultado = funcao_algoritmo(corpo.n);
            let decorrido_ms = inicio.elapsed().as_nanos() as f64 / 1_000_000.0;

            HttpResponse::Ok().json(RespostaExecutar {
                algoritmo: corpo.algoritmo.clone(),
                resultado,
                tempo_processamento_ms: decorrido_ms,
            })
        }
    }
}

#[get("/algoritmos")]
async fn manipulador_listar() -> HttpResponse {
    let registro = algoritmos::criar_registro();
    let nomes: Vec<&str> = registro.keys().copied().collect();
    HttpResponse::Ok().json(serde_json::json!({ "algoritmos": nomes }))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    println!("Backend Rust escutando em :17844");
    HttpServer::new(|| {
        let cors = Cors::default()
            .allow_any_origin()
            .allow_any_method()
            .allow_any_header();
        App::new()
            .wrap(cors)
            .service(manipulador_executar)
            .service(manipulador_listar)
    })
    .bind("0.0.0.0:17844")?
    .run()
    .await
}
