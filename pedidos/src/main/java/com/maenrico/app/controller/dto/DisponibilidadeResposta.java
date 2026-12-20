package com.maenrico.app.controller.dto;

import com.maenrico.app.model.Disponibilidade;

public record DisponibilidadeResposta(String produto, boolean disponivel) {

    public static DisponibilidadeResposta de(Disponibilidade disponibilidade) {
        return new DisponibilidadeResposta(disponibilidade.produto(), disponibilidade.disponivel());
    }
}
