# A cópia de revisão é feita pelo MAESTRO, não por quem revisa

**Erro (#40):** o MAESTRO mandou REVIEW e SEC rodarem `scripts/copia.sh` primeiro. Os dois já estavam dentro de `~/revisao/<NOME>`, uma cópia antiga com o `.git` só de leitura. O script apagou a árvore e o `PEDIDO.md`. O REVIEW não conseguiu ler a issue nem rodar a suíte (`go: command not found`), e reprovou sem defeito nenhum.

**Causa:** `copia.sh` rodado de dentro da própria cópia, e não do projeto.

**Como evitar:** antes de pedir a revisão, faça o commit, rode você mesmo `scripts/copia.sh REVIEW` (e `SEC`) na pasta do projeto e passe o caminho no pedido: "a cópia está em ~/revisao/REVIEW, com a issue em PEDIDO.md; não rode copia.sh". Revisão sem a suíte rodada não vale: refaça a cópia e repita, com o reserva.

**Depois (#42):** a esteira passou a refazer a cópia a cada pedido, e REVIEW e SEC já começam nela. Basta não mandar rodar `scripts/copia.sh` (regra do `papeis/MAESTRO.md`).
