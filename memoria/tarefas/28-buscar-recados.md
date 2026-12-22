# #28 Buscar recados por uma palavra

- `GET /recados?busca=<texto>` devolve só os recados que contêm o texto, na ordem da lista (o mais novo primeiro).
- `Servico.Buscar` em `negocio/recado.go` filtra o resultado de `Listar` com `strings.Contains` sobre `strings.ToLower`: maiúsculas não contam, acentos contam. A interface `Recados` e a pasta `dados/` não mudaram.
- A rota só busca quando o parâmetro `busca` está presente (`Query().Has`); `?busca=` vazio devolve a lista inteira.
- Testes em `rotas/busca_test.go`, separados de `recados_test.go`, que já era grande. QA juntou casos de borda: emoji, caracteres de regex e SQL, buscas junto com gravações.
- Nenhuma volta ao DEV. CLIENTE rodou isolado e aprovou.
- CLIENTE notou, fora da issue: rota ou método inexistente responde 404/405 em texto, não em JSON no campo `erro`.
