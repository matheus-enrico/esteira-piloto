package rotas

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"app/internal/negocio"
)

const (
	corpoMax     = 4 << 10
	prazoPedido  = 2500 * time.Millisecond
	formatoSaida = time.RFC3339
)

// Reservador é o que a rota precisa das reservas.
type Reservador interface {
	Reservar(ctx context.Context, pessoa string, p negocio.Pedido) (negocio.Reserva, error)
	Listar(ctx context.Context, pessoa string) ([]negocio.Reserva, error)
	Cancelar(ctx context.Context, pessoa, id string) error
	Livres(ctx context.Context, pessoa, sala, dia string) ([]negocio.Intervalo, error)
}

type entradaReserva struct {
	Sala   string `json:"sala"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
}

type saidaReserva struct {
	ID     string `json:"id"`
	Sala   string `json:"sala"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
	Pessoa string `json:"pessoa"`
}

func reservar(reservas Reservador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		pessoa := umaPessoa(r.Header)
		// Quem não se identificou recebe 401 antes de qualquer coisa, inclusive de ler o corpo.
		if err := negocio.ValidarPessoa(pessoa); err != nil {
			responderFalha(w, err)
			return
		}
		chaves := r.Header.Values("Chave-Pedido")
		// Com duas chaves, qual valeria seria escolha do servidor, como no X-Pessoa.
		if len(chaves) > 1 {
			responderErro(w, http.StatusUnprocessableEntity, "envie o cabeçalho Chave-Pedido uma vez só")
			return
		}
		entrada, codigo, mensagem := lerEntrada(w, r)
		if codigo != 0 {
			responderErro(w, codigo, mensagem)
			return
		}
		pedido := negocio.Pedido{Sala: entrada.Sala, Inicio: entrada.Inicio, Fim: entrada.Fim}
		if len(chaves) == 1 {
			pedido.Chave, pedido.TemChave = chaves[0], true
		}
		reserva, err := reservas.Reservar(ctx, pessoa, pedido)
		if err != nil {
			responderFalha(w, err)
			return
		}
		responder(w, http.StatusCreated, paraSaida(reserva))
	}
}

// umaPessoa exige exatamente um X-Pessoa: com dois, qual valeria seria escolha do servidor, não de quem pede.
func umaPessoa(h http.Header) string {
	valores := h.Values("X-Pessoa")
	if len(valores) != 1 {
		return ""
	}
	return valores[0]
}

// lerEntrada lê o corpo inteiro antes de decodificar: decodificar direto pararia no fim do objeto e
// deixaria passar sobra acima de 4 KB ou um segundo JSON colado.
func lerEntrada(w http.ResponseWriter, r *http.Request) (entradaReserva, int, string) {
	var entrada *entradaReserva
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMax))
	if err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			return entradaReserva{}, http.StatusRequestEntityTooLarge, "corpo maior que 4 KB"
		}
		return entradaReserva{}, http.StatusBadRequest, "corpo não pôde ser lido"
	}
	// Com ponteiro, "null" fica nil e é recusado como os outros corpos que não são objeto.
	if err := json.Unmarshal(corpo, &entrada); err != nil || entrada == nil {
		return entradaReserva{}, http.StatusUnprocessableEntity,
			`corpo deve ser um único objeto JSON com "sala", "inicio" e "fim" em texto`
	}
	return *entrada, 0, ""
}

// responderFalha escolhe status e mensagem fixa pelo erro de negocio; o texto do erro nunca vai ao cliente.
func responderFalha(w http.ResponseWriter, err error) {
	var validacao negocio.ErrValidacao
	switch {
	case errors.As(err, &validacao):
		responderErro(w, http.StatusUnprocessableEntity, validacao.Regra)
	case errors.Is(err, negocio.ErrChaveOutroConteudo):
		responderErro(w, http.StatusUnprocessableEntity,
			"essa Chave-Pedido já foi usada num pedido diferente: use outra chave para um pedido novo")
	case errors.Is(err, negocio.ErrPessoaInvalida):
		responderErro(w, http.StatusUnauthorized,
			"cabeçalho X-Pessoa ausente ou inválido: use de 1 a 40 letras minúsculas, números ou hífen")
	case errors.Is(err, negocio.ErrNaoEncontrada):
		responderErro(w, http.StatusNotFound, "sala não encontrada")
	case errors.Is(err, negocio.ErrSobreposicao):
		responderErro(w, http.StatusConflict, "a sala já está reservada nesse horário")
	case errors.Is(err, negocio.ErrLimite):
		responderErro(w, http.StatusConflict, "você já tem 3 reservas futuras, o máximo permitido")
	case errors.Is(err, negocio.ErrJaComecou):
		responderErro(w, http.StatusConflict, "a reserva já começou e não pode ser cancelada")
	case errors.Is(err, negocio.ErrIndisponivel):
		slog.Warn("pedido: banco indisponível", "erro", err)
		responderErro(w, http.StatusServiceUnavailable, "serviço indisponível, tente de novo")
	default:
		slog.Error("pedido falhou", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}
