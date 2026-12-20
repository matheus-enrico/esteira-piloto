package com.maenrico.app.controller;

import java.util.List;

import org.springframework.ai.mcp.annotation.McpTool;
import org.springframework.ai.mcp.annotation.McpTool.McpAnnotations;
import org.springframework.ai.mcp.annotation.McpToolParam;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.stereotype.Component;

import com.maenrico.app.controller.dto.ContaResumo;
import com.maenrico.app.controller.dto.SaldoDaConta;
import com.maenrico.app.service.ContaService;

@Component
class ContasFerramentas {

    private final ContaService contas;

    ContasFerramentas(ContaService contas) {
        this.contas = contas;
    }

    @McpTool(name = "listar_contas",
            description = "Lista as contas de quem está logado, com número e tipo (CORRENTE ou POUPANCA). Não traz o saldo.",
            annotations = @McpAnnotations(title = "Listar contas", readOnlyHint = true, destructiveHint = false,
                    idempotentHint = true, openWorldHint = false))
    List<ContaResumo> listarContas() {
        return contas.listar(quemEstaLogado()).stream().map(ContaResumo::de).toList();
    }

    @McpTool(name = "ver_saldo",
            description = "Mostra o saldo, em reais, de uma conta de quem está logado. Se não souber o número, use listar_contas antes.",
            annotations = @McpAnnotations(title = "Ver saldo", readOnlyHint = true, destructiveHint = false,
                    idempotentHint = true, openWorldHint = false))
    SaldoDaConta verSaldo(
            @McpToolParam(description = "Número da conta, como aparece em listar_contas") String numero) {
        return SaldoDaConta.de(contas.buscar(numero, quemEstaLogado()));
    }

    /** O "sub" do token. Nunca um dado do pedido, que quem chama pode trocar. */
    private static String quemEstaLogado() {
        return SecurityContextHolder.getContext().getAuthentication().getName();
    }
}
