package com.maenrico.app.config;

import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.time.Instant;
import java.util.Date;

import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.web.servlet.MockMvc;

import com.maenrico.app.apoio.EmissorDeMentira;
import com.maenrico.app.apoio.PedidoMcp;

/** Cada token aqui tem um defeito só, para provar que é aquele defeito que o barra. */
@SpringBootTest
@AutoConfigureMockMvc
class TokenComDefeitoTests {

    private static final EmissorDeMentira EMISSOR = new EmissorDeMentira();

    @Autowired
    MockMvc mvc;

    @DynamicPropertySource
    static void emissor(DynamicPropertyRegistry propriedades) {
        propriedades.add("spring.security.oauth2.resourceserver.jwt.issuer-uri", EMISSOR::endereco);
    }

    @AfterAll
    static void fecha() {
        EMISSOR.close();
    }

    @Test
    void aceitaOTokenSemDefeito() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo()), 200);
    }

    @Test
    void recusaTokenVencido() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo().expirationTime(Date.from(Instant.now().minusSeconds(120)))), 401);
    }

    @Test
    void recusaTokenDeOutroRealm() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo().issuer(EMISSOR.endereco() + "/outro")), 401);
    }

    @Test
    void recusaTokenAssinadoComOutraChave() throws Exception {
        confere(EMISSOR.assinaComOutraChave(EMISSOR.certo()), 401);
    }

    @Test
    void recusaTokenFeitoParaOutroServidor() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo().audience("http://outro.exemplo.test/mcp")), 401);
    }

    @Test
    void recusaTokenSemDestino() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo().audience((String) null)), 401);
    }

    @Test
    void recusaTokenComOutroEscopo() throws Exception {
        confere(EMISSOR.assina(EMISSOR.certo().claim("scope", "profile contas:lerem")), 403);
    }

    private void confere(String token, int esperado) throws Exception {
        mvc.perform(PedidoMcp.com(token)).andExpect(status().is(esperado));
    }
}
