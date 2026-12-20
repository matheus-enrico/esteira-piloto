package com.maenrico.app.controller;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.io.IOException;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.junit.jupiter.params.provider.ValueSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.web.servlet.MockMvc;

@SpringBootTest
@AutoConfigureMockMvc
class DisponibilidadeTests {

    private static EstoqueImitado estoque;

    @Autowired
    MockMvc mvc;

    @BeforeAll
    static void ligarEstoque() throws IOException {
        estoque = new EstoqueImitado();
    }

    @AfterAll
    static void desligarEstoque() {
        estoque.close();
    }

    @DynamicPropertySource
    static void endereco(DynamicPropertyRegistry propriedades) {
        propriedades.add("URL_ESTOQUE", () -> estoque.endereco());
    }

    @ParameterizedTest
    @CsvSource({"0,true", "2,true", "5,true", "6,false", "1000000,false"})
    void dizSeOEstoqueTemAQuantidadePedida(String quantidade, boolean disponivel) throws Exception {
        mvc.perform(get("/disponibilidade/1").param("quantidade", quantidade))
                .andExpect(status().isOk())
                .andExpect(content().json("{\"produto\":\"Caneta azul\",\"disponivel\":" + disponivel + "}"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"2", "0", "-1", "abc", "99999999999999999999"})
    void respondeNaoEncontradoParaProdutoQueNaoExiste(String id) throws Exception {
        mvc.perform(get("/disponibilidade/{id}", id).param("quantidade", "2"))
                .andExpect(status().isNotFound())
                .andExpect(jsonPath("$.detail").value("produto não encontrado"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"-1", "1000001", "99999999999", "1.5", "abc", ""})
    void recusaQuantidadeInvalida(String quantidade) throws Exception {
        mvc.perform(get("/disponibilidade/1").param("quantidade", quantidade))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.detail").value("quantidade: informe um número inteiro de 0 a 1000000"));
    }

    @Test
    void recusaConsultaSemQuantidade() throws Exception {
        mvc.perform(get("/disponibilidade/1"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.detail").value("quantidade: informe um número inteiro de 0 a 1000000"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"500", "504"})
    void avisaQuandoOEstoqueFalhaOuDemora(String id) throws Exception {
        mvc.perform(get("/disponibilidade/{id}", id).param("quantidade", "2"))
                .andExpect(status().isServiceUnavailable())
                .andExpect(jsonPath("$.detail").value("não foi possível consultar o estoque agora"));
    }
}
