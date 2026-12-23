# #40 — Repetir um pedido com Chave-Pedido devolve a mesma reserva

**Feito.** `Chave-Pedido` validada em `negocio/chave.go` antes de qualquer consulta (UTF-8, sem controle `< 0x20`/`0x7f`, 1 a 64 runas; cabeçalho repetido → 422). Na transação, logo depois da trava da pessoa e antes das regras de tempo, `Transacao.BuscarChave`: mesmo resumo → 201 com a resposta guardada; outro → `ErrChaveOutroConteudo` (422). `GravarChave` vai junto com o `INSERT` da reserva. O resumo usa sala e instantes Unix, então o mesmo instante escrito de outro jeito conta como o mesmo pedido. Não houve migração nova: a tabela `chaves` já vinha da `0001`.

**Voltas ao DEV: 0.** A QA reforçou os testes (corpo igual nas 20 simultâneas, pedido recusado não gasta a chave, chave de 65 gravada direto → `ErrInterno` sem vazar) e escreveu `roteiros/repetir-pedido.sh`. Depois do REVIEW, o roteiro deixou de supor a sala `verde` livre.

**Revisão:** a 1ª do REVIEW não valeu, porque a cópia quebrou. Hoje `scripts/copia.sh` se recusa a rodar de dentro dela.

**Ficou para a #41:** retry com a chave depois de um COMMIT cortado. **Para a #44:** a tabela que percorre todas as rotas. **Sugestão (CLIENTE, REVIEW, SEC):** os controles C1 (`U+0080`–`U+009F`) passam, o que segue a arquitetura.
