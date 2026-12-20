package com.maenrico.app.repository;

import java.util.List;
import java.util.Optional;

import org.springframework.data.jpa.repository.JpaRepository;

import com.maenrico.app.model.Conta;

public interface ContaRepository extends JpaRepository<Conta, Long> {

    List<Conta> findByDonoOrderByNumero(String dono);

    Optional<Conta> findByNumeroAndDono(String numero, String dono);
}
