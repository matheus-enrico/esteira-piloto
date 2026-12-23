# Arquitetura — versão 1 (reserva de salas)

Uma parte só (`api`, Go + PostgreSQL). O difícil é concorrência: sobreposição, limite de 3 por pessoa e
`Chave-Pedido` repetida, inclusive atrasada. Quem decide é o banco, nunca "ler e depois gravar" sem trava.

## Dados (migração `0001`, com `btree_gist`)
- **salas** `(nome text PK)`, semeada com `azul`, `verde`, `amarela`. **reservas** — dona: a pessoa em `pessoa`.
  - `id uuid PK DEFAULT gen_random_uuid()` (não sequencial: não dá para adivinhar ids de outros).
  - `sala text NOT NULL REFERENCES salas`, `pessoa text NOT NULL CHECK (pessoa ~ '^[a-z0-9-]{1,40}$')`.
  - `periodo tstzrange NOT NULL`, sempre `[inicio, fim)`: a que começa quando a outra termina não colide.
  - `EXCLUDE USING gist (sala WITH =, periodo WITH &&)` — a sobreposição não pode ser escrita.
  - `CHECK`s de reforço: `[)` e não vazio; 15 min a 4 h; início e fim múltiplos de 900 s (Nova York tem
    deslocamento de horas inteiras); início ≥ 07:00 e fim ≤ 22:00 do mesmo dia em `America/New_York`.
  - Índice `(pessoa, lower(periodo))` para contar as futuras e listar `GET /reservas`.
  - Estados **futura** (`lower(periodo) > agora`) e **começada**, derivados da hora. Cancelar = `DELETE`.
- **chaves** `(pessoa, chave, resumo bytea, reserva_id uuid, sala text, periodo tstzrange, PK (pessoa, chave))`,
  `CHECK (length(chave) BETWEEN 1 AND 64)`. **Sem chave estrangeira para reservas**: a chave sobrevive ao
  cancelamento e guarda a resposta original. `resumo` = SHA-256 de `sala|inicio|fim` normalizados. Só grava
  quando cria a reserva. Nunca é apagada nesta versão (uma linha pequena por pedido com chave).
- "Agora" vem sempre do Go (`negocio.Relogio`) e entra nas consultas como parâmetro, nunca `now()` do SQL.

## Módulos
- `main.go`: lê `PORT`/`DATABASE_URL`, importa `time/tzdata`, sobe o servidor **antes** de o banco responder.
- `internal/negocio/` — valida o formato de **todo texto que vai ao banco**, antes de qualquer consulta (o
  Postgres recusa UTF-8 inválido e NUL com `22021`): sala `^[a-z]{1,20}$` (senão 404 sem consultar), pessoa
  `^[a-z0-9-]{1,40}$` (401), id uuid (404), dia `AAAA-MM-DD` (422), `Chave-Pedido` com `utf8.ValidString`, sem
  controle (`< 0x20`, `0x7f`), 1 a 64 runas como o `length` do banco (422). Depois: regras de tempo (grade de
  15 min, 07–22, mesmo dia, 15 min–4 h, ≤ 90 dias, não no passado), fuso, livres, a ordem de reservar e os erros
  (`ErrSobreposicao`, `ErrLimite`, `ErrChaveOutroConteudo`, `ErrNaoEncontrada`, `ErrJaComecou`,
  `ErrValidacao{regra}`, `ErrIndisponivel`, `ErrInterno`). Declara `Repositorio` e `Transacao`. Não fala com ninguém.
- `internal/dados/` — implementa as interfaces; esconde SQL, travas, pool e códigos do Postgres. Todo erro passa
  por uma função só, `traduzir(err)` em `dados/erros.go`, decidida por **ter ou não SQLSTATE**, não caso a caso:
  1. `sql.ErrNoRows` é tratado onde acontece. "Ainda não migrou" → `ErrIndisponivel`.
  2. **Sem `*pgconn.PgError` na cadeia** (o banco não chegou a responder: recusa, corte, EOF, `ConnectError`,
     `ErrBadConn`, `conn closed`, `ErrConnDone`, prazo do contexto) → `ErrIndisponivel` (503).
  3. Com SQLSTATE: `23P01`→`ErrSobreposicao`; `23503` em `sala`→`ErrNaoEncontrada`; classes `08`, `40`, `53`,
     `57`, `58` (conexão, deadlock/serialização, recursos, banco reiniciando, sistema) → `ErrIndisponivel`.
  4. **Qualquer outro SQLSTATE** (`22`, `23` não previsto, `42`…) é defeito nosso → `ErrInterno` só com código e
     restrição (`fmt.Errorf("inserir reserva: %s %s: %w", code, restricao, negocio.ErrInterno)`), sem `%w` do
     erro do driver. `Detail`/`Message` trazem a linha (pessoa, chave) e nunca são lidos.
  Custo aceito: erro de programação sem SQLSTATE (`Scan` com tipo errado) sai como 503; os testes pela rota
  passam por todas as consultas.
