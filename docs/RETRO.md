# Retro da versao-1

Sete issues, 3 voltas ao DEV (duas na #39, uma na #44), nenhuma issue parada. Na entrega, nada virou issue.

## O que se repetiu
- **Um ponto já escrito que não chegou a quem devia** (#39, #44; as 3 voltas). Na #39, quase tudo o que voltou já tinha sido apontado pelo CRITICO, mas estava só em `docs/DECISOES.md`. Na #44, o REVIEW mostrou `sala: null` dando 404 como sugestão, e o CLIENTE reprovou pelo mesmo ponto.
- **Revisor sem resposta ou sem ambiente** (#39, #40, #41). Cópia sem `go`, cópia apagada de dentro, modelo principal calado. Custou passadas repetidas, não voltas. Desde a #42, com a cópia refeita a cada pedido, REVIEW e SEC responderam com o programa principal.
- **CLIENTE sem parecer** (#41 sem cota, #42 com código 4). Foi com o reserva, sem isolamento, e na #41 derrubou o banco. Desde a #43, funcionou isolado.
- **Requisito descoberto só na entrega** (#55). `nunca.txt` não existia quando a arquitetura foi feita, e as provas viraram uma issue a mais.

## Trava proposta
Todas mexem na esteira: quem decide é o dono.
- **Sugestão contra critério:** no formato de resposta de REVIEW e SEC, cada sugestão diz o critério do SPEC que toca, ou "nenhum". Um script devolve a resposta que não disser.
- **`nunca.txt` cedo:** `scripts/versao.sh juntar` recusa o PR da arquitetura sem `nunca.txt`, em vez de só o `entregar`.
- **Mutações da versão inteira:** na entrega, `scripts/mutacoes.sh` parou por tempo depois de 14 estragos, de até 40 (240 s). Rodar vários ao mesmo tempo, cada um com o seu banco, cobriria a amostra toda.

## O que apagar
- `licoes/2026-12-copia-feita-pelo-maestro.md`: apagada. `scripts/copia.sh` já se recusa a rodar de dentro da cópia, e a esteira a refaz a cada pedido.
- `licoes/2026-12-pontos-do-critico-na-issue.md`: pode sair na próxima versão, se a regra que já está em `papeis/skills/to-tickets.md` bastar.
