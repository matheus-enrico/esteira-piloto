package com.maenrico.app.model;

/** A mensagem é a mesma para conta que não existe e para conta de outra pessoa: quem pergunta não descobre qual foi. */
public class ContaNaoEncontradaException extends RuntimeException {

    public ContaNaoEncontradaException() {
        super("Conta não encontrada. Use listar_contas para ver os números das contas de quem está logado.");
    }
}
