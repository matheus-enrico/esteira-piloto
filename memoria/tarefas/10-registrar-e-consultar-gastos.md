# 10 — Registrar gastos e consultar a lista com o total

- Feito: tabela `gastos`, `GET` e `POST /api/gastos`, e tela inicial com formulário, lista, total e avisos de erro.
- O dono pediu registrar e consultar numa issue só: separadas, a lista ficaria sempre vazia e não daria para experimentar.
- Decisão do dono: `valor` e `total` são números em reais na API e centavos inteiros no banco; a tela aceita vírgula ou ponto nos centavos, sem separador de milhar.
- Limite do valor: menor que R$ 10 trilhões, porque acima disso o número em reais no JSON pode perder centavos.
- A descrição conta 200 caracteres do mesmo jeito no código e no banco (emoji vale um); só espaços conta como vazia.
- A data vai do banco à tela como texto, para não mudar de dia por fuso.
- Nada voltou para o DEV. O CLIENTE rodou sem isolamento, porque o comando `cliente` estava sem login.
- Sugestão do SEC que ficou de fora: limitar o tamanho do corpo do `POST`.
