package com.maenrico.app.controller;

import com.maenrico.app.model.EstoqueForaDoArException;
import com.maenrico.app.model.ProdutoNaoEncontradoException;
import java.util.stream.Collectors;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ProblemDetail;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.context.request.WebRequest;
import org.springframework.web.servlet.mvc.method.annotation.ResponseEntityExceptionHandler;

@RestControllerAdvice
class ErrosHttp extends ResponseEntityExceptionHandler {

    private static final Logger LOG = LoggerFactory.getLogger(ErrosHttp.class);

    @ExceptionHandler
    ProblemDetail produtoNaoEncontrado(ProdutoNaoEncontradoException erro) {
        return ProblemDetail.forStatusAndDetail(HttpStatus.NOT_FOUND, erro.getMessage());
    }

    @ExceptionHandler
    ProblemDetail estoqueForaDoAr(EstoqueForaDoArException erro) {
        LOG.error("estoque não respondeu", erro);
        return ProblemDetail.forStatusAndDetail(HttpStatus.SERVICE_UNAVAILABLE, erro.getMessage());
    }

    @Override
    protected ResponseEntity<Object> handleMethodArgumentNotValid(MethodArgumentNotValidException erro,
            HttpHeaders cabecalhos, HttpStatusCode codigo, WebRequest pedido) {
        String detalhe = erro.getFieldErrors().stream()
                .map(campo -> campo.getField() + ": " + getMessageSource().getMessage(campo, pedido.getLocale()))
                .collect(Collectors.joining("; "));
        return handleExceptionInternal(erro, ProblemDetail.forStatusAndDetail(codigo, detalhe), cabecalhos, codigo, pedido);
    }
}
