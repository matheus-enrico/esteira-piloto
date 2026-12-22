# Decisões

O que o MAESTRO decidiu sem perguntar, porque o SPEC não respondia. As mais importantes primeiro, em cada versão.

## versao-1
### Mural guarda no máximo 10.000 recados e, cheio, recusa o novo com 507 (#33)
Dúvida: o SPEC não limita quantos recados o mural guarda, e o SEC apontou que eles crescem sem limite na memória. Escolha: limite de 10.000; cheio, `POST /recados` responde 507 com o motivo no campo `erro` e não apaga nenhum. Motivo: não sumir recado de ninguém. Alternativa: apagar o mais antigo, ou paginação. Fácil de desfazer: sim.

### `texto` nulo é tratado como texto errado, e não como texto ausente (#32)
Dúvida: o SPEC não diz o que responder a `{"texto": null}`. Escolha: 400 com "texto: deve ser um texto, entre aspas", como número ou booleano; campo ausente ou vazio continua "texto: escreva o recado". Motivo: `null` não é texto, e a mensagem diz o que corrigir. Fácil de desfazer: sim.

### O 405 lista os métodos aceitos, e o redirecionamento do endereço limpo continua (#32)
Dúvida: o SPEC só pede erro em JSON. Escolha: o 405 mantém o cabeçalho `Allow` e a mensagem diz "use GET, HEAD, POST"; endereço com barra dupla ou `..` continua recebendo o 307 do Go para o endereço limpo, sem JSON, por não ser erro. Fácil de desfazer: sim.

### Busca vazia devolve a lista inteira (#28)
Dúvida: o SPEC não diz o que `GET /recados?busca=` (sem texto) devolve. Escolha: a lista inteira, como sem o parâmetro. Motivo: texto vazio está contido em todos os recados; é o resultado menos surpreendente. Alternativa: 400. Fácil de desfazer: sim.

### Busca não diferencia maiúsculas de minúsculas, e acentos contam (#28)
Dúvida: o SPEC não diz se "pão" acha "Pão de queijo". Escolha: não diferencia maiúsculas; "pao" não acha "pão". Motivo: o exemplo do SPEC busca "pão" e o natural é achar recados com "Pão". Alternativa: ignorar acentos também. Fácil de desfazer: sim.

### Corpo acima de 16 KB responde 413, e não 400 (#27)
Dúvida: o SPEC só diz que é recusado. Escolha: 413, com o motivo no campo `erro`. Motivo: é o código HTTP próprio para corpo grande demais. Alternativa: 400. Fácil de desfazer: sim.

### Texto gravado como veio, e o limite de 280 conta letras (#27)
Dúvida: o SPEC não diz se corta espaços nas pontas nem se 280 são letras ou bytes. Escolha: grava como veio; 280 letras (um acento ou emoji conta como uma). Motivo: não mudar o que a pessoa escreveu; contar como ela conta. Fácil de desfazer: sim.

### Pedidos ao mesmo tempo conferidos com -race à mão (#27)
Dúvida: `scripts/verificar.sh` não roda os testes com o detector de corrida, e agente não altera `scripts/`. Escolha: DEV e QA rodaram `go test -race` à mão e passou. Fácil de desfazer: sim.

### A entrega da versao-1 teve duas rodadas
Na primeira, CLIENTE e SEC acharam problemas, que viraram #32 e #33. Na segunda, CLIENTE e SEC aprovaram; o REVIEW reprovou só pela #29, que já estava parada e é do dono. Como é o limite de duas rodadas e não há problema novo, a versão vai para a ensaio-fim com a #29 como pendência.

### Pendências
- #29 parada: o aviso `Mural de recados no ar` teria de ser escrito por `scripts/aplicacao.sh`, que agente não altera. O dono decide: mudar o script ele mesmo na ensaio-fim, ou mudar o critério do SPEC (por exemplo, a api escrever o aviso no log).
- O dono decide se `scripts/verificar.sh` passa a rodar com `-race`, para o porteiro garantir o critério de pedidos ao mesmo tempo.
