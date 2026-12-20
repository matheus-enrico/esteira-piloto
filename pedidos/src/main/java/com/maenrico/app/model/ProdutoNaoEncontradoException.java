package com.maenrico.app.model;

public class ProdutoNaoEncontradoException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    public ProdutoNaoEncontradoException(Throwable causa) {
        super("produto não encontrado", causa);
    }
}
