// Package negocio guarda as regras do mural de recados, sem saber de HTTP nem de onde os dados ficam.
package negocio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// TamanhoMaximo é o limite do texto de um recado, em caracteres (SPEC, seção 4.1).
const TamanhoMaximo = 280

// LimiteRecados é quantos recados o mural guarda; cheio, recusa o novo em vez de
// apagar o mais antigo, para não sumir recado de ninguém (docs/DECISOES.md).
const LimiteRecados = 10000

// ErrMuralCheio diz que o mural já tem LimiteRecados recados e não grava mais.
var ErrMuralCheio = fmt.Errorf("mural cheio: o limite é %d recados", LimiteRecados)

// ErrTextoInvalido marca um texto que o mural não aceita; a mensagem diz o que corrigir.
var ErrTextoInvalido = errors.New("texto inválido")

// ErroTexto diz o que corrigir no texto do recado.
type ErroTexto struct {
	Mensagem string
}

func (e ErroTexto) Error() string { return e.Mensagem }

// Is faz errors.Is(err, ErrTextoInvalido) reconhecer qualquer ErroTexto.
func (e ErroTexto) Is(alvo error) bool { return alvo == ErrTextoInvalido }

func validarTexto(texto string) error {
	if strings.TrimSpace(texto) == "" {
		return ErroTexto{Mensagem: "texto: escreva o recado"}
	}
	if utf8.RuneCountInString(texto) > TamanhoMaximo {
		return ErroTexto{Mensagem: fmt.Sprintf("texto: use no máximo %d caracteres", TamanhoMaximo)}
	}
	return nil
}

// Recado é uma mensagem deixada no mural.
type Recado struct {
	ID       int64
	Texto    string
	CriadoEm time.Time
}

// Recados é onde os recados ficam guardados.
type Recados interface {
	// Gravar devolve ErrMuralCheio, sem gravar nada, quando já há LimiteRecados recados.
	// A conferência fica com quem guarda para valer também com pedidos simultâneos.
	Gravar(ctx context.Context, texto string) (Recado, error)
	Listar(ctx context.Context) ([]Recado, error)
}

// Servico aplica as regras antes de guardar ou listar recados.
type Servico struct {
	recados Recados
}

// NovoServico cria o serviço sobre o lugar onde os recados ficam.
func NovoServico(recados Recados) *Servico {
	return &Servico{recados: recados}
}

// Gravar confere o texto e guarda o recado.
func (s *Servico) Gravar(ctx context.Context, texto string) (Recado, error) {
	// A validação vem antes de guardar para que um texto recusado não gaste id.
	if err := validarTexto(texto); err != nil {
		return Recado{}, err
	}
	recado, err := s.recados.Gravar(ctx, texto)
	if err != nil {
		return Recado{}, fmt.Errorf("gravar recado: %w", err)
	}
	return recado, nil
}

// Listar devolve os recados do mais novo para o mais antigo.
func (s *Servico) Listar(ctx context.Context) ([]Recado, error) {
	lista, err := s.recados.Listar(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar recados: %w", err)
	}
	return lista, nil
}

// Buscar devolve os recados que contêm o texto, do mais novo para o mais antigo.
// Maiúsculas não contam e acentos contam: decisão em docs/DECISOES.md.
func (s *Servico) Buscar(ctx context.Context, texto string) ([]Recado, error) {
	lista, err := s.Listar(ctx)
	if err != nil {
		return nil, fmt.Errorf("buscar recados: %w", err)
	}
	procurado := strings.ToLower(texto)
	achados := make([]Recado, 0, len(lista))
	for _, recado := range lista {
		if strings.Contains(strings.ToLower(recado.Texto), procurado) {
			achados = append(achados, recado)
		}
	}
	return achados, nil
}
