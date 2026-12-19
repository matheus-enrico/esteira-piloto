package com.maenrico.esteirapiloto;

final class Paginacao {

    private Paginacao() {
    }

    static int totalDePaginas(int total, int tamanho) {
        if (tamanho < 1) {
            throw new IllegalArgumentException("tamanho deve ser maior que zero");
        }
        return Math.ceilDiv(total, tamanho);
    }
}
