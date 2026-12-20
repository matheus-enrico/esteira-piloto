package com.maenrico.app.controller;

import com.maenrico.app.controller.dto.DisponibilidadeConsulta;
import com.maenrico.app.controller.dto.DisponibilidadeResposta;
import com.maenrico.app.service.DisponibilidadeService;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RestController;

@RestController
class DisponibilidadeController {

    private final DisponibilidadeService service;

    DisponibilidadeController(DisponibilidadeService service) {
        this.service = service;
    }

    @GetMapping("/disponibilidade/{id}")
    DisponibilidadeResposta consultar(@PathVariable String id, @Valid DisponibilidadeConsulta consulta) {
        return DisponibilidadeResposta.de(service.consultar(id, consulta.quantidade()));
    }
}
