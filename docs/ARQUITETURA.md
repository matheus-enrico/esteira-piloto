# Arquitetura — versão 1 (reserva de salas)

Uma parte só (`api`, Go + PostgreSQL). O difícil é concorrência: sobreposição, limite de 3 por pessoa e
`Chave-Pedido` repetida, inclusive atrasada. Quem decide é o banco, nunca "ler e depois gravar" sem trava.

## Dados
Migração `0001` cria tudo; extensão `btree_gist` vem antes.

- **salas** `(nome text PK)`. Semeada na migração com `azul`, `verde`, `amarela`. Ninguém mais escreve.
- **reservas** — dona: a pessoa em `pessoa`.
  - `id uuid PK DEFAULT gen_random_uuid()` (não sequencial: não dá para adivinhar ids de outros).
  - `sala text NOT NULL REFERENCES salas`, `pessoa text NOT NULL CHECK (pessoa ~ '^[a-z0-9-]{1,40}$')`.
  - `periodo tstzrange NOT NULL`, sempre `[inicio, fim)`: a que começa quando a outra termina não colide.
  - `EXCLUDE USING gist (sala WITH =, periodo WITH &&)` — a sobreposição não pode ser escrita.
  - `CHECK`s de reforço: `[)` e não vazio; 15 min a 4 h; início e fim múltiplos de 900 s (Nova York tem
    deslocamento de horas inteiras); início ≥ 07:00 e fim ≤ 22:00 do mesmo dia em `America/New_York`.
  - Índice `(pessoa, lower(periodo))` para contar as futuras e listar `GET /reservas`.
  - Estados: **futura** (`lower(periodo) > agora`) e **começada/passada**, derivados da hora (sem coluna que
    possa ficar errada). Cancelar = `DELETE`; o horário volta livre na hora.
- **chaves** `(pessoa, chave, resumo bytea, reserva_id uuid, sala text, periodo tstzrange, PK (pessoa, chave))`,
  `CHECK (length(chave) BETWEEN 1 AND 64)`. **Sem chave estrangeira para reservas**: a chave sobrevive ao
  cancelamento e guarda a resposta original. `resumo` = SHA-256 de `sala|inicio|fim` normalizados. Só grava
  quando cria a reserva. Nunca é apagada nesta versão (uma linha pequena por pedido com chave).
- "Agora" vem sempre do Go (`negocio.Relogio`) e entra nas consultas como parâmetro, nunca `now()` do SQL.

## Módulos
- `main.go`: lê `PORT`/`DATABASE_URL`, importa `time/tzdata`, sobe o servidor **antes** de o banco responder.
- `internal/negocio/` — as regras: formato do pedido, `Chave-Pedido` (1 a 64 caracteres, contados com
  `utf8.RuneCountInString`, igual ao `length` do banco), regras de tempo (grade de 15 min, 07–22, mesmo dia,
  15 min–4 h, ≤ 90 dias, não no passado), fuso, livres, a ordem dos passos de reservar e os erros do domínio
  (`ErrSobreposicao`, `ErrLimite`, `ErrChaveOutroConteudo`, `ErrNaoEncontrada`, `ErrJaComecou`,
  `ErrValidacao{regra}`, `ErrIndisponivel`, `ErrInterno`). Declara `Repositorio` e `Transacao`. Não fala com ninguém.
- `internal/dados/` — implementa as interfaces. Esconde SQL, travas, pool e códigos do Postgres. Traduz por
  código: `23P01`→`ErrSobreposicao`; `23503` em `sala`→`ErrNaoEncontrada`; classe `08`, `53300`, `57P0x`,
  prazo estourado e "ainda não migrou"→`ErrIndisponivel`; **qualquer outro**→`ErrInterno` com só código e
  nome da restrição (`fmt.Errorf("inserir reserva: %s %s: %w", code, restricao, negocio.ErrInterno)`), sem
  `%w` do erro do driver. `Detail`/`Message` do Postgres trazem a linha (pessoa, chave) e nunca são lidos.
- `internal/rotas/` — HTTP: `X-Pessoa` (401), `MaxBytesReader` 4 KB (413), tipos próprios de entrada e
  saída, erro de domínio → status (`ErrInterno` → 500 `{"erro":"erro interno"}`). Envolve o `ServeMux`: padrão
  vazio em `mux.Handler(r)` → 404/405 em JSON, mantendo `Allow`. Prazo de 2,5 s no contexto de cada pedido.

### Pool e subida
- `dados.Abrir` não bloqueia: `sql.Open`, `SetMaxOpenConns(20)`, `SetMaxIdleConns(20)`,
  `SetConnMaxLifetime(5 min)`, e uma goroutine tenta migrar a cada 1 s (cada tentativa com prazo de 2 s) até
  conseguir; então liga `pronto` (`atomic.Bool`). Enquanto `pronto` é falso, todo método de `dados` devolve
  `ErrIndisponivel` sem tocar nas tabelas (nada de `42P01`). Banco voltou → pronto em até ~1 s.
