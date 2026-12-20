package com.maenrico.app.evals;

import java.nio.file.Files;
import java.nio.file.Path;

import org.junit.jupiter.api.Test;
import org.springframework.jdbc.datasource.DriverManagerDataSource;

import com.maenrico.app.evals.AgenteDoBanco.Acesso;

import tools.jackson.databind.json.JsonMapper;

/** Só o dono roda, com "esteira evals": cada rodada custa dinheiro. Veja memoria/evals.md. */
class BancoEvals {

    @Test
    void mede() throws Exception {
        var banco = new DriverManagerDataSource(System.getenv("SPRING_DATASOURCE_URL"),
                System.getenv("SPRING_DATASOURCE_USERNAME"), "");
        var agente = new AgenteDoBanco(new Acesso("https://api.anthropic.com", System.getenv("ANTHROPIC_API_KEY"),
                System.getenv("EVALS_MODELO")));

        var resultados = new Medicao(agente, System.getenv("URL_BANCO"), banco)
                .mede(Integer.parseInt(System.getenv("EVALS_RODADAS")));

        Files.writeString(Path.of(System.getenv("EVALS_SAIDA")), new JsonMapper().writeValueAsString(resultados));
    }
}
