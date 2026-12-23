# #55 — O que nunca pode acontecer, com a prova de cada regra

**Feito.** `nunca.txt` tem 23 regras, cada uma com o teste, a restrição do banco ou o roteiro que a garante (`scripts/promessas.sh tudo` confere que existem). Entraram 10 testes em `internal/rotas`, 8 deles sorteados com `crypto/rand`, e o `desempenho.json`. O produto não mudou.

**Lacunas que a suíte tinha:** os `CHECK`s de horário, grade e duração, a barreira de migração em listar e cancelar, o corte de conexão em livres e o banco travado fora do `POST` podiam quebrar sem nenhum teste falhar.

**Testes em paralelo:** no máximo 6 bancos por vez em cada pacote, e um só por teste paralelo; o que mede tempo ou lê o log fica em fila ([[go-banco]]).

**Voltas ao DEV: 0.** QA (tirou a proteção das 23 regras), REVIEW e SEC aprovaram na 1ª passada, com o programa principal; TRIAGEM não apontou nada. O CLIENTE não foi chamado: nada muda para quem usa de fora.
