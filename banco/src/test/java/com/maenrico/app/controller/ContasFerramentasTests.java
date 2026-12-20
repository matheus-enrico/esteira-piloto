package com.maenrico.app.controller;

import static org.assertj.core.api.Assertions.assertThat;

import java.util.Map;

import javax.sql.DataSource;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.context.SpringBootTest.WebEnvironment;
import org.springframework.boot.test.web.server.LocalServerPort;

import com.maenrico.app.apoio.ClienteMcp;
import com.maenrico.app.apoio.ContasDeExemplo;
import com.maenrico.app.apoio.Login;

import io.modelcontextprotocol.spec.McpSchema.CallToolRequest;
import io.modelcontextprotocol.spec.McpSchema.CallToolResult;
import io.modelcontextprotocol.spec.McpSchema.TextContent;
import tools.jackson.databind.json.JsonMapper;

/** Fala com o servidor pela rede, como um agente falaria, com token do Keycloak. */
@SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
class ContasFerramentasTests {

    private static final JsonMapper JSON = new JsonMapper();

    @LocalServerPort
    int porta;

    @Autowired
    DataSource origem;

    @BeforeEach
    void contasDeAnaEBia() {
        var contas = new ContasDeExemplo(origem);
        contas.limpa();
        contas.cria("1001-1", Login.sub("ana"), "CORRENTE", "1234.56");
        contas.cria("1001-2", Login.sub("ana"), "POUPANCA", "50.00");
        contas.cria("2002-1", Login.sub("bia"), "CORRENTE", "9876.54");
    }

    @Test
    void listaSoAsContasDeQuemEstaLogado() {
        assertThat(JSON.readTree(texto(chama("ana", "listar_contas", Map.of())))).isEqualTo(JSON.readTree("""
                [{"numero": "1001-1", "tipo": "CORRENTE"}, {"numero": "1001-2", "tipo": "POUPANCA"}]"""));
        assertThat(JSON.readTree(texto(chama("bia", "listar_contas", Map.of())))).isEqualTo(JSON.readTree("""
                [{"numero": "2002-1", "tipo": "CORRENTE"}]"""));
    }

    @Test
    void mostraOSaldoDaPropriaConta() {
        CallToolResult resposta = chama("ana", "ver_saldo", Map.of("numero", "1001-1"));

        assertThat(resposta.isError()).isNotEqualTo(true);
        assertThat(JSON.readTree(texto(resposta))).isEqualTo(JSON.readTree("""
                {"numero": "1001-1", "saldoEmReais": 1234.56}"""));
    }

    @Test
    void contaDeOutraPessoaRespondeComoSeNaoExistisse() {
        CallToolResult daBia = chama("ana", "ver_saldo", Map.of("numero", "2002-1"));
        CallToolResult inexistente = chama("ana", "ver_saldo", Map.of("numero", "9999-9"));

        assertThat(daBia.isError()).isTrue();
        assertThat(texto(daBia)).contains("Conta não encontrada").doesNotContain("9876");
        assertThat(daBia).isEqualTo(inexistente);
    }

    private CallToolResult chama(String usuario, String ferramenta, Map<String, Object> dados) {
        try (var cliente = ClienteMcp.conectado("http://localhost:" + porta, Login.token(usuario))) {
            return cliente.callTool(CallToolRequest.builder(ferramenta).arguments(dados).build());
        }
    }

    private static String texto(CallToolResult resposta) {
        return ((TextContent) resposta.content().getFirst()).text();
    }
}
