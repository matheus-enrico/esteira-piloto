package com.maenrico.app.apoio;

import java.time.Duration;

import io.modelcontextprotocol.client.McpClient;
import io.modelcontextprotocol.client.McpSyncClient;
import io.modelcontextprotocol.client.transport.HttpClientStreamableHttpTransport;

/** Um cliente MCP de verdade, que fala pela rede e manda o token em todo pedido. */
public final class ClienteMcp {

    private ClienteMcp() {
    }

    public static McpSyncClient conectado(String endereco, String token) {
        McpSyncClient cliente = McpClient.sync(HttpClientStreamableHttpTransport.builder(endereco)
                .endpoint("/mcp")
                .httpRequestCustomizer((pedido, metodo, destino, corpo, contexto) ->
                        pedido.setHeader("Authorization", "Bearer " + token))
                .build()).requestTimeout(Duration.ofSeconds(20)).build();
        cliente.initialize();
        return cliente;
    }
}
