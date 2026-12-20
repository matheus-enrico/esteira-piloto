package com.maenrico.app.service;

import com.maenrico.app.client.EstoqueClient;
import com.maenrico.app.model.Disponibilidade;
import com.maenrico.app.model.Produto;
import org.springframework.stereotype.Service;

@Service
public class DisponibilidadeService {

    private final EstoqueClient estoque;

    DisponibilidadeService(EstoqueClient estoque) {
        this.estoque = estoque;
    }

    public Disponibilidade consultar(String idProduto, int quantidade) {
        Produto produto = estoque.buscar(idProduto);
        return new Disponibilidade(produto.nome(), produto.quantidade() >= quantidade);
    }
}
