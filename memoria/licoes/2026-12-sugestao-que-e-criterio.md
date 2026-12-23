# Sugestão de revisor que contradiz um critério de aceite é reprovação

**Erro (#44):** o REVIEW aprovou e listou como sugestão que `{"sala":null}` dava 404 em vez de 422. O MAESTRO tratou como decisão para anotar e mandou ao CLIENTE, que reprovou pelo mesmo ponto: o critério dizia "campos de tipo errado: 422". Gastou uma passada do CLIENTE e uma volta a mais de QA, REVIEW e SEC.

**Causa:** o rótulo "sugestão" do revisor foi aceito sem comparar o ponto com os critérios da issue.

**Como evitar:** antes de seguir para o passo 6, leia cada sugestão contra os critérios de aceite e o SPEC. Se ela mostra um critério não cumprido, devolva ao DEV junto com a rodada, como reprovação com prova.
