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

### Chave-Pedido (#40)
- **`Chave-Pedido` repetida no cabeçalho: 422**, como o `X-Pessoa` repetido (ponto do CRITICO). Fácil de desfazer: sim.
- **O mesmo pedido é o mesmo conteúdo, e não o mesmo texto:** o resumo usa sala e instantes. `09:00` e `09:00:00` com a mesma chave devolvem a mesma reserva. Alternativa: comparar o corpo cru. Fácil de desfazer: sim.
- **Pedido recusado (409/422) não grava a chave:** ela fica livre para o mesmo pedido dar certo depois. Fácil de desfazer: sim.
- **Controles C1 (`U+0080`–`U+009F`) são aceitos na chave:** a arquitetura só proíbe `< 0x20` e `0x7f`, e o Postgres os aceita sem erro. CLIENTE, REVIEW e SEC apontaram como sugestão. Fica para o dono, se quiser restringir. Fácil de desfazer: sim.
- **Revisão:** o REVIEW de modelo principal não respondeu, e o reserva (`gemini-helium-xhigh`) não conseguiu rodar nada porque a cópia quebrou. O REVIEW aprovou na 2ª tentativa, com `claude` e uma cópia nova. A 1ª passada do CLIENTE foi para um endereço errado, por erro do MAESTRO: não vale. A 2ª aprovou.

