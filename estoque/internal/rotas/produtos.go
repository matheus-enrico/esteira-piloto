package rotas

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"app/internal/negocio"
)

const tamanhoMaximo = 64 << 10

var errCorpoInvalido = negocio.ErroDeValidacao{
	Campo:    "corpo",
	Correcao: "envie um JSON com nome (texto) e quantidade (número inteiro)",
}

type novoProduto struct {
	Nome string `json:"nome"`
	// Ponteiro para separar "não veio", que é erro, de zero, que vale.
	Quantidade *int `json:"quantidade"`
}

type produto struct {
	ID         int64  `json:"id"`
	Nome       string `json:"nome"`
	Quantidade int    `json:"quantidade"`
}

func criarProduto(estoque *negocio.Estoque) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pedido, err := lerNovoProduto(w, r)
		if err != nil {
			responderErro(w, err)
			return
		}
		criado, err := estoque.Cadastrar(r.Context(), pedido.Nome, *pedido.Quantidade)
		if err != nil {
			responderErro(w, err)
			return
		}
		responder(w, http.StatusCreated, produto(criado))
	}
}

func lerNovoProduto(w http.ResponseWriter, r *http.Request) (novoProduto, error) {
	var pedido novoProduto
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, tamanhoMaximo))
	if err != nil || json.Unmarshal(corpo, &pedido) != nil {
		return novoProduto{}, errCorpoInvalido
	}
	if pedido.Quantidade == nil {
		return novoProduto{}, negocio.ErrQuantidadeInvalida
	}
	return pedido, nil
}

func consultarProduto(estoque *negocio.Estoque) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			responderErro(w, negocio.ErrProdutoNaoEncontrado)
			return
		}
		achado, err := estoque.Consultar(r.Context(), id)
		if err != nil {
			responderErro(w, err)
			return
		}
		responder(w, http.StatusOK, produto(achado))
	}
}

func responderErro(w http.ResponseWriter, err error) {
	var invalido negocio.ErroDeValidacao
	switch {
	case errors.As(err, &invalido):
		responder(w, http.StatusBadRequest, map[string]string{"erro": invalido.Error()})
	case errors.Is(err, negocio.ErrProdutoNaoEncontrado):
		responder(w, http.StatusNotFound, map[string]string{"erro": err.Error()})
	default:
		slog.Error("pedido não atendido", "erro", err)
		responder(w, http.StatusInternalServerError, map[string]string{"erro": "erro interno"})
	}
}
