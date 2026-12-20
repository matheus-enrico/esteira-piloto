package com.maenrico.app.model;

public class EstoqueForaDoArException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    public EstoqueForaDoArException(Throwable causa) {
        super("não foi possível consultar o estoque agora", causa);
    }
}
