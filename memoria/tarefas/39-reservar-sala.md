# #39 — Reservar uma sala sem sobreposição e com limite de 3

**Feito.** `POST /reservas` com a migração `0001` (salas, `reservas` com `EXCLUDE` gist e `CHECK`s, `chaves` ainda sem uso), `dados.Abrir` que não bloqueia (pool de 20, migração com ticker de 1 s, barreira `pronto`), `traduzir` por SQLSTATE, travas pessoa → sala, pacote `negocio` com as regras de tempo e `rotas.Servidor` com prazos.

**Voltas ao DEV: 2.**
1. REVIEW e SEC: `CHECK` aceitava período sem fim; corpo de 5 KB com espaços no fim passava (o `Decoder` para no `}`); sem `X-Pessoa` dava 400 em vez de 401; log da migração levava o SQL cru do goose; `codigo[:2]` sem checar o tamanho; `/saude` sem prazo.
2. REVIEW: migração com `time.After` depois de cada tentativa (pronto em 3,04 s); junto, corpo `null` → 422, `X-Pessoa` repetido → 401, prazos do `http.Server`, `sql.ErrNoRows` → erro interno.

Quase tudo o que voltou já estava em "Pontos do CRITICO" de `docs/DECISOES.md`, que a issue não citava. Ver [[licoes/2026-12-pontos-do-critico-na-issue]].

**Ficou para a #44:** 404/405 em JSON (o CLIENTE apontou nas três passadas).
**Para a #41:** `/saude` responde 200 antes de `pronto`; `Migrar()` devolve erro cru do goose.
