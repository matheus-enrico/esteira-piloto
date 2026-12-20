package com.maenrico.app.controller.dto;

import com.maenrico.app.model.Conta;
import com.maenrico.app.model.TipoDeConta;

public record ContaResumo(String numero, TipoDeConta tipo) {

    public static ContaResumo de(Conta conta) {
        return new ContaResumo(conta.getNumero(), conta.getTipo());
    }
}
