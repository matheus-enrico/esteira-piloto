# Arquitetura

O desenho deste projeto está em `docs/ARQUITETURA.md`. Aqui ficam as regras que valem para todos.

O projeto é feito de partes, listadas em `partes.json`: uma pasta, uma linguagem e uma porta para cada. Como cada parte se organiza por dentro está em `memoria/<linguagem>.md`.

- Uma parte só conversa com outra pela rede, no endereço que vem em `URL_<PASTA>` (a pasta `api` vira `URL_API`). Nunca importa código da outra.
- O formato da conversa entre as partes é o da seção 6 do SPEC. Mudou lá, mudam os dois lados na mesma issue.
- Quem chama outra parte prova que as duas se entendem com um teste de contrato. Sem ele, `scripts/verificar.sh` falha. Como escrever está em `memoria/<linguagem>.md`.
- A outra parte pode estar fora do ar ou demorar: toda chamada tem tempo limite, e quem chama responde com um erro claro.
- Um navegador fala só com a parte que tem a tela, e ela fala com as outras.
