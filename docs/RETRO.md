# Retro — versao-1

## O que se repetiu
- **Comportamento padrão da biblioteca do Go na borda do HTTP.** O `json.Decoder` aceitava lixo depois do JSON (#27, 1 volta) e o `ServeMux` devolve 307 com o mesmo "padrão vazio" do 404/405 (#32, 1 das 2 voltas). Os dois só apareceram no QA, com casos de borda. Já viraram lições em `memoria/licoes/`.
- **Pedidos ao mesmo tempo conferidos à mão.** `go test -race` rodado à mão em #27 e #33, porque `scripts/verificar.sh` não usa `-race`. O porteiro não garante o critério da seção 8.
- **Critério que agente não consegue cumprir.** #29 pede uma linha escrita por `scripts/aplicacao.sh`. Parou antes de começar e o REVIEW reprovou a entrega por ela nas duas rodadas.
- **Problema achado só na entrega.** Na primeira rodada, CLIENTE (erros 404/405 em texto) e SEC (mural sem limite) viraram #32 e #33. Na segunda rodada, nada novo.
- **CLIENTE sem isolamento** uma vez (#27): o `cliente` saiu sem parecer. Nas outras vezes, rodou isolado.

## Trava proposta
- `scripts/verificar.sh` rodar os testes do go com `-race` (proposta: quem decide é o dono, no kit da esteira).
- Na etapa SPEC, conferir se cada critério pode ser cumprido sem mexer em `scripts/`, `.github/` ou `papeis/` (proposta para `papeis/SPEC.md`, decide o dono).
- Na etapa SPEC, perguntar de saída o que responder a rota e método inexistentes, e se há limite de dados guardados: as duas dúvidas viraram issue só na entrega.
- Nada que caiba no próprio projeto como teste: os casos das duas lições já estão nos testes da api.

## O que apagar
- Nada. As duas lições foram usadas e nenhuma trava automática as cobre.