- 20 conexões ficam bem abaixo do `max_connections` (100 por padrão); quem passa disso espera na fila do
  `database/sql`, que respeita o prazo do contexto (estourou → 503, nunca 500).
- Dentro de uma transação só se usa a `Transacao` (o `tx`), nunca o `*sql.DB`: pegar uma segunda conexão
  com a trava na mão pode esgotar o pool.

### Reservar (a ordem importa)
1. `rotas`/`negocio` validam **só o formato**: JSON, sala no formato, datas que se leem, `Chave-Pedido` 1–64.
   Formato errado → 422 antes de abrir transação. Calcula `resumo`.
2. `BEGIN`; `pg_advisory_xact_lock(hashtextextended($pessoa, 0))` — serializa os pedidos da mesma pessoa.
3. Com chave: busca `(pessoa, chave)`. Achou e `resumo` igual → 201 com a resposta guardada (mesmo `id`,
   mesmo corpo, mesmo que a reserva tenha começado ou sido cancelada). `resumo` diferente → 422. **A chave vem
   antes das regras de tempo**: repetir às 09:01 o pedido gravado às 08:59 devolve R1, não 422.
4. Só então, com `agora` lido depois da trava: regras de tempo (422), sala existe (404), futuras ≥ 3 (409 limite).
5. `INSERT` da reserva (o `EXCLUDE` decide a disputa entre pessoas) e, com chave, `INSERT` em chaves com a resposta.
6. `COMMIT`. Colisão de hash da trava só faz duas pessoas esperarem uma pela outra; não erra.

Em código: `negocio` chama `Repositorio.NaTravaDaPessoa(ctx, pessoa, func(tx Transacao) error)`; os passos
3–5 ficam em `negocio`, e `dados` só abre a transação, pega a trava e faz commit/rollback.

### Cancelar
`DELETE ... WHERE id=$1 AND pessoa=$2 AND lower(periodo) > $agora RETURNING id`. Zero linhas → busca
`id+pessoa`: existe → 409 (já começou); senão 404. Id que não é uuid → o mesmo 404. A chave não é tocada.

### Livres
`SELECT lower, upper FROM reservas WHERE sala=$1 AND periodo && $janela ORDER BY lower(periodo)` (usa o
índice do `EXCLUDE`); `negocio` subtrai da janela 07–22. Sala inexistente → 404.

## O que nunca pode acontecer
| Regra | Conferência |
|---|---|
| Duas reservas sobrepostas na mesma sala | `EXCLUDE` gist; teste de 100 pedidos simultâneos pela rota, com o banco de `dados.Abrir` → 1×201, 99×409, nenhum 5xx |
| Pool estoura o banco (53300 vira 503) | `SetMaxOpenConns(20)` em `dados.Abrir`; teste confere `Stats().MaxOpenConnections == 20` + o teste acima |
| Pessoa com 4 futuras | trava consultiva por pessoa; teste de 10 simultâneos → exatamente 3×201 |
| Mesma `Chave-Pedido` cria duas reservas | PK `(pessoa, chave)` + trava; teste de 20 repetições simultâneas → 1 reserva |
| Chave ressuscita depois de cancelar | chaves sem FK para reservas; teste: POST k1 → 201 R1, DELETE R1 → 204, POST k1 igual → 201 com id R1 e `GET /reservas` vazio; POST k1 com outro corpo → 422 |
| Retry com chave cai em regra de tempo | chave antes das regras de tempo; teste com `Relogio` fixo: grava às 08:59, avança para 09:01, repete → 201 R1 |
| Chave fora de 1–64 vira 500 | validação de formato em `negocio` (teste de tabela: vazia, 64 aceita, 65 → 422) + `CHECK` no banco |
| Erro de banco não previsto vaza SQL ou dados | `ErrInterno` só com código e restrição; teste em `dados` que grava chave de 65 direto pela `Transacao` e confere `errors.Is(ErrInterno)` e que o texto não tem `INSERT`, `Failing row` nem a pessoa; teste de rota: 500 `{"erro":"erro interno"}`; `fronteiras.txt` |
| Consulta antes da migração (42P01 → 500) | barreira `pronto`; teste: `Abrir` com banco fora do ar → rota responde 503, não 500 |
| Banco fora do ar sem 503 em 3 s, ou sem voltar sozinho (SPEC 5) | prazo de 2,5 s por pedido + migração a cada 1 s; teste com `bancoteste.Intermediario` (TCP de mentira na frente do banco, com modos encaminha/recusa/não responde): subida com recusa → 503; não responde → 503 em < 3 s; volta a encaminhar → 201 em até 3 s, sem reiniciar; derruba conexões no meio → próximo pedido ok |
| Reserva fora da grade/horário/duração | validação em `negocio` (teste de tabela) + `CHECK`s no banco |
| Pessoa vê ou cancela reserva alheia | toda consulta de reserva filtra `pessoa=$`; teste: outra pessoa recebe 404 idêntico ao inexistente |
| Resposta revela quem reservou | saída de `livres` só tem intervalos; teste confere o JSON sem `pessoa`; 409 não cita ninguém |
| SQL ou `X-Pessoa` em erro/log | `fronteiras.txt` (sem `err.Error()` em resposta, sem pessoa em log, sem `Detail`/`Message` do Postgres) + teste que força erro e lê corpo e log |
| SQL montado com texto do usuário | `fronteiras.txt` (sem `Sprintf` com SQL) |
| Erro em texto puro (404/405/413) | teste de rota inexistente, método errado e corpo de 5 KB |
| `livres` lento | teste de desempenho: 50 mil reservas, 20 clientes, p95 ≤ 150 ms |
| Reservas somem ao reiniciar | Postgres com volume; teste de reabrir o banco e listar |

