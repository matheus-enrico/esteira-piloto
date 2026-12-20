# Banco de dados no Java (Spring Data JPA e Flyway)

O endereço chega em `SPRING_DATASOURCE_URL`. Na esteira, quem sobe o banco é `scripts/`: não use Docker nem Testcontainers por conta própria.

## Onde fica cada coisa
| Lugar | Conteúdo |
|---|---|
| `model/` | as entidades (`@Entity`) |
| `repository/` | as consultas (`JpaRepository`) |
| `src/main/resources/db/migration/` | o SQL que cria e muda as tabelas |

## Mudar uma tabela
1. Crie `V<próximo número>__<o_que_muda>.sql`, por exemplo `V1__cria_clientes.sql`.
2. Mude a entidade para combinar. Se não combinar, a aplicação não sobe e diz por quê.
3. Migração que já está na `main` não se edita: crie outra.

O Flyway aplica as migrações sozinho quando a aplicação sobe, também nos testes.

## Padrões
- Transação no Service: `@Transactional`, ou `@Transactional(readOnly = true)` quando só lê.
- Vai tratar repetição ou falta? Use `saveAndFlush` e trate o `DataIntegrityViolationException`: com `save`, o erro só aparece no fim.
- O que não pode repetir ou faltar é regra do banco (`UNIQUE`, `NOT NULL`, chave estrangeira), não só do código.
- `@Query` só com parâmetro (`:email`), nunca com texto juntado.
- Relação entre entidades é `LAZY`. Para trazer junto, `join fetch` ou `@EntityGraph`.

## Testes
- Com o banco de verdade, sem simular nem usar H2.
- `@Transactional` na classe de teste: o que cada teste grava some no fim.