- `internal/rotas/` — HTTP: `X-Pessoa` (401), `MaxBytesReader` 4 KB (413), tipos próprios de entrada e saída,
  erro → status (`ErrInterno` → 500 `{"erro":"erro interno"}`). Padrão vazio em `mux.Handler(r)` → 404/405 em
  JSON, mantendo `Allow`. Prazo de 2,5 s no contexto de cada pedido.

### Pool e subida
- `dados.Abrir(ctx, url, migracoes fs.FS)` não bloqueia: `SetMaxOpenConns(20)`, `SetMaxIdleConns(20)`,
  `SetConnMaxLifetime(5 min)`; uma goroutine tenta migrar a cada 1 s (prazo de 2 s cada) e, quando consegue,
  liga `pronto` (`atomic.Bool`). Sem `pronto`, todo método devolve `ErrIndisponivel` sem tocar nas tabelas.
- Acima de 20 conexões, espera-se na fila do `database/sql`, que respeita o prazo (→ 503). Dentro da
  transação só se usa a `Transacao`, nunca o `*sql.DB`: segunda conexão com trava na mão esgota o pool.

### Reservar (a ordem importa)
1. Só o formato (ver `negocio`), antes de abrir transação; errado → 401/404/422. Calcula `resumo`.
2. `BEGIN`; `pg_advisory_xact_lock(hashtextextended('pessoa:'||$pessoa, 0))` — serializa a mesma pessoa.
3. Com chave: busca `(pessoa, chave)`. Achou e `resumo` igual → 201 com a resposta guardada (mesmo `id`,
   mesmo corpo, mesmo que a reserva tenha começado ou sido cancelada). `resumo` diferente → 422. **A chave vem
   antes das regras de tempo**: repetir às 09:01 o pedido gravado às 08:59 devolve R1, não 422.
4. Só então, com `agora` lido depois da trava: regras de tempo (422), sala existe (404), futuras ≥ 3 (409 limite).
5. `tx.TravarSala(sala)`: `pg_advisory_xact_lock(hashtextextended('sala:'||$sala, 0))`. **Sempre pessoa e
   depois sala, uma sala por transação**: quem espera a sala não segura nada que outro espere, então não há
   ciclo. Sem ela, o `EXCLUDE` insere no índice e espera a outra transação, e duas se esperam (`40P01`).
6. `INSERT` da reserva (o `EXCLUDE` continua sendo quem garante; a trava só tira a corrida) e, com chave,
   `INSERT` em chaves com a resposta. 7. `COMMIT`. Colisão de hash só faz duas travas esperarem; não erra.

`negocio` chama `Repositorio.NaTravaDaPessoa(ctx, pessoa, func(tx Transacao) error)` e faz os passos 3–6;
`dados` abre a transação, pega a trava da pessoa e faz commit/rollback. **COMMIT cortado é ambíguo** (o
cliente recebe `conn closed` e a reserva foi gravada): 503, e o retry com a chave devolve a reserva.

### Cancelar
`DELETE ... WHERE id=$1 AND pessoa=$2 AND lower(periodo) > $agora RETURNING id`. Zero linhas → busca
`id+pessoa`: existe → 409 (já começou); senão 404. Id que não é uuid → o mesmo 404. A chave não é tocada.

### Livres
`SELECT lower, upper FROM reservas WHERE sala=$1 AND periodo && $janela ORDER BY lower(periodo)` (usa o
índice do `EXCLUDE`); `negocio` subtrai da janela 07–22. Sala inexistente → 404. Cancelar e livres não pegam trava.

## O que nunca pode acontecer
A lista que vale, com a prova de cada regra, está em `nunca.txt`; a tabela explica o porquê.

