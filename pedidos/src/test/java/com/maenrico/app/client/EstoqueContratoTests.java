package com.maenrico.app.client;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import com.maenrico.app.model.ProdutoNaoEncontradoException;
import java.util.Map;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.web.client.RestClient;

/** Fala com o estoque de verdade, no endereço de URL_ESTOQUE. */
@SpringBootTest
class EstoqueContratoTests {

    @Autowired
    EstoqueClient estoque;

    @Autowired
    RestClient restClientEstoque;

    @Test
    void leONomeEAQuantidadeDoProdutoCadastrado() {
        Map<?, ?> criado = restClientEstoque.post().uri("/produtos").contentType(MediaType.APPLICATION_JSON)
                .body(Map.of("nome", "Caneta azul", "quantidade", 5)).retrieve().body(Map.class);

        var produto = estoque.buscar(criado.get("id").toString());

        assertThat(produto.nome()).isEqualTo("Caneta azul");
        assertThat(produto.quantidade()).isEqualTo(5);
    }

    @Test
    void reconheceProdutoQueNaoExiste() {
        assertThatThrownBy(() -> estoque.buscar("999999999")).isInstanceOf(ProdutoNaoEncontradoException.class);
    }
}