## Quando algo falha
- **Banco fora do ar ou travado:** prazo de 2,5 s → `ErrIndisponivel` → 503 `{"erro":"serviço indisponível,
  tente de novo"}`. O pool descarta a conexão quebrada e abre outra no pedido seguinte; nada a reiniciar.
- **Banco fora do ar na subida:** o servidor sobe e responde 503; a migração tenta a cada 1 s; voltou → ok.
- **Banco cheio de conexões (`53300`) ou reiniciando (`57P03`):** 503, nunca 500.
- **Pedido repetido por queda de rede:** sem chave vira 409 (colide consigo); com chave, mesma resposta 201.
- **Transação abortada no meio:** `defer tx.Rollback()`; a trava é da transação e solta junto.

## Dúvidas resolvidas
Testadas num Postgres 18.7 com pgx v5.13 (pasta temporária, programa Go à parte).
- *`EXCLUDE` aguenta 100 inserções simultâneas?* 1 ok, 99 com `23P01`.
- *Pool sem limite estoura o banco?* Sim: com limite de 97 conexões (papel sem superusuário) e transações
  de 50 ms, 4 pedidos deram `53300`. Com `SetMaxOpenConns(20)`: 1 ok, 99 `23P01`, o mais lento em 270 ms.
- *Contar e inserir sem trava respeita o limite de 3?* Não: 9, 10 e 8 aceitas de 10. Com a trava: 3 nas 3 rodadas.
- *Mesma chave 20× ao mesmo tempo?* Com a trava: 1 criada, 19 acharam a chave.
- *O erro do Postgres vaza dados?* Sim: `Detail` de `23505` traz `(pessoa, chave)=(ana-segredo, k)` e o de
  `23514` traz a linha inteira. `Message` traz só o nome da restrição. Daí: ler só `Code` e `ConstraintName`.
- *Banco cai e volta (intermediário TCP):* recusando → erro na hora; sem responder → prazo em 2,506 s;
  voltou → 1º pedido ok em 7 ms, sem reiniciar. `sql.Open` sem banco não falha; a 1ª consulta depois que ele
  volta funciona.
- *`CHECK`s de fuso funcionam?* Encostadas aceitas; 21:45–22:15 e 06:00–07:00 recusadas; 07:00 do dia
  da mudança de horário (14/03/2027, −04) aceita.
- *Desempenho de livres?* 50 mil reservas: usa o índice do `EXCLUDE`, 0,05 ms no banco.
- *`ServeMux` deixa saber quando não achou rota?* `mux.Handler(r)` devolve padrão `""` com 404, ou 405 com `Allow`.

## Caminhos recusados
- **Chave com `ON DELETE CASCADE`:** cancelar apagava a chave e o retry atrasado criava outra reserva.
- **Validar tempo antes de olhar a chave:** o retry legítimo de um pedido já gravado virava 422.
- **Espera crescente de até 1 min na subida:** 503 por até 60 s depois que o banco voltou; 1 s fixo custa um ping.
- **`SERIALIZABLE` para o limite de 3:** exige repetir em `40001`; a trava por pessoa é mais simples e não falha.
- **Linha por pessoa com `SELECT ... FOR UPDATE`:** cria tabela `pessoas` sem cadastro no escopo.
- **Checar sobreposição em Go antes de inserir:** perde a corrida; só o `EXCLUDE` é atômico.
- **Grade de slots de 15 min com `UNIQUE`:** até 16 linhas por reserva; `tstzrange` é uma linha.
- **Cancelar marcando `cancelada_em`:** obrigaria o `EXCLUDE` a ter `WHERE`; o SPEC não pede histórico.
- **`timestamp` sem fuso:** a mudança de horário viraria bug silencioso.

## Ordem
1. Migração + `dados.Abrir` (pool, barreira `pronto`, tradução de erros) + reservar com trava e chave, e os
   testes de concorrência, de chave depois de cancelar e de retry depois do horário (o mais arriscado).
2. Banco fora do ar: `bancoteste.Intermediario`, prazo, 503, volta sozinho.
3. Cancelar (404 igual para alheia/inexistente, 409 começada) e `GET /reservas`.
4. Livres (junção de vizinhos, fuso) + teste de desempenho com 50 mil.
5. Casca HTTP: 401, 413, 404/405 em JSON, validações 422 com mensagem por regra.
