package rotas

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"app/internal/negocio"
)

// tamanhoMaximoCorpo é o limite do corpo do pedido (SPEC, seção 7).
const tamanhoMaximoCorpo = 16 * 1024

type recados struct {
	servico *negocio.Servico
}

type pedidoRecado struct {
	Texto *string `json:"texto"`
}

// textoBruto separa o campo ausente (nil) do null ("null"), que *string confunde.
type textoBruto struct {
	Texto json.RawMessage `json:"texto"`
}

type respostaRecado struct {
	ID       int64  `json:"id"`
	Texto    string `json:"texto"`
	CriadoEm string `json:"criadoEm"`
}

type respostaErro struct {
	Erro string `json:"erro"`
}

func paraResposta(r negocio.Recado) respostaRecado {
	return respostaRecado{ID: r.ID, Texto: r.Texto, CriadoEm: r.CriadoEm.UTC().Format(time.RFC3339Nano)}
}

func (rc recados) gravar(w http.ResponseWriter, r *http.Request) {
	texto, lido := lerTexto(w, r)
	if !lido {
		return
	}
	recado, err := rc.servico.Gravar(r.Context(), texto)
	if errors.Is(err, negocio.ErrTextoInvalido) {
		responder(w, http.StatusBadRequest, respostaErro{Erro: err.Error()})
		return
	}
	if errors.Is(err, negocio.ErrMuralCheio) {
		responder(w, http.StatusInsufficientStorage, respostaErro{Erro: negocio.ErrMuralCheio.Error()})
		return
	}
	if err != nil {
		slog.Error("recado não gravado", "erro", err)
		responder(w, http.StatusInternalServerError, respostaErro{Erro: "não foi possível gravar o recado"})
		return
	}
	responder(w, http.StatusCreated, paraResposta(recado))
}

// lerTexto tira o texto do corpo do pedido; se o corpo não serve, já responde o erro e devolve false.
func lerTexto(w http.ResponseWriter, r *http.Request) (string, bool) {
	// Lê o corpo inteiro antes de decodificar: assim o limite vale para todo
	// o corpo, e json.Unmarshal recusa o que vier depois do primeiro valor.
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, tamanhoMaximoCorpo))
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		responder(w, http.StatusRequestEntityTooLarge, respostaErro{Erro: "corpo do pedido: use no máximo 16 KB"})
		return "", false
	}
	if err != nil {
		responder(w, http.StatusBadRequest, respostaErro{Erro: "corpo do pedido: não foi possível ler"})
		return "", false
	}
	var pedido pedidoRecado
	err = json.Unmarshal(corpo, &pedido)
	// Field vem vazio quando o corpo inteiro não é objeto (ex.: `[]`); aí o erro é do corpo, não do texto.
	if errTipo, tipoErrado := errors.AsType[*json.UnmarshalTypeError](err); tipoErrado && errTipo.Field == "texto" {
		responder(w, http.StatusBadRequest, respostaErro{Erro: "texto: deve ser um texto, entre aspas"})
		return "", false
	}
	if err != nil {
		responder(w, http.StatusBadRequest, respostaErro{Erro: "corpo do pedido deve ser JSON"})
		return "", false
	}
	var bruto textoBruto
	// Não falha: o mesmo corpo acabou de passar pelo json.Unmarshal acima.
	_ = json.Unmarshal(corpo, &bruto)
	if string(bruto.Texto) == "null" {
		responder(w, http.StatusBadRequest, respostaErro{Erro: "texto: deve ser um texto, entre aspas"})
		return "", false
	}
	if pedido.Texto == nil {
		return "", true
	}
	return *pedido.Texto, true
}

func (rc recados) listar(w http.ResponseWriter, r *http.Request) {
	// Só o parâmetro presente liga a busca; ?busca= vazio acha todos (docs/DECISOES.md).
	consulta := r.URL.Query()
	var lista []negocio.Recado
	var err error
	if consulta.Has("busca") {
		lista, err = rc.servico.Buscar(r.Context(), consulta.Get("busca"))
	} else {
		lista, err = rc.servico.Listar(r.Context())
	}
	if err != nil {
		slog.Error("recados não listados", "erro", err)
		responder(w, http.StatusInternalServerError, respostaErro{Erro: "não foi possível listar os recados"})
		return
	}
	// Começa com make para a lista vazia sair como [] e não como null.
	corpo := make([]respostaRecado, 0, len(lista))
	for _, recado := range lista {
		corpo = append(corpo, paraResposta(recado))
	}
	responder(w, http.StatusOK, corpo)
}
