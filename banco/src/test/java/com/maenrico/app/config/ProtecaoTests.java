package com.maenrico.app.config;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.catchThrowable;
import static org.hamcrest.Matchers.containsString;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.net.URI;
import java.util.Map;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.http.HttpHeaders;
import org.springframework.test.web.servlet.MockMvc;

import com.maenrico.app.apoio.Login;
import com.maenrico.app.apoio.PedidoMcp;

/** A proteção com tokens do Keycloak de verdade. */
@SpringBootTest
@AutoConfigureMockMvc
class ProtecaoTests {

    private static final String METADADOS = System.getenv("URL_BANCO") + "/.well-known/oauth-protected-resource/mcp";

    @Autowired
    MockMvc mvc;

    @Test
    void semTokenRecebe401QueApontaOsMetadados() throws Exception {
        mvc.perform(PedidoMcp.semToken()).andExpect(status().isUnauthorized())
                .andExpect(header().string(HttpHeaders.WWW_AUTHENTICATE,
                        "Bearer resource_metadata=\"" + METADADOS + "\""));
    }

    @Test
    void metadadosSaoPublicosEDizemORecursoEQuemDaOToken() throws Exception {
        mvc.perform(get(URI.create(METADADOS).getPath())).andExpect(status().isOk())
                .andExpect(jsonPath("$.resource").value(Login.recurso()))
                .andExpect(jsonPath("$.authorization_servers.length()").value(1))
                .andExpect(jsonPath("$.authorization_servers[0]").value(System.getenv("KEYCLOAK_ISSUER")))
                .andExpect(jsonPath("$.scopes_supported.length()").value(1))
                .andExpect(jsonPath("$.scopes_supported[0]").value("contas:ler"));
    }

    @Test
    void aceitaTokenDoRealmFeitoParaEsteServidorComOEscopo() throws Exception {
        mvc.perform(PedidoMcp.com(Login.token("ana"))).andExpect(status().isOk());
    }

    @Test
    void recusaTokenPedidoSemDizerParaQueServidor() throws Exception {
        String token = Login.token("ana", Map.of("scope", "contas:ler"));

        mvc.perform(PedidoMcp.com(token)).andExpect(status().isUnauthorized())
                .andExpect(header().string(HttpHeaders.WWW_AUTHENTICATE, containsString("error=\"invalid_token\"")))
                .andExpect(header().string(HttpHeaders.WWW_AUTHENTICATE, containsString(METADADOS)));
    }

    @Test
    void recusaTokenSemOEscopo() throws Exception {
        String token = Login.token("ana", Map.of("resource", Login.recurso()));

        mvc.perform(PedidoMcp.com(token)).andExpect(status().isForbidden())
                .andExpect(header().string(HttpHeaders.WWW_AUTHENTICATE,
                        containsString("error=\"insufficient_scope\"")));
    }

    @Test
    void oKeycloakNaoDaTokenParaEnderecoDesconhecido() {
        assertThat(catchThrowable(() -> Login.token("ana",
                Map.of("scope", "contas:ler", "resource", "http://outro.exemplo.test/mcp"))))
                .hasMessageContaining("invalid_target");
    }
}
