# Banco de dados no Next.js (Drizzle)

O endereço chega em `DATABASE_URL`. Na esteira, quem sobe o banco é `scripts/`: não use Docker nem Testcontainers por conta própria.

## Onde fica cada coisa
| Lugar | Conteúdo |
|---|---|
| `lib/servidor/banco/tabelas.ts` | as tabelas |
| `lib/servidor/banco/conexao.ts` | `banco`, a ligação usada pelo projeto todo |
| `migracoes/` | o SQL que cria e muda as tabelas, gerado a partir de `tabelas.ts` |
| `testes/banco.ts` | `limparBanco()` |

## Mudar uma tabela
1. Mude `tabelas.ts`.
2. Gere a migração: `scripts/rodar.sh <pasta> npx drizzle-kit generate --name <o-que-muda>`.
3. Leia o SQL gerado e faça commit dele. Migração que já está na `main` não se edita: crie outra.

Os scripts aplicam as migrações sozinhos, antes dos testes e de subir a aplicação.

## Padrões
- Consulta fica em `lib/servidor/`, nunca na página nem no componente.
- Nada de texto do usuário dentro de `sql.raw`.
- Mais de uma gravação que precisa valer junta: `banco.transaction`.
- O que não pode repetir ou faltar é regra do banco (`unique`, `notNull`, chave estrangeira), não só do código.
- Página que lê o banco usa `export const dynamic = "force-dynamic"`: o banco não existe na hora do build.

## Testes
- Com o banco de verdade, sem simular. A primeira linha do arquivo é `// @vitest-environment node`.
- `beforeEach(limparBanco)`: cada teste começa vazio e cria o que precisa.
