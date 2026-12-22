# #32 Erros de rota e de método em JSON

- `rotas/erros.go`: `errosEmJSON` envolve o `ServeMux`. Pedido sem rota (`mux.Handler` devolve padrão vazio) passa por `erroDoMux`, que troca só o 404 e o 405 do mux por JSON no campo `erro`. O 405 mantém o `Allow` e a mensagem lista os métodos aceitos.
- `rotas/recados.go`: `texto` que não é texto (número, booleano, lista, objeto, `null`) responde 400 com "texto: deve ser um texto, entre aspas". Ausente ou vazio continua "texto: escreva o recado".
- Voltou ao DEV duas vezes. QA: o envoltório tratava todo padrão vazio como 404/405, mas o 307 do mux para o endereço limpo (`//recados`, `/x/../y`) também chega assim e saía com corpo de erro. Ver [[licoes/2026-12-servemux-padrao-vazio-nao-e-so-erro]].
- REVIEW: `{"texto": null}` respondia "escreva o recado". `*string` não separa ausente de `null`; uma segunda leitura com `json.RawMessage` separa.
- Com chave repetida, `{"texto": null, "texto": "a"}` grava "a": o `null` só é recusado quando vem por último. Nenhum critério pede mais.
- CLIENTE rodou isolado e aprovou, nas duas vezes.
