# Arquitetura — versão 1 (reserva de salas)

Uma parte só (`api`, Go + PostgreSQL). O difícil é concorrência: sobreposição, limite de 3 por pessoa e
`Chave-Pedido` repetida ao mesmo tempo. Tudo isso é decidido pelo banco, nunca por "ler e depois gravar" sem trava.

## Dados
Migração `0001` cria tudo; extensão `btree_gist` vem antes.

- **salas** `(nome text PK)`. Semeada na migração com `azul`, `verde`, `amarela`. Ninguém mais escreve.
- **reservas** — dona: a pessoa em `pessoa`.
  - `id uuid PK DEFAULT gen_random_uuid()` (não sequencial: não dá para adivinhar ids de outros).
  - `sala text NOT NULL REFERENCES salas`, `pessoa text NOT NULL CHECK (pessoa ~ '^[a-z0-9-]{1,40}$')`.
  - `periodo tstzrange NOT NULL`, sempre `[inicio, fim)`: assim a que começa quando a outra termina não colide.
  - `EXCLUDE USING gist (sala WITH =, periodo WITH &&)` — a sobreposição não pode ser escrita.
  - `CHECK`s de reforço: `[)` e não vazio; duração entre 15 min e 4 h; início e fim múltiplos de 900 s
    (Nova York tem deslocamento de horas inteiras, então alinhar em UTC é alinhar no fuso); início ≥ 07:00
    e fim ≤ 22:00 do mesmo dia em `America/New_York`.
  - Índice `(pessoa, lower(periodo))` para contar as futuras e listar `GET /reservas`.
  - Estados: **futura** (`lower(periodo) > agora`) e **começada/passada**. Não há coluna de estado: é derivado
    da hora, então não pode ficar errado. Cancelar = `DELETE` (a linha some; o horário volta livre na hora).
- **chaves** `(pessoa, chave, resumo bytea, reserva_id uuid REFERENCES reservas ON DELETE CASCADE,
  PK (pessoa, chave))`, `CHECK (length(chave) BETWEEN 1 AND 64)`. `resumo` = SHA-256 de `sala|inicio|fim`
  já normalizados. Só grava em sucesso; cancelar a reserva apaga a chave.
- "Agora" vem sempre do Go (`negocio.Relogio`) e entra nas consultas como parâmetro, nunca `now()` do SQL:
  regra e banco concordam sobre a hora, e o teste pode fixá-la.

## Módulos
- `main.go`: lê `PORT`/`DATABASE_URL`, importa `time/tzdata` (a imagem pode não ter zoneinfo), liga tudo.
- `internal/negocio/` — esconde as regras: valida pedido (grade de 15 min, 07–22, mesmo dia, 15 min–4 h,
  ≤ 90 dias, não no passado), converte de/para `America/New_York`, calcula livres juntando vizinhos, define
  os erros do domínio (`ErrSobreposicao`, `ErrLimite`, `ErrChaveOutroConteudo`, `ErrNaoEncontrada`,
  `ErrJaComecou`, `ErrValidacao{regra}`, `ErrIndisponivel`) e a interface `Repositorio` de que precisa.
  Não fala com ninguém.
- `internal/dados/` — implementa `Repositorio`. Esconde SQL, travas e códigos do Postgres; traduz
  `23P01`→`ErrSobreposicao`, `23503` da sala→`ErrNaoEncontrada`, falha de conexão/tempo→`ErrIndisponivel`.
  Nenhum texto do erro do banco sai daqui.
- `internal/rotas/` — esconde HTTP: lê `X-Pessoa` (401), `MaxBytesReader` 4 KB (413), JSON de entrada e
  saída em tipos próprios, mapeia erro de domínio → status. Envolve o `ServeMux`: se `mux.Handler(r)`
  devolve padrão vazio, responde 404/405 em JSON (mantendo `Allow`). Põe prazo de 2,5 s no contexto.

### Reservar (a transação que importa)
1. `BEGIN`; `SELECT pg_advisory_xact_lock(hashtextextended($pessoa, 0))` — serializa os pedidos da mesma pessoa.
2. Se há `Chave-Pedido`: busca `(pessoa, chave)`. Achou e `resumo` igual → devolve a reserva (201, mesmo corpo).
   Resumo diferente → 422.
3. Conta futuras da pessoa; ≥ 3 → 409 "limite de 3 reservas futuras".
4. `INSERT` da reserva (o `EXCLUDE` decide a disputa entre pessoas) e, se houver chave, `INSERT` em chaves.
5. `COMMIT`. Colisão de hash da trava só faz duas pessoas esperarem uma pela outra; não erra.

### Cancelar
`DELETE ... WHERE id=$1 AND pessoa=$2 AND lower(periodo) > $agora RETURNING id`. Zero linhas → busca
`id+pessoa`: existe → 409 (já começou); senão 404. Id que não é uuid → o mesmo 404, sem 400.

### Livres
`SELECT lower, upper FROM reservas WHERE sala=$1 AND periodo && $janela ORDER BY lower(periodo)` (usa o
índice do `EXCLUDE`); o `negocio` subtrai da janela 07–22 do dia. Sala inexistente → 404 (consulta a `salas`).

