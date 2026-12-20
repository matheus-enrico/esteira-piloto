# SPEC: esteira-piloto

Situação: aprovado em 2026-12-20

## 1. Objetivo
Um app pessoal para iPhone e Mac para registrar gastos e consultar quanto foi gasto. Os dados ficam no próprio aparelho e continuam disponíveis depois que o app é fechado e aberto novamente.

Pronto quando (o que dá para ver de fora, com a aplicação rodando, sem olhar código nem teste):
- [ ] A pessoa registra gastos no iPhone e no Mac, fecha e abre o app, e encontra os registros e o total mantidos naquele aparelho.
- [ ] A pessoa confere os gastos em ordem do registro mais recente para o mais antigo e o total de todos os gastos salvos naquele aparelho.

## 2. Fora do escopo
- Login ou contas.
- Acesso à internet ou a serviços externos.
- Sincronização ou compartilhamento de gastos entre aparelhos.
- Editar ou apagar gastos.
- Escolher uma data diferente de hoje ou consultar períodos separados.

## 3. Stack
- `app`: aplicativo Apple em Swift para iPhone e Mac. Uma única parte atende as duas plataformas e mantém o funcionamento local, sem servidor.

## 4. Funcionalidades

### 4.1 Registrar gasto
A pessoa informa o valor em reais e uma descrição. O app atribui a data de hoje e guarda o registro no próprio aparelho. Cada registro é permanente pela interface: não há edição nem exclusão.

Critérios de aceite:
- [ ] Informar um valor maior que zero com até duas casas decimais e uma descrição não vazia cria o gasto com valor em reais e data de hoje; ele aparece na lista e atualiza o total.
- [ ] Informar zero, valor negativo, formato inválido ou mais de duas casas decimais não cria gasto; o app informa que o valor deve ser maior que zero e ter no máximo duas casas decimais.
- [ ] Enviar descrição vazia ou só com espaços não cria gasto; o app informa que a descrição é obrigatória.
- [ ] Fechar e abrir o app mantém os gastos registrados no mesmo aparelho.

### 4.2 Consultar gastos e total
A tela principal mostra todos os gastos salvos no aparelho, do registro mais recente ao mais antigo, e a soma de seus valores.

Critérios de aceite:
- [ ] Com gastos salvos, abrir a tela principal mostra cada valor, descrição e data, e o total corresponde à soma de todos eles.
- [ ] Quando mais de um gasto tiver a data de hoje, o que foi registrado por último aparece primeiro.
- [ ] Sem gastos salvos, a tela principal mostra uma lista vazia e total de R$ 0,00.

## 5. Integrações
Nenhuma. O app não depende de rede nem de serviços externos.

## 6. Dados e endpoints
Não há API nem endpoints. A entidade `Gasto` contém valor em reais, descrição, data (sempre a data de hoje no momento do registro) e instante de registro, usado para ordenar gastos da mesma data. Os dados são guardados localmente em cada aparelho; listas de aparelhos diferentes não se misturam.

## 7. Segurança
Não há autenticação: o app é de uso pessoal. Os gastos ficam no armazenamento local do aparelho e não são enviados pela rede. O app não coleta nem solicita senha ou outros dados pessoais.

## 8. Qualidade
- Cada critério de aceite deve ter ao menos um teste pela interface do app; cobertura mínima de 80% das linhas.
- Deve funcionar sem conexão à internet.
- Os dados devem permanecer guardados após fechar e reabrir o app no mesmo aparelho.
- O app deve estar disponível para iPhone e Mac.
- Não se exige meta específica de tempo de resposta, volume ou disponibilidade nesta primeira versão.

## 9. Perguntas em aberto
Nenhuma.