| Regra | Conferência |
|---|---|
| Duas reservas sobrepostas na mesma sala | `EXCLUDE` gist; teste de 100 pedidos simultâneos pela rota, com o banco de `dados.Abrir` → 1×201, 99×409, nenhum 5xx |
| Deadlock (`40P01`) entre pessoas na mesma sala | trava de sala depois da de pessoa; teste de corrida: 30 rodadas de 100 pedidos de pessoas diferentes, mesma sala, início e duração sorteados e sobrepostos → só 201 e 409, nenhum 5xx, cada rodada < 2 s |
| Pool estoura o banco (53300 vira 503) | `SetMaxOpenConns(20)` em `dados.Abrir`; teste confere `Stats().MaxOpenConnections == 20` + os testes acima |
| Pessoa com 4 futuras | trava consultiva por pessoa; teste de 10 simultâneos → exatamente 3×201 |
| Mesma `Chave-Pedido` cria duas reservas | PK `(pessoa, chave)` + trava; teste de 20 repetições simultâneas → 1 reserva |
| Chave ressuscita depois de cancelar | chaves sem FK; teste: POST k1 → 201 R1, DELETE → 204, POST k1 igual → 201 com id R1 e `GET /reservas` vazio; k1 com outro corpo → 422 |
| Retry com chave cai em regra de tempo | chave antes das regras de tempo; teste com `Relogio` fixo: grava às 08:59, avança para 09:01, repete → 201 R1 |
| Texto inválido chega ao banco (`22021` → 500) | validação de formato em `negocio` antes de qualquer consulta; teste de tabela pela rota: `Chave-Pedido` vazia, com `\xff`, com controle, com 65 runas → 422 (64 aceita); `GET /salas/%ff/livres`, `/salas/%00/livres`, `/salas/AZUL/livres` → 404; `DELETE /reservas/%ff` → 404; `dia=%ff` → 422 |
| Erro de banco não previsto vaza SQL ou dados | `traduzir` só guarda código e restrição; teste em `dados` grava chave de 65 direto pela `Transacao` e confere `errors.Is(ErrInterno)` e que o texto não tem `INSERT`, `Failing row` nem a pessoa; rota: 500 `{"erro":"erro interno"}`; `fronteiras.txt` |
| Erro de conexão vira 500 | regra "sem SQLSTATE → indisponível"; teste de tabela de `traduzir` com `io.EOF`, `io.ErrUnexpectedEOF`, `driver.ErrBadConn`, `sql.ErrConnDone`, `net.OpError{ECONNREFUSED}`, `ECONNRESET`, prazo, e `PgError` `08006`, `40P01`, `40001`, `53300`, `57P03`, `58000` → `ErrIndisponivel`; `22021`, `23514`, `42P01` → `ErrInterno` |
| Banco cai no meio da consulta ou do COMMIT → 500 | `bancoteste.Intermediario` com modo "corta ao ver" (entrega os bytes que contêm o texto e fecha a volta): corta no `INSERT INTO reservas` → POST dá 503; corta no `commit` → 503, e o retry com a mesma chave → 201 com a reserva gravada, sem segunda |
| Consulta antes da migração (42P01 → 500) | barreira `pronto`, com **banco no ar**: teste abre `dados.Abrir` num banco vazio com as migrações reais mais uma última `99999_espera.sql` (`SELECT 1/(SELECT count(*) FROM liberado)`), que falha até o teste gravar em `liberado`. Antes: POST → 503 (sem a barreira daria 201 ou 500). Depois de liberar: 201 em até 3 s. `dados.Abrir` recebe a pasta de migrações por isso |
| Banco fora do ar sem 503 em 3 s, ou sem voltar sozinho (SPEC 5) | prazo de 2,5 s + migração a cada 1 s; `bancoteste.Intermediario` (encaminha/recusa/não responde): subida com recusa → 503; não responde → 503 em < 3 s; volta a encaminhar → 201 em até 3 s, sem reiniciar |
| Reserva fora da grade/horário/duração | validação em `negocio` (teste de tabela) + `CHECK`s no banco |
| Pessoa vê ou cancela reserva alheia | toda consulta de reserva filtra `pessoa=$`; teste: outra pessoa recebe 404 idêntico ao inexistente |
| Resposta revela quem reservou | saída de `livres` só tem intervalos; teste confere o JSON sem `pessoa`; 409 não cita ninguém |
| SQL ou `X-Pessoa` em erro/log | `fronteiras.txt` (sem `err.Error()` em resposta, sem pessoa em log, sem `Detail`/`Message`) + teste que força erro e lê corpo e log |
| SQL montado com texto do usuário | `fronteiras.txt` (sem `Sprintf` com SQL) |
| Erro em texto puro (404/405/413) | teste de rota inexistente, método errado e corpo de 5 KB |
| `livres` lento | teste de desempenho: 50 mil reservas, 20 clientes, p95 ≤ 150 ms |
| Reservas somem ao reiniciar | Postgres com volume; teste de reabrir o banco e listar |

## Quando algo falha
- **Banco fora do ar, travado, cheio (`53300`) ou reiniciando (`57P03`):** `ErrIndisponivel` → 503
  `{"erro":"serviço indisponível, tente de novo"}` em ≤ 2,5 s. O pool troca a conexão quebrada sozinho.