## O que nunca pode acontecer
| Regra | Conferência |
|---|---|
| Duas reservas sobrepostas na mesma sala | `EXCLUDE` gist; teste de 100 pedidos simultâneos → 1×201, 99×409 |
| Pessoa com 4 futuras | trava consultiva por pessoa; teste de 10 simultâneos → exatamente 3×201 |
| Mesma `Chave-Pedido` cria duas reservas | PK `(pessoa, chave)` + trava; teste de 20 repetições simultâneas → 1 reserva |
| Reserva fora da grade/horário/duração | validação em `negocio` (teste de tabela) + `CHECK`s no banco |
| Pessoa vê ou cancela reserva alheia | toda consulta de reserva filtra `pessoa=$`; teste: outra pessoa recebe 404 idêntico ao inexistente |
| Resposta revela quem reservou | tipos de saída de `livres` só têm intervalos; teste confere o JSON sem campo `pessoa` |
| SQL ou `X-Pessoa` em erro/log | `fronteiras.txt` (sem `err.Error()` em resposta, sem pessoa em log) + teste que força erro de banco e lê corpo e log |
| SQL montado com texto do usuário | `fronteiras.txt` (sem `Sprintf` com SQL) |
| Erro em texto puro (404/405/413) | teste de rota inexistente, método errado e corpo de 5 KB |
| `livres` lento | teste de desempenho: 50 mil reservas, 20 clientes, p95 ≤ 150 ms |
| Reservas somem ao reiniciar | Postgres com volume; teste de reabrir o banco e listar |

## Quando algo falha
- **Banco fora do ar ou lento:** todo acesso usa o contexto com prazo de 2,5 s; estourou ou sem conexão →
  `ErrIndisponivel` → 503 `{"erro":"serviço indisponível, tente de novo"}`. O pool do `database/sql`
  reconecta sozinho no pedido seguinte; nada a reiniciar. `SetConnMaxLifetime` curto (5 min) limpa conexões mortas.
- **Banco fora do ar na subida:** hoje `main.go` morre em `log.Fatal`. Trocar por tentar migrar com espera
  crescente (até 1 min entre tentativas) enquanto o servidor já responde 503.
- **Pedido repetido por queda de rede:** sem `Chave-Pedido` vira 409 (sobreposição com a própria) — esperado;
  com chave, devolve a mesma reserva.
- **Transação abortada no meio:** `defer tx.Rollback()`; trava consultiva é de transação, solta junto.

## Dúvidas resolvidas
Testadas num Postgres 18.7 com pgx v5.13 (pasta temporária, programa Go à parte).
- *`EXCLUDE` aguenta 100 inserções simultâneas?* 100 goroutines, pool de 20: 1 ok, 99 com `23P01`.
- *Contar e inserir sem trava respeita o limite de 3?* Não: 3 rodadas deram 9, 10 e 8 aceitas de 10. Com
  `pg_advisory_xact_lock` por pessoa: 3 aceitas nas 3 rodadas.
- *Mesma chave 20× ao mesmo tempo?* Com a trava por pessoa: 1 criada, 19 acharam a chave.
- *Os `CHECK`s de fuso funcionam?* Encostadas aceitas; 21:45–22:15 e 06:00–07:00 recusadas; 07:00 do dia
  da mudança de horário (14/03/2027, −04) aceita.
- *Desempenho de livres?* 50 mil reservas: a consulta usa o índice do `EXCLUDE`, 0,05 ms no banco.
- *`ServeMux` deixa saber quando não achou rota?* `mux.Handler(r)` devolve padrão `""` com 404, ou 405 com `Allow`.

## Caminhos recusados
- **`SERIALIZABLE` para o limite de 3:** exige repetir a transação em erro `40001`; a trava por pessoa é mais
  simples e não falha.
- **Linha por pessoa com `SELECT ... FOR UPDATE`:** cria tabela `pessoas` sem cadastro no escopo; a trava consultiva basta.
- **Checar sobreposição em Go antes de inserir:** perde a corrida; só o `EXCLUDE` é atômico.
- **Grade de slots de 15 min (uma linha por slot com `UNIQUE`):** até 16 linhas por reserva e cancelamento
  em várias linhas; o `tstzrange` é uma linha e o banco faz a conta.
- **Cancelar marcando `cancelada_em`:** obrigaria o `EXCLUDE` a ter `WHERE`, e nada no SPEC pede histórico.
- **`timestamp` sem fuso:** a mudança de horário viraria bug silencioso; `timestamptz` + conversão em `negocio`.

## Ordem
1. Migração completa + reservar com trava, chave e os testes de concorrência (o mais arriscado).
2. Cancelar (404 igual para alheia/inexistente, 409 começada) e `GET /reservas`.
3. Livres (junção de vizinhos, fuso) + teste de desempenho com 50 mil.
4. Banco fora do ar: prazo, 503, subida sem banco.
5. Casca HTTP: 401, 413, 404/405 em JSON, validações 422 com mensagem por regra.
