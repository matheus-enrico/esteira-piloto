package negocio

import "errors"

// Erros que as camadas de fora traduzem para a resposta.
var (
	ErrPessoaInvalida = errors.New("pessoa ausente ou fora do formato")
	ErrNaoEncontrada  = errors.New("não encontrada")
	ErrSobreposicao   = errors.New("horário já reservado na sala")
	ErrLimite         = errors.New("limite de reservas futuras atingido")
	ErrJaComecou      = errors.New("reserva já começou")
	// ErrChaveOutroConteudo: a Chave-Pedido já foi usada pela pessoa num pedido diferente.
	ErrChaveOutroConteudo = errors.New("chave já usada com outro conteúdo")
	ErrIndisponivel       = errors.New("banco indisponível")
	ErrInterno            = errors.New("erro interno")
)

// ErrValidacao diz qual regra do pedido não foi cumprida, numa frase que pode ir ao cliente.
type ErrValidacao struct{ Regra string }

func (e ErrValidacao) Error() string { return e.Regra }
