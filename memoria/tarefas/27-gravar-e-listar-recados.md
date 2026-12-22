# #27 Gravar e listar recados

- `POST /recados` e `GET /recados` nas três camadas: `rotas/recados.go`, `negocio/recado.go` (tipo `Recado`, interface `Recados`, `Servico` que confere o texto) e `dados/memoria.go` (recados só na memória, com `sync.Mutex`).
- O texto é conferido antes de gravar: texto inválido não gasta `id`. O limite de 280 conta letras, não bytes. O texto é gravado como veio.
- `Listar` devolve uma cópia, do mais novo para o mais antigo; sem recados, `[]`.
- Corpo acima de 16 KB responde 413; texto inválido e corpo que não é um JSON só respondem 400. Erros no campo `erro`.
- Voltou ao DEV uma vez (QA): o corpo era lido com `json.Decoder`, que para no fim do primeiro JSON. Corpo grande com espaços depois do JSON, e lixo ou um segundo JSON, eram aceitos. Ver [[licoes/2026-12-json-decoder-nao-le-o-corpo-todo]].
- O critério de pedidos ao mesmo tempo foi conferido com `go test -race` à mão: `scripts/verificar.sh` não roda com `-race`.
- CLIENTE rodou sem isolamento (o `cliente` saiu sem parecer).
