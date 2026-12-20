package com.maenrico.app.controller.dto;

import java.math.BigDecimal;

import com.maenrico.app.model.Conta;

public record SaldoDaConta(String numero, BigDecimal saldoEmReais) {

    public static SaldoDaConta de(Conta conta) {
        return new SaldoDaConta(conta.getNumero(), conta.getSaldo());
    }
}