- **Banco fora do ar na subida:** o servidor sobe e responde 503; a migração tenta a cada 1 s; voltou → ok.
- **Conexão cortada no meio:** 503. Se foi no `COMMIT`, a reserva pode ter sido gravada; o retry com chave a devolve.
- **Pedido repetido por queda de rede:** sem chave vira 409 (colide consigo); com chave, mesma resposta 201.
- **Transação abortada no meio:** `defer tx.Rollback()`; as travas são da transação e soltam junto.

## Dúvidas resolvidas
Testadas num Postgres 18.7 (`deadlock_timeout` 1 s) com pgx v5.13, num programa Go à parte.
- *`EXCLUDE` sozinho dá deadlock?* Sim. 30 rodadas de 100 inserções sobrepostas sorteadas, só trava de pessoa:
  7×`40P01` e 5 prazos de 5 s estourados. Com a trava de sala depois da de pessoa: 0 e 0; rodada mais lenta 64 ms.
  (100 pedidos para o **mesmo** horário não reproduzem: por isso o teste sorteia.)
- *Pool sem limite estoura o banco?* Sim: limite de 97 conexões e transações de 50 ms → 4×`53300`. Com 20: 0.
- *Limite de 3 sem trava?* 9, 10 e 8 aceitas de 10. Com a trava: 3. *Chave 20× junto?* 1 criada.
- *Texto inválido?* `\xff` e `a\x00b` como chave e como sala: `22021` nos dois casos.
- *Erro de conexão tem SQLSTATE?* Não: cortada no meio da consulta → `*pgconn.pgconnError` "conn closed" (não
  é `io.EOF` nem `ErrBadConn`); dentro da transação idem e o `Commit` depois dá `connLockError`; recusada →
  `*pgconn.ConnectError`. Daí a regra pela ausência de `PgError`, e não por lista de erros.
- *COMMIT cortado?* Intermediário que entrega o `commit` e fecha a volta: cliente recebe `conn closed`, a linha está gravada.
- *Barreira com banco no ar?* Banco vazio, migração-trava falhando: goose devolve erro e não aplica nada,
  consulta direta dá `42P01`; depois de liberar, a nova tentativa aplica tudo. (Versão `00000` é ignorada
  pelo goose; por isso a trava é a última, `99999`.)
- *O erro do Postgres vaza dados?* `Detail` de `23505` traz `(pessoa, chave)=(ana-segredo, k)`; ler só `Code` e restrição.
- *Banco cai e volta?* Sem responder → prazo em 2,506 s; voltou → 1º pedido ok em 7 ms, sem reiniciar.
- *Fuso, desempenho, `ServeMux`:* `CHECK`s certos em 14/03/2027; livres 0,05 ms com 50 mil; `mux.Handler` dá `""`.

## Caminhos recusados
- **Tratar `40P01` repetindo a transação:** o deadlock custa 1 s de `deadlock_timeout` cada e pode encadear
  (5 prazos estourados no teste); a trava de sala evita em vez de remediar. `40P01` fica como 503 de reserva.
- **Chave com `ON DELETE CASCADE`:** o retry atrasado depois de cancelar criava outra reserva.
- **Validar tempo antes de olhar a chave:** o retry legítimo de um pedido já gravado virava 422.
- **Tradução por lista de erros de conexão:** sempre falta um (`conn closed`, `connLockError` não estão em lista nenhuma).
- **Espera crescente de até 1 min na subida:** 503 por até 60 s depois que o banco voltou.
- **`SERIALIZABLE` / `SELECT ... FOR UPDATE` em `pessoas`:** repetição em `40001` ou tabela fora do escopo.
- **Checar sobreposição em Go; slots de 15 min com `UNIQUE`; `cancelada_em`; `timestamp` sem fuso:** perde a
  corrida; 16 linhas por reserva; `EXCLUDE` com `WHERE` sem pedido do SPEC; bug na mudança de horário.

## Ordem
1. Migração + `dados.Abrir` (pool, barreira, `traduzir`) + reservar com as duas travas e chave, e os testes de
   corrida, de chave depois de cancelar e de retry depois do horário (o mais arriscado).
2. Banco fora do ar e cortes: `bancoteste.Intermediario`, prazo, 503, volta sozinho, COMMIT ambíguo.
3. Cancelar (404 igual para alheia/inexistente, 409 começada) e `GET /reservas`.
4. Livres (junção de vizinhos, fuso) + teste de desempenho com 50 mil.
5. Casca HTTP: 401, 413, 404/405 em JSON, validações 422 com mensagem por regra.
