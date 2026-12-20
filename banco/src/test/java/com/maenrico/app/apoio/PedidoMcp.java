package com.maenrico.app.apoio;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;

import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder;

/** O primeiro pedido de todo cliente MCP, montado à mão para conferir a resposta HTTP. */
public final class PedidoMcp {

    private PedidoMcp() {
    }

    public static MockHttpServletRequestBuilder semToken() {
        return post("/mcp").contentType(MediaType.APPLICATION_JSON)
                .accept(MediaType.APPLICATION_JSON, MediaType.TEXT_EVENT_STREAM)
                .content("""
                        {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {
                          "protocolVersion": "2025-06-18", "capabilities": {},
                          "clientInfo": {"name": "teste", "version": "1"}}}""");
    }

    public static MockHttpServletRequestBuilder com(String token) {
        return semToken().header(HttpHeaders.AUTHORIZATION, "Bearer " + token);
    }
}
