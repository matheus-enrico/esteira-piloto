# SPEC: esteira-piloto

Situação: aprovado em 2026-12-20

## 1. Objetivo
O site permite que uma pessoa registre gastos pessoais e consulte a lista com o total acumulado. Os dados ficam em um banco no servidor, e o site é usado no próprio computador, sem conta ou login.

Pronto quando (o que dá para ver de fora, com a aplicação rodando, sem olhar código nem teste):
- [ ] A pessoa registra um gasto com valor e descrição e o vê no topo da lista, com a data de hoje.
- [ ] A pessoa vê todos os gastos do mais novo para o mais antigo e o total geral, inclusive depois de fechar e abrir o site de novo.
- [ ] Sem gastos, a tela informa “Nenhum gasto registrado” e mostra `R$ 0,00`.

## 2. Fora do escopo
- Login, contas de usuário e uso compartilhado.
- Editar ou apagar gastos.
- Escolher uma data diferente de hoje.
- Filtrar ou agrupar gastos por período.
- Aplicativo para celular ou acesso pela internet.

## 3. Stack
- `web` — Next.js na porta 3000. Uma única parte serve a tela e as rotas do servidor, o que mantém pequeno um site pessoal com um único fluxo.
- PostgreSQL — armazenamento persistente dos gastos, associado à parte `web`.

## 4. Funcionalidades

### 4.1 Registrar gasto
A pessoa informa o valor em reais e uma descrição. A data do gasto é preenchida automaticamente com a data atual do servidor. Após salvar, o gasto aparece no início da lista e o total é atualizado.

Critérios de aceite:
- [ ] Enviar valor positivo com até duas casas decimais e descrição com até 200 caracteres cria um gasto e devolve o gasto salvo com valor, descrição e data de hoje.
- [ ] Enviar valor ausente, inválido, zero, negativo ou com mais de duas casas decimais não cria gasto e informa que o valor deve ser positivo e ter no máximo duas casas decimais.
- [ ] Enviar descrição vazia ou acima de 200 caracteres não cria gasto e informa o problema no campo descrição.
- [ ] Se o banco não estiver disponível, o gasto não é confirmado como salvo; a tela informa que não foi possível registrar e permite tentar de novo.

### 4.2 Consultar gastos e total
A tela mostra todos os gastos, do mais recente para o mais antigo, e o total geral. O valor e o total aparecem em reais com duas casas decimais.

Critérios de aceite:
- [ ] Consultar gastos retorna os itens ordenados do mais recente para o mais antigo e a soma de seus valores.
- [ ] Gastos registrados no mesmo dia aparecem do mais recentemente salvo para o mais antigo.
- [ ] Sem gastos, a tela mostra “Nenhum gasto registrado” e total `R$ 0,00`.
- [ ] Se a consulta ao banco falhar, a tela informa que não foi possível carregar os gastos.

## 5. Integrações
Não há serviços externos. A parte `web` usa o PostgreSQL configurado para o ambiente. Falhas ao gravar ou consultar são apresentadas como erros compreensíveis na tela, sem exibir detalhes internos do banco.

## 6. Dados e endpoints
Entidade `Gasto`:
- `id`: identificador gerado pelo servidor.
- `valor`: valor monetário em centavos inteiros, positivo.
- `descricao`: texto obrigatório com até 200 caracteres.
- `data`: data local do servidor em que o gasto foi registrado; não é enviada nem escolhida pela pessoa.
- `criado_em`: instante de gravação usado para ordenar gastos do mesmo dia.

Rotas:
- `GET /api/gastos`: retorna `{ gastos, total }`. Cada item contém `id`, `valor` em reais, `descricao` e `data`; ordena por `criado_em` decrescente. `total` é a soma em reais. Em falha de banco, retorna erro HTTP 503 com mensagem genérica.
- `POST /api/gastos`: recebe `{ valor, descricao }`, valida os campos e define `data` e `criado_em` no servidor. Em sucesso retorna HTTP 201 com o gasto criado. Entrada inválida retorna HTTP 400 com o campo e a correção esperada; falha de banco retorna HTTP 503.

## 7. Segurança
- Não há autenticação: o uso previsto é por uma pessoa no próprio computador.
- Não armazenar senha nem dado pessoal; a descrição é texto livre e deve ser escapada ao exibir para impedir que seja interpretada como conteúdo ativo.
- A conexão do banco vem de variável de ambiente, nunca do código.
- Erros apresentados à pessoa não incluem consulta, endereço ou credenciais do banco.

## 8. Qualidade
- Cobertura mínima padrão da esteira: 80% das linhas na parte `web`.
- A validação deve cobrir valor e descrição, inclusive entradas inválidas.
- A pessoa deve conseguir concluir o registro e consultar a lista pela tela do site.
- A aplicação e o PostgreSQL devem continuar mostrando os gastos já registrados após reiniciar a aplicação.

## 9. Perguntas em aberto
Nenhuma.
