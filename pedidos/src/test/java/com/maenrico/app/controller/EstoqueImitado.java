package com.maenrico.app.controller;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.Executors;

/** Responde em GET /produtos/{id} como a parte estoque: o produto 1 existe, o 500 quebra, o 504 demora e os outros não existem. */
class EstoqueImitado implements AutoCloseable {

    private final HttpServer servidor;

    EstoqueImitado() throws IOException {
        servidor = HttpServer.create(new InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0);
        servidor.setExecutor(Executors.newCachedThreadPool(tarefa -> {
            Thread thread = new Thread(tarefa);
            thread.setDaemon(true);
            return thread;
        }));
        servidor.createContext("/", this::atender);
        servidor.start();
    }

    String endereco() {
        return "http://localhost:" + servidor.getAddress().getPort();
    }

    private void atender(HttpExchange troca) throws IOException {
        switch (troca.getRequestURI().getPath()) {
            case "/produtos/1" -> responder(troca, 200, "{\"id\":1,\"nome\":\"Caneta azul\",\"quantidade\":5}");
            case "/produtos/500" -> responder(troca, 500, "{\"erro\":\"erro interno\"}");
            case "/produtos/504" -> demorar();
            default -> responder(troca, 404, "{\"erro\":\"produto não encontrado\"}");
        }
    }

    private void responder(HttpExchange troca, int codigo, String corpo) throws IOException {
        byte[] bytes = corpo.getBytes(StandardCharsets.UTF_8);
        troca.getResponseHeaders().set("Content-Type", "application/json");
        troca.sendResponseHeaders(codigo, bytes.length);
        try (var saida = troca.getResponseBody()) {
            saida.write(bytes);
        }
    }

    private void demorar() {
        try {
            Thread.sleep(30_000);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    @Override
    public void close() {
        servidor.stop(0);
    }
}
