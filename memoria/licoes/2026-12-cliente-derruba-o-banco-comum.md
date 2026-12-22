# CLIENTE sem isolamento pode derrubar o banco de todos

**Erro (#41):** o CLIENTE, recrutado com o reserva porque o `cliente` ficou sem cota, testou a queda do banco com `docker stop` e `docker start` no `esteira-postgres`. Os dados desse container ficam só na memória: o banco da aplicação sumiu, e todo pedido passou a dar 500 até o ambiente ser refeito.

**Causa:** sem o isolamento do comando `cliente`, o CLIENTE tem o mesmo Docker que a esteira. O pedido não dizia o que ele não podia tocar.

**Como evitar:** quando recrutar o CLIENTE com o reserva, diga no pedido: "não pare, pause nem reinicie containers; queda do banco já tem teste". Se ele mexer mesmo assim, desconsidere o que viu depois disso e rode `scripts/verificar.sh` antes de seguir, para o ambiente se refazer.
