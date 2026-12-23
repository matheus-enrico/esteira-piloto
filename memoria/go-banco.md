# Banco de dados no Go (database/sql e goose)

O endereço chega em `DATABASE_URL`. Na esteira, quem sobe o banco é `scripts/`: não use Docker nem Testcontainers por conta própria.

## Onde fica cada coisa
| Lugar | Conteúdo |
|---|---|
| `internal/dados/migracoes/` | o SQL que cria e muda as tabelas |
| `internal/dados/banco.go` | abre o banco e aplica as migrações, ao subir a aplicação |
| `internal/dados/` | as consultas, uma estrutura por assunto, que recebe o `*sql.DB` |
| `internal/dados/bancoteste/` | `bancoteste.Novo(t)` |

Quem junta tudo é o `main.go`: cria o banco, entrega a `dados`, que entrega a `negocio`, que entrega a `rotas`.

## Mudar uma tabela
Crie `internal/dados/migracoes/0001_<o-que-muda>.sql`, com o próximo número:

    -- +goose Up
    CREATE TABLE clientes (id BIGINT PRIMARY KEY, email VARCHAR(255) NOT NULL UNIQUE);

    -- +goose Down
    DROP TABLE clientes;

Migração que já está na `main` não se edita: crie outra.

## Padrões
- Valor do usuário só como parâmetro: `$1` no PostgreSQL, `?` no MySQL. Nunca juntado ao texto.
- Sempre as versões com contexto: `QueryContext`, `ExecContext`. Depois de um `Query`, confira `rows.Err()`.
- Mais de uma gravação que precisa valer junta: `BeginTx`, com `defer tx.Rollback()`.
- O que não pode repetir ou faltar é regra do banco (`UNIQUE`, `NOT NULL`, chave estrangeira). `dados` traduz o erro dele para um erro de `negocio`.
- Erro de banco ou do goose nunca vai cru para log ou resposta: o texto traz SQL. Só SQLSTATE e nome da restrição.
- Faixa (`tstzrange`) com `CHECK` exige `NOT lower_inf(...) AND NOT upper_inf(...)`: com o limite `NULL`, os outros `CHECK`s passam.

## Testes
- Com o banco de verdade, sem simular. `bancoteste.Novo(t)` dá a cada teste um banco só dele, já com as tabelas.
- Banco caindo, travando ou cortando no meio: `bancoteste.NovoIntermediario(t, modo)`, com `Mudar` e `CortaAoVer`. Migração presa: `bancoteste.MigracoesComTrava(t)`.
- Cortar em qualquer ponto da conversa com o banco: `CortaNaMensagem(n)`, e `Cortou()` diz se chegou a cortar.
- Teste com banco próprio usa `t.Parallel()` e um banco só: há 6 vagas por pacote, e com dois um esperaria a vaga do outro. Quem mede tempo ou lê o log não é paralelo.
- `go test` guarda o resultado: para procurar falha que aparece às vezes, `-count=3`.
