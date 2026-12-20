package com.maenrico.app.controller;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
class SaudeController {

    record Saude(String situacao) {
    }

    @GetMapping("/saude")
    Saude saude() {
        return new Saude("ok");
    }
}
