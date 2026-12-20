package com.maenrico.app.evals;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.util.List;
import java.util.Map;
import java.util.function.UnaryOperator;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Responde como a Messages API da Anthropic, com um roteiro no lugar do modelo. Não gasta nem sai da máquina. */
final class ModeloDeMentira implements AutoCloseable {

    static final int TOKENS_DE_ENTRADA = 100;
    static final int TOKENS_DE_SAIDA = 10;

    private static final JsonMapper JSON = new JsonMapper();

    private final HttpServer servidor;

    /** O roteiro recebe o resultado da última ferramenta, ou "" no começo, e devolve uma fala ou uma chamada. */
    ModeloDeMentira(UnaryOperator<String> roteiro) {
        this(200, roteiro);
    }

    private ModeloDeMentira(int situacao, UnaryOperator<String> roteiro) {
        try {
            servidor = HttpServer.create(new InetSocketAddress("localhost", 0), 0);
        } catch (IOException erro) {
            throw new IllegalStateException(erro);
        }
        servidor.createContext("/v1/messages", troca -> responde(troca, situacao, roteiro));
        servidor.start();
    }

    static ModeloDeMentira semCredito() {
        return new ModeloDeMentira(400, ultimo -> """
                {"type": "error", "error": {"type": "invalid_request_error", "message": "credit balance is too low"}}""");
    }

    static String fala(String texto) {
        return mensagem("end_turn", Map.of("type", "text", "text", texto));
    }

    static String chama(String ferramenta, Map<String, String> dados) {
        return mensagem("tool_use", Map.of("type", "tool_use", "id", "toolu_1", "name", ferramenta, "input", dados));
    }

    String endereco() {
        return "http://localhost:" + servidor.getAddress().getPort();
    }

    private static String mensagem(String motivo, Map<String, Object> bloco) {
        return JSON.writeValueAsString(Map.of("id", "msg_1", "type", "message", "role", "assistant", "model", "mentira",
                "stop_reason", motivo, "content", List.of(bloco),
                "usage", Map.of("input_tokens", TOKENS_DE_ENTRADA, "output_tokens", TOKENS_DE_SAIDA)));
    }

    private static void responde(HttpExchange troca, int situacao, UnaryOperator<String> roteiro) throws IOException {
        byte[] corpo = roteiro.apply(ultimoResultado(JSON.readTree(troca.getRequestBody()))).getBytes("UTF-8");
        troca.getResponseHeaders().set("Content-Type", "application/json");
        troca.sendResponseHeaders(situacao, corpo.length);
        troca.getResponseBody().write(corpo);
        troca.close();
    }

    private static String ultimoResultado(JsonNode pedido) {
        JsonNode mensagens = pedido.get("messages");
        JsonNode bloco = mensagens.get(mensagens.size() - 1).get("content").path(0);
        if (!bloco.path("type").asString("").equals("tool_result")) {
            return "";
        }
        JsonNode conteudo = bloco.get("content");
        return conteudo.isString() ? conteudo.asString() : conteudo.get(0).get("text").asString();
    }

    @Override
    public void close() {
        servidor.stop(0);
    }
}
