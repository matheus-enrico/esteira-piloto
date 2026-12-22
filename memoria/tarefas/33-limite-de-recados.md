# #33 Mural guarda no máximo 10.000 recados

- `negocio/recado.go`: `LimiteRecados = 10000` e `ErrMuralCheio`. O contrato de `Recados.Gravar` diz que, cheio, devolve `ErrMuralCheio` sem gravar.
- `dados/memoria.go`: a conferência fica dentro da trava que incrementa o `id`. No `Servico`, fora dela, pedidos simultâneos passariam do limite.
- `rotas/recados.go`: cheio responde 507 com `{"erro":"mural cheio: o limite é 10000 recados"}`. A leitura do corpo foi para `lerTexto`, porque o lint acusou complexidade no `gravar`.
- `rotas/limite_test.go`: recusa do 10.001º, borda exata, inválidos com o mural cheio e pedidos simultâneos perto do limite, também com `-race`.
- Nenhuma volta ao DEV. QA, CLIENTE (isolado), REVIEW e SEC aprovaram de primeira.
- Origem: sugestão do SEC na entrega da versao-1.
