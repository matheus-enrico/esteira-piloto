# Decisões

O que o MAESTRO decidiu sem perguntar, porque o SPEC não respondia. As mais importantes primeiro, em cada versão.

<!-- Formato:
## versao-1
### Saldo sai como texto, e não número (#4)
Dúvida: ... Escolha: ... Motivo: ... Alternativa: ... Fácil de desfazer: sim.

### Pendências
- #8 parada: o que falta, e o que o dono precisa decidir.
-->

## versao-1
### Arquitetura aprovada pelo CRITICO na 3ª rodada
Dúvida: como garantir sem corrida a sobreposição, o limite de 3 e a `Chave-Pedido`. Escolha: `EXCLUDE` gist no banco, trava consultiva por pessoa e depois por sala, chave guardada sem vínculo com a reserva (vale depois do cancelamento). Motivo: o ARQUITETO reproduziu no Postgres que, sem as travas, o limite estoura e há deadlock (40P01). Alternativa: `SERIALIZABLE` com repetição. Fácil de desfazer: sim, antes do código.
O CRITICO de modelo principal não respondeu na rodada 2; a revisão seguiu com o reserva (`agy --model gemini-helium-xhigh`). O CRITICO não tinha Go nem Postgres: não reexecutou os testes do ARQUITETO, revisou lendo.

### Chave-Pedido reenviada depois de cancelar devolve a reserva cancelada, sem criar outra
Dúvida: o SPEC não diz. Escolha: a chave continua valendo e devolve 201 com a reserva original. Motivo: "repetir não cria outra" (SPEC 4.1). Alternativa: 404 ou 410. Fácil de desfazer: sim.

### Pontos do CRITICO para levar às issues (não bloquearam)
- Migração tentada com `Ticker` de 1 s, encerrando no `Close`; erro do goose não vai cru para o log (traz SQL).
- Corpo lido inteiro sob `MaxBytesReader` de 4096 antes do `Unmarshal` (5 KB com espaços no fim tem de dar 413).
- `Livres` consulta `salas` mesmo sem reservas; `GET /reservas` em ordem crescente; `Chave-Pedido` vazia ou duplicada dá 422.
- `CHECK`s com `NOT lower_inf/upper_inf`; `sql.ErrNoRows` fora da tradução para 503.
- `/saude` não exige `X-Pessoa`.

### Reservar (#39)
- **"Até 90 dias" conta por dia do calendário:** vale até o fim do 90º dia, no fuso de Nova York. Alternativa: 90 × 24 h a partir de agora. Fácil de desfazer: sim.
- **Corpo que não é JSON, com tipo errado, `null` ou com sobra depois do objeto: 422** (como pede a #44), e não 400. Fácil de desfazer: sim.
- **`X-Pessoa` é conferido antes do corpo e tem de vir uma vez só;** repetido dá 401. Fácil de desfazer: sim.
- **`dados.Abrir` recusa na hora endereço de banco malformado**, com erro fixo que não repete o endereço (pode ter senha). Banco fora do ar não impede a subida.
- **Prazos do servidor:** 2 s para o cabeçalho, 3 s para o corpo, 5 s para escrever, 30 s ocioso.
- **404/405 em texto puro ficaram para a #44:** o CLIENTE apontou nas três passadas; é critério dela, não da #39.
- **Ambiente das revisões:** a cópia de REVIEW e SEC não tem `go` nem `postgres`, e no SEC o `git diff` falhou (`alternates` apontando para a pasta do Mac): revisaram lendo. O SEC da 1ª volta respondeu com o reserva (`agy --model gemini-helium-xhigh`). Vai para a retro: mexer em `scripts/copia.sh` é do dono.
- **Sugestões que ficaram para a #41:** `/saude` responde 200 antes de `pronto`; `Migrar()` (não usada pelo servidor) devolve erro cru do goose.
