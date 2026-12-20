package com.maenrico.app.apoio;

import java.io.IOException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse.BodyHandlers;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.stream.Collectors;

import tools.jackson.databind.json.JsonMapper;

/** Pega token no Keycloak de teste, sem abrir tela. A senha de cada usuário é o próprio nome. */
public final class Login {

    private static final JsonMapper JSON = new JsonMapper();

    private Login() {
    }

    /** Token feito para o servidor MCP deste projeto, com o escopo que ele exige. */
    public static String token(String usuario) {
        return token(usuario, Map.of("scope", "contas:ler", "resource", recurso()));
    }

    public static String token(String usuario, Map<String, String> extras) {
        Map<String, String> campos = new LinkedHashMap<>(Map.of("grant_type", "password", "client_id", "testes",
                "username", usuario, "password", usuario));
        campos.putAll(extras);
        String corpo = campos.entrySet().stream()
                .map(campo -> campo.getKey() + "=" + URLEncoder.encode(campo.getValue(), StandardCharsets.UTF_8))
                .collect(Collectors.joining("&"));
        HttpRequest pedido = HttpRequest
                .newBuilder(URI.create(System.getenv("KEYCLOAK_ISSUER") + "/protocol/openid-connect/token"))
                .timeout(Duration.ofSeconds(20))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .POST(HttpRequest.BodyPublishers.ofString(corpo)).build();
        try (HttpClient http = HttpClient.newHttpClient()) {
            var resposta = http.send(pedido, BodyHandlers.ofString());
            if (resposta.statusCode() != 200) {
                throw new IllegalStateException("O login de " + usuario + " falhou: " + resposta.body());
            }
            return JSON.readTree(resposta.body()).get("access_token").asString();
        } catch (IOException erro) {
            throw new IllegalStateException("O Keycloak não respondeu.", erro);
        } catch (InterruptedException erro) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(erro);
        }
    }

    /** Quem é o usuário para o servidor: o "sub" do token. */
    public static String sub(String usuario) {
        String miolo = token(usuario).split("\\.")[1];
        return JSON.readTree(Base64.getUrlDecoder().decode(miolo)).get("sub").asString();
    }

    public static String recurso() {
        return System.getenv("URL_BANCO") + "/mcp";
    }
}
