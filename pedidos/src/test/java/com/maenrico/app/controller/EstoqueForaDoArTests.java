package com.maenrico.app.controller;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.web.servlet.MockMvc;

/** Nada escuta na porta 1: é o estoque desligado. */
@SpringBootTest(properties = "URL_ESTOQUE=http://localhost:1")
@AutoConfigureMockMvc
class EstoqueForaDoArTests {

    @Autowired
    MockMvc mvc;

    @Test
    void avisaQueNaoDeuParaConsultar() throws Exception {
        mvc.perform(get("/disponibilidade/1").param("quantidade", "2"))
                .andExpect(status().isServiceUnavailable())
                .andExpect(jsonPath("$.detail").value("não foi possível consultar o estoque agora"));
    }
}
