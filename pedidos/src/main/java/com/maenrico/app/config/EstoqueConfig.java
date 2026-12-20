package com.maenrico.app.config;

import java.net.http.HttpClient;
import java.time.Duration;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.web.client.RestClient;

@Configuration
class EstoqueConfig {

    private static final Duration TEMPO_LIMITE = Duration.ofSeconds(2);

    @Bean
    RestClient restClientEstoque(@Value("${URL_ESTOQUE}") String endereco) {
        var requisicoes = new JdkClientHttpRequestFactory(
                HttpClient.newBuilder().connectTimeout(TEMPO_LIMITE).build());
        requisicoes.setReadTimeout(TEMPO_LIMITE);
        return RestClient.builder().baseUrl(endereco).requestFactory(requisicoes).build();
    }
}
