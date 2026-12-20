package com.maenrico.app.service;

import java.util.List;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import com.maenrico.app.model.Conta;
import com.maenrico.app.model.ContaNaoEncontradaException;
import com.maenrico.app.repository.ContaRepository;

@Service
@Transactional(readOnly = true)
public class ContaService {

    private final ContaRepository contas;

    ContaService(ContaRepository contas) {
        this.contas = contas;
    }

    public List<Conta> listar(String dono) {
        return contas.findByDonoOrderByNumero(dono);
    }

    public Conta buscar(String numero, String dono) {
        return contas.findByNumeroAndDono(numero, dono).orElseThrow(ContaNaoEncontradaException::new);
    }
}
