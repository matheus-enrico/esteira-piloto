package com.maenrico.app.apoio;

import java.math.BigDecimal;

import javax.sql.DataSource;

import org.springframework.jdbc.core.simple.JdbcClient;

/** Grava contas direto no banco: o servidor só consulta, não tem como criar. */
public final class ContasDeExemplo {

    private final JdbcClient banco;

    public ContasDeExemplo(DataSource origem) {
        this.banco = JdbcClient.create(origem);
    }

    public void limpa() {
        banco.sql("DELETE FROM contas").update();
    }

    public void cria(String numero, String dono, String tipo, String saldo) {
        banco.sql("INSERT INTO contas (numero, dono, tipo, saldo) VALUES (?, ?, ?, ?)")
                .params(numero, dono, tipo, new BigDecimal(saldo)).update();
    }
}
