# 16: registrar gastos e consultar a lista com o total

- **Feito:** a tela principal registra o gasto (valor e descrição, com a data de hoje) e mostra a lista, do registro mais recente ao mais antigo, com o total. Vale para iPhone e Mac, e tudo fica no aparelho.
- **Valor:** guardado em centavos inteiros e somado em `Decimal`, para não estourar. Valor grande demais é recusado com aviso.
- **Data:** guardada como dia, mês e ano, para não mudar se a pessoa trocar de fuso. A ordem vem do instante de registro.
- **Falhas:** se os dados não abrirem ou não gravarem, a tela avisa e o que foi digitado continua nos campos. A causa vai para o diário do sistema.
- **Voltas para o DEV:** nenhuma. As paradas foram da esteira: a máquina do iPhone travava, e a conferência de acessibilidade reprovava um botão do sistema na Touch Bar.
- **Saiu:** a saudação e a tela de exemplo do modelo, com os testes delas.
