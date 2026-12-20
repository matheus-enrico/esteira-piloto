# Arquitetura

O projeto é feito de partes, listadas em `partes.json`: uma pasta, uma linguagem e uma porta para cada. Como cada parte se organiza por dentro está em `memoria/<linguagem>.md`.

- Uma parte só conversa com outra pela rede, no endereço que vem em `URL_<PASTA>` (a pasta `api` vira `URL_API`). Nunca importa código da outra.
- O formato da conversa entre as partes é o da seção 6 do SPEC. Mudou lá, mudam os dois lados na mesma issue.
- Um navegador fala só com a parte que tem a tela, e ela fala com as outras.
