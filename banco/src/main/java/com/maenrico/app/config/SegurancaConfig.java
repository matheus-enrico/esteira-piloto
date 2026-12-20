package com.maenrico.app.config;

import java.net.URI;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.config.Customizer;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.oauth2.server.resource.web.BearerTokenAuthenticationEntryPoint;
import org.springframework.security.web.SecurityFilterChain;

import jakarta.servlet.DispatcherType;

/** Assinatura, emissor, validade e destino do token quem confere é o Spring, pelo que está em application.properties. */
@Configuration
class SegurancaConfig {

    private static final String ESCOPO = "contas:ler";

    @Bean
    SecurityFilterChain seguranca(HttpSecurity http, @Value("${banco.mcp.recurso}") String recurso,
            @Value("${spring.security.oauth2.resourceserver.jwt.issuer-uri}") String emissor) throws Exception {
        var semTokenValido = new BearerTokenAuthenticationEntryPoint();
        semTokenValido.setResourceMetadataParameterResolver(pedido -> enderecoDosMetadados(recurso));
        return http
                // Sem cookie nem sessão de login, outro site não tem o que usar em nome da pessoa.
                .csrf(csrf -> csrf.disable())
                .sessionManagement(sessao -> sessao.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
                .authorizeHttpRequests(pedidos -> pedidos
                        .dispatcherTypeMatchers(DispatcherType.ERROR).permitAll()
                        .requestMatchers("/saude").permitAll()
                        .requestMatchers("/mcp").hasAuthority("SCOPE_" + ESCOPO)
                        .anyRequest().denyAll())
                .oauth2ResourceServer(servidor -> servidor
                        .jwt(Customizer.withDefaults())
                        .authenticationEntryPoint(semTokenValido)
                        .protectedResourceMetadata(metadados -> metadados.protectedResourceMetadataCustomizer(
                                dados -> dados.resource(recurso).authorizationServer(emissor).scope(ESCOPO))))
                .build();
    }

    /** RFC 9728: o caminho do recurso vai depois do endereço conhecido. */
    private static String enderecoDosMetadados(String recurso) {
        URI endereco = URI.create(recurso);
        return endereco.resolve("/.well-known/oauth-protected-resource" + endereco.getPath()).toString();
    }
}
