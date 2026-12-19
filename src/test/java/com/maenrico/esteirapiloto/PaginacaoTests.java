package com.maenrico.esteirapiloto;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import org.junit.jupiter.api.Test;

class PaginacaoTests {

    @Test
    void arredondaParaCima() {
        assertThat(Paginacao.totalDePaginas(10, 3)).isEqualTo(4);
        assertThat(Paginacao.totalDePaginas(9, 3)).isEqualTo(3);
        assertThat(Paginacao.totalDePaginas(0, 3)).isZero();
    }

    @Test
    void recusaTamanhoInvalido() {
        assertThatThrownBy(() -> Paginacao.totalDePaginas(10, 0)).isInstanceOf(IllegalArgumentException.class);
    }
}
