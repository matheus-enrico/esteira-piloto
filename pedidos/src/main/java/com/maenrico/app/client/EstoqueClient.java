package com.maenrico.app.client;

import com.maenrico.app.model.EstoqueForaDoArException;
import com.maenrico.app.model.Produto;
import com.maenrico.app.model.ProdutoNaoEncontradoException;
import org.springframework.stereotype.Component;
import org.springframework.web.client.HttpClientErrorException;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;

@Component
public class EstoqueClient {

    private final RestClient restClientEstoque;

    EstoqueClient(RestClient restClientEstoque) {
        this.restClientEstoque = restClientEstoque;
    }

    public Produto buscar(String id) {
        try {
            return restClientEstoque.get().uri("/produtos/{id}", id).retrieve().body(Produto.class);
        } catch (HttpClientErrorException.NotFound e) {
            throw new ProdutoNaoEncontradoException(e);
        } catch (RestClientException e) {
            throw new EstoqueForaDoArException(e);
        }
    }
}
