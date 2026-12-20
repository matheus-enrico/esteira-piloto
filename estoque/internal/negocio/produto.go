// Package negocio tem as regras do estoque, sem conhecer HTTP nem banco.
package negocio

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	nomeMaximo       = 100
	quantidadeMaxima = 1_000_000
)

// ErroDeValidacao diz o campo errado e como corrigir.
type ErroDeValidacao struct {
	Campo    string
	Correcao string
}

func (e ErroDeValidacao) Error() string {
	return e.Campo + ": " + e.Correcao
}

// O que pode estar errado num cadastro.
var (
	ErrNomeInvalido       = ErroDeValidacao{"nome", "informe de 1 a 100 letras"}
	ErrQuantidadeInvalida = ErroDeValidacao{"quantidade", "informe um número inteiro de 0 a 1000000"}
)

// ErrProdutoNaoEncontrado avisa que nenhum produto tem o id pedido.
var ErrProdutoNaoEncontrado = errors.New("produto não encontrado")

// Produto é o que o estoque guarda.
type Produto struct {
	ID         int64
	Nome       string
	Quantidade int
}

// Produtos é onde os produtos ficam guardados.
type Produtos interface {
	Salvar(ctx context.Context, nome string, quantidade int) (Produto, error)
	Buscar(ctx context.Context, id int64) (Produto, error)
}

// Estoque cadastra e consulta produtos.
type Estoque struct {
	produtos Produtos
}

// NovoEstoque usa o lugar dado para guardar os produtos.
func NovoEstoque(produtos Produtos) *Estoque {
	return &Estoque{produtos: produtos}
}

// Cadastrar guarda um produto novo. O que não segue as regras volta como ErroDeValidacao.
func (e *Estoque) Cadastrar(ctx context.Context, nome string, quantidade int) (Produto, error) {
	if !nomeValido(nome) {
		return Produto{}, ErrNomeInvalido
	}
	if quantidade < 0 || quantidade > quantidadeMaxima {
		return Produto{}, ErrQuantidadeInvalida
	}
	return e.produtos.Salvar(ctx, nome, quantidade)
}

// Consultar devolve ErrProdutoNaoEncontrado quando o id não existe.
func (e *Estoque) Consultar(ctx context.Context, id int64) (Produto, error) {
	return e.produtos.Buscar(ctx, id)
}

func nomeValido(nome string) bool {
	return strings.TrimSpace(nome) != "" &&
		utf8.RuneCountInString(nome) <= nomeMaximo &&
		!strings.ContainsFunc(nome, unicode.IsControl)
}
