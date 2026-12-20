package com.maenrico.app.apoio;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.Date;
import java.util.List;

import com.nimbusds.jose.JOSEException;
import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.JWSHeader;
import com.nimbusds.jose.crypto.RSASSASigner;
import com.nimbusds.jose.jwk.JWKSet;
import com.nimbusds.jose.jwk.RSAKey;
import com.nimbusds.jose.jwk.gen.RSAKeyGenerator;
import com.nimbusds.jwt.JWTClaimsSet;
import com.nimbusds.jwt.SignedJWT;
import com.sun.net.httpserver.HttpServer;

/**
 * Faz o papel do Keycloak só onde ele não ajuda: assinar, com a chave certa, um token com um defeito só.
 * Um token vencido do Keycloak de verdade pediria mais de um minuto de espera em cada teste.
 */
public final class EmissorDeMentira implements AutoCloseable {

    private final HttpServer servidor;
    private final RSAKey chave = novaChave();

    public EmissorDeMentira() {
        try {
            servidor = HttpServer.create(new InetSocketAddress("localhost", 0), 0);
        } catch (IOException erro) {
            throw new IllegalStateException(erro);
        }
        responde("/.well-known/openid-configuration", """
                {"issuer": "%1$s", "jwks_uri": "%1$s/chaves", "subject_types_supported": ["public"]}"""
                .formatted(endereco()));
        responde("/chaves", new JWKSet(chave.toPublicJWK()).toString());
        servidor.start();
    }

    public String endereco() {
        return "http://localhost:" + servidor.getAddress().getPort();
    }

    /** Um token sem defeito. Cada teste estraga uma coisa. */
    public JWTClaimsSet.Builder certo() {
        Instant agora = Instant.now();
        return new JWTClaimsSet.Builder().issuer(endereco()).subject("ana").audience(List.of(Login.recurso()))
                .claim("scope", "profile contas:ler").issueTime(Date.from(agora))
                .expirationTime(Date.from(agora.plusSeconds(300)));
    }

    public String assina(JWTClaimsSet.Builder dados) {
        return assina(dados, chave);
    }

    public String assinaComOutraChave(JWTClaimsSet.Builder dados) {
        return assina(dados, novaChave());
    }

    private static String assina(JWTClaimsSet.Builder dados, RSAKey chave) {
        try {
            var token = new SignedJWT(new JWSHeader.Builder(JWSAlgorithm.RS256).keyID("teste").build(), dados.build());
            token.sign(new RSASSASigner(chave));
            return token.serialize();
        } catch (JOSEException erro) {
            throw new IllegalStateException(erro);
        }
    }

    private static RSAKey novaChave() {
        try {
            return new RSAKeyGenerator(2048).keyID("teste").generate();
        } catch (JOSEException erro) {
            throw new IllegalStateException(erro);
        }
    }

    private void responde(String caminho, String json) {
        servidor.createContext(caminho, troca -> {
            byte[] corpo = json.getBytes(StandardCharsets.UTF_8);
            troca.getResponseHeaders().set("Content-Type", "application/json");
            troca.sendResponseHeaders(200, corpo.length);
            troca.getResponseBody().write(corpo);
            troca.close();
        });
    }

    @Override
    public void close() {
        servidor.stop(0);
    }
}
