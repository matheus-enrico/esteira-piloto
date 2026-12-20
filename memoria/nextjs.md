# Next.js (TypeScript)

## Comandos
Todos pela raiz do projeto, com `scripts/rodar.sh <pasta>` na frente, que já liga o banco e o ambiente.

- Um teste só: `npx vitest run caminho/do/arquivo.test.tsx -t "nome do teste"`
- Dependência nova: `npm install <pacote>`. Pacote com menos de 7 dias é recusado de propósito.

Esta versão do Next.js pode ser mais nova do que você conhece. Na dúvida, leia o guia em `node_modules/next/dist/docs/`.

## Onde fica cada coisa
| Pasta | Conteúdo |
|---|---|
| `app/` | páginas e rotas; buscam os dados e montam a tela |
| `components/` | pedaços de tela; recebem tudo por propriedade |
| `lib/servidor/` | acesso a banco, a outra parte do projeto ou a serviço externo; só roda no servidor |
| `lib/` | regras de negócio, sem tela |

O ESLint impede `components/` de usar `lib/servidor/`.

## Falar com outra parte do projeto
O endereço chega em `process.env.URL_<PASTA>`, por exemplo `URL_API`. Só o servidor do Next chama esse endereço. O navegador fala apenas com o próprio Next: não é preciso CORS nem expor a API.

## Padrões
- Componente de servidor é o padrão. `"use client"` só onde há interação, no menor pedaço possível.
- Toda tela trata os quatro estados: carregando, vazio, erro e pronto.
- Acessível: botão é `<button>`, campo tem `<label>`, imagem tem `alt`, e tudo funciona pelo teclado e no celular.
- Validação no servidor sempre; no navegador, só para ajudar.

## Testes
- Testing Library: ache pelo que a pessoa vê (`getByRole`, `getByLabelText`) e interaja com `userEvent`.
- Regra de negócio em `lib/` com teste próprio quando tiver muitos casos.
- O caminho inteiro no navegador quem testa é o CLIENTE.
