# Ponto do CRITICO que fica só em DECISOES não chega ao DEV

**Erro.** Na #39, as duas voltas ao DEV foram quase só pontos que o CRITICO já tinha levantado na arquitetura (ticker da migração, erro cru do goose no log, corpo lido inteiro antes do `Unmarshal`, `NOT lower_inf/upper_inf`, `sql.ErrNoRows` fora do 503).

**Causa.** Os pontos ficaram em `docs/DECISOES.md`, como "levar às issues", mas o "Contexto para o agente" da issue não citava esse trecho, e os critérios de aceite não os traziam. O DEV lê só o que a issue indica.

**Como evitar.**
- Ao criar as issues, cada ponto do CRITICO vira critério de aceite (com o jeito de conferir) da issue em que cai.
- Ao passar uma issue já criada, confira se algum ponto pendente cabe nela e diga ao DEV no pedido.
