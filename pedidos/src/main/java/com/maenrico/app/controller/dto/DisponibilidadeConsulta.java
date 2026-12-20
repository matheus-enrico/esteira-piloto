package com.maenrico.app.controller.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;

public record DisponibilidadeConsulta(
        @NotNull(message = "{quantidade.invalida}")
        @Min(value = 0, message = "{quantidade.invalida}")
        @Max(value = 1_000_000, message = "{quantidade.invalida}")
        Integer quantidade) {
}
