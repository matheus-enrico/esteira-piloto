package dados

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"app/internal/negocio"
)

// Produtos guarda os produtos no banco.
type Produtos struct {
	banco *sql.DB
}

// NovosProdutos usa o banco dado.
func NovosProdutos(banco *sql.DB) *Produtos {
	return &Produtos{banco: banco}
}

// Salvar grava um produto novo e devolve com o id que o banco deu.
func (p *Produtos) Salvar(ctx context.Context, nome string, quantidade int) (negocio.Produto, error) {
	produto := negocio.Produto{Nome: nome, Quantidade: quantidade}
	err := p.banco.QueryRowContext(ctx,
		"INSERT INTO produtos (nome, quantidade) VALUES ($1, $2) RETURNING id", nome, quantidade).Scan(&produto.ID)
	if err != nil {
		return negocio.Produto{}, fmt.Errorf("salvar produto: %w", err)
	}
	return produto, nil
}

// Buscar devolve negocio.ErrProdutoNaoEncontrado quando o id não existe.
func (p *Produtos) Buscar(ctx context.Context, id int64) (negocio.Produto, error) {
	produto := negocio.Produto{ID: id}
	err := p.banco.QueryRowContext(ctx,
		"SELECT nome, quantidade FROM produtos WHERE id = $1", id).Scan(&produto.Nome, &produto.Quantidade)
	if errors.Is(err, sql.ErrNoRows) {
		return negocio.Produto{}, negocio.ErrProdutoNaoEncontrado
	}
	if err != nil {
		return negocio.Produto{}, fmt.Errorf("buscar produto: %w", err)
	}
	return produto, nil
}