### Banco fora do ar (#41)
- **`GET /saude` dá 503 `{"situacao":"iniciando"}` antes de as migrações terminarem** (ponto pendente da #39). O corpo segue `situacao`, sem `erro`: REVIEW e SEC sugeriram trocar, o que cabe na #44 (todo erro em JSON com `erro`). Fácil de desfazer: sim.
- **Banco da aplicação que não existe dá 500, e não 503.** O CLIENTE só chegou a esse estado porque reiniciou o container em memória e o banco sumiu; numa queda normal os dados ficam. Não reprovou. Alternativa: traduzir o SQLSTATE `3D000` para indisponível. Fácil de desfazer: sim.
- **Revisão:** QA, REVIEW e SEC responderam com o reserva `claude` (os `agy` não responderam). O comando `cliente` ficou sem cota; o CLIENTE foi recrutado com `claude`, sem isolamento, e aprovou. Não conferiu de fora o corte no meio da gravação nem a barreira das migrações: isso tem teste.
- **TRIAGEM** apontou `POST /reservas` sem conferir `Pronto()`; `NaTravaDaPessoa` já confere, então não voltou ao DEV.

### Ver e cancelar (#42)
- **Cancelar apaga a linha** (`DELETE`), como diz a arquitetura, e não marca como cancelada. A `Chave-Pedido` não é tocada e continua devolvendo a reserva original (decisão acima). Fácil de desfazer: sim.
- **Lista sem desempate:** duas reservas da mesma pessoa no mesmo horário, em salas diferentes, saem em ordem indefinida entre si. O REVIEW sugeriu `ORDER BY lower(periodo), id`; não pediu, ficou como sugestão. Fácil de desfazer: sim.
- **`GET` e `DELETE` com corpo grande dão 200/204, e não 413** (o corpo é ignorado). Apontado pelo SEC como sugestão; vai para a #44, que trata do limite de 4 KB.
- **Revisão:** QA, REVIEW e SEC responderam com o programa principal. O `cliente` saiu sem parecer (código 4, não era cota); o CLIENTE foi recrutado com `claude`, sem isolamento, e aprovou.
- **Esteira atualizada no começo da issue:** a `ensaio-rigor` mudou duas vezes; entrou na versão pelos PRs #49 e #50, com o conflito do `papeis/MAESTRO.md` resolvido pela versão do dono.

### Horários livres (#43)
- **`dia` repetido na query usa o primeiro valor** (`?dia=2027-03-10&dia=x` dá 200). REVIEW e SEC sugeriram recusar; o SPEC não diz, e o `X-Pessoa` repetido dá 401 por ser identidade. Alternativa: 422. Fácil de desfazer: sim.
- **A query é lida antes de conferir o `X-Pessoa`:** o SEC tentou explorar com 800 KB sem autenticação e recebeu 401 em 1,4 ms (o `MaxHeaderBytes` limita). Ficou como sugestão. Fácil de desfazer: sim.
- **50 mil reservas só no teste Go:** pela API cabem no máximo 16.200 horários futuros, então o CLIENTE e o roteiro de produto não conferem esse volume. O teste mede p95 de poucos ms (limite 150 ms).
- **Revisão:** QA, REVIEW e SEC responderam com o programa principal; o comando `cliente` funcionou, com isolamento, e aprovou. TRIAGEM não apontou nada.

### Erros em JSON (#44)
- **GET e DELETE com corpo acima de 4 KB dão 413, mas só depois do `X-Pessoa`:** sem ele, 401 primeiro (identidade antes do corpo, como no POST). Até 4 KB o corpo é ignorado. Fácil de desfazer: sim.
- **`/saude` com 503 traz `erro` e mantém `situacao`** (`iniciando` ou banco fora), para não quebrar quem lê `situacao`. Fácil de desfazer: sim.
- **Campo `sala`, `inicio` ou `fim` ausente, `null` ou `""`: 422 dizendo o campo,** e não 404 de sala inexistente. O REVIEW apontou como sugestão; o CLIENTE reprovou por isso e voltou ao DEV (volta 1).
- **Redirecionamento do mux (caminho com `//`) passa como veio** (307 do Go), sem virar JSON: não é erro. Fácil de desfazer: sim.
- **Pendências que seguem como antes:** controles C1 na `Chave-Pedido` (dono), `dia` repetido na query, `X-Pessoa` conferido depois da query, lista sem desempate.
- **Revisão:** QA, REVIEW e SEC responderam com o programa principal nas duas passadas; o `cliente` rodou com isolamento e aprovou na 2ª. TRIAGEM não apontou nada.

### O que nunca pode acontecer (#55)
- **A issue nasceu na entrega:** `scripts/versao.sh entregar` exige `nunca.txt`, que não existia quando a arquitetura foi feita. O ARQUITETO o escreveu a partir da arquitetura aprovada; o CRITICO não foi chamado, porque nenhuma decisão de arquitetura mudou. Fácil de desfazer: sim.
- **CLIENTE não chamado:** só entraram provas; ele experimenta o produto inteiro na entrega.
- **50 mil reservas continuam só no teste Go;** o `desempenho.json` mede de fora com 20 pessoas ao mesmo tempo, sem esse volume.
- **Sugestões do REVIEW que ficaram:** baixar o maior dia sorteado em `horario_sorteado_test.go` e acertar o "hoje" sorteado de madrugada em `sequencias_sorteadas_test.go`. Não mudam o resultado dos testes.
- **Pendência, para o dono:** o ARQUITETO apontou que HTTP malformado (controle no `X-Pessoa`, `/%zz` no caminho) recebe do próprio Go um 400 em texto puro, antes de chegar ao nosso código, e o SPEC 6 pede todo erro em JSON. Alternativa: um proxy na frente ou trocar a leitura do HTTP, caro para um pedido que nenhum cliente comum faz.

### Entrega da versao-1
- **CLIENTE (com isolamento), REVIEW e SEC aprovaram a versão inteira na 1ª passada,** com o programa principal. Nada virou issue. O MAESTRO conferiu à parte que as reservas continuam depois de `scripts/aplicacao.sh reiniciar`.
- **`Chave-Pedido` já usada, repetida com a sala fora do formato (`"ROXA"`): 404, e não 422.** O SPEC 4.1 diz 422 para a mesma chave com outro conteúdo; a arquitetura confere o formato antes de olhar a chave. Nenhuma reserva é criada. Sala em formato válido que não existe (`"roxa"`) dá 422. Alternativa: olhar a chave antes da sala. Fácil de desfazer: sim.
- **Mutações:** 12 de 14 pegas (85%); parou por tempo antes do fim da amostra. Os 2 que passaram: `existe` trocado junto com erro, que o chamador ignora, e o tempo de vida da conexão com o banco, que não tem teste.
- **Sugestões que ficaram:** `MaxHeaderBytes` menor que 1 MB; recusar campo desconhecido no JSON; não escrever corpo vazio ao repetir redirecionamento.

### Pendências
- **HTTP malformado recebe 400 em texto puro** (`GET /%zz`), contra o SPEC 6: a resposta sai do próprio Go. O dono decide se aceita ou se põe um proxy na frente (detalhe na #55).
- **`Chave-Pedido` com sala fora do formato** (acima): o dono decide se quer 422.
- **Controles C1 na `Chave-Pedido`** são aceitos (#40): o dono decide se restringe.
