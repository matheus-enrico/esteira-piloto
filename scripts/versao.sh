#!/usr/bin/env bash
# A versão em preparação: a branch versao-<N>, onde as tarefas se juntam até a entrega. Quem usa é o MAESTRO.
#   scripts/versao.sh abrir         acha a versão em andamento, ou cria a próxima, e a marca como base das revisões
#   scripts/versao.sh atualizar     traz para uma branch o que o dono mudou na ensaio-rigor, para virar PR na versão
#   scripts/versao.sh juntar <PR> [issue]   espera o porteiro, faz o merge do PR na versão e fecha a issue
#   scripts/versao.sh entregar      monta a branch entrega-<N>, a versão com a ensaio-rigor dentro, para o PR final
# Na ensaio-rigor, só o dono faz merge. "esteira/base" é aquilo com que QA, REVIEW, SEC e as conferências comparam.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
morre() { echo "versao: $*" >&2; exit 1; }
base() { git symbolic-ref refs/esteira/base "refs/remotes/origin/$1"; }
limpo() { [ -z "$(git status --porcelain)" ] || morre "há mudança sem commit"; }

git fetch -q --prune origin
n=$(git for-each-ref --format='%(refname:lstrip=3)' 'refs/remotes/origin/versao-*' | sed -nE 's/^versao-([0-9]+)$/\1/p' | sort -n | tail -1)
versao=versao-$n
em_andamento() { [ -n "$n" ] || morre "não há versão em andamento: scripts/versao.sh abrir"; }
# A ensaio-rigor tem algo que falta na versão?
novidade() { [ "$(git merge-tree --write-tree "origin/$versao" origin/ensaio-rigor 2>/dev/null | head -1)" != "$(git rev-parse "origin/$versao^{tree}")" ]; }
# traz <branch>: junta com a branch atual. No que é da esteira, que só o dono muda, o conflito se resolve pela ensaio-rigor.
traz() {
  local arquivo
  ! git merge -q --no-edit "$1" || return 0
  while IFS= read -r arquivo; do git checkout -q origin/ensaio-rigor -- "$arquivo" 2>/dev/null || git rm -qf -- "$arquivo"; done \
    < <(git diff --name-only --diff-filter=U -- scripts papeis .github AGENTS.md CLAUDE.md .gitattributes)
  [ -z "$(git diff --name-only --diff-filter=U)" ] && git commit -q --no-edit
}

case ${1:-} in
  abrir)
    if [ -z "$n" ] || [ -n "$(gh pr list --head "entrega-$n" --base ensaio-rigor --state merged --json number -q '.[].number')" ]; then
      versao=versao-$((${n:-0} + 1))
      git push -q origin "origin/ensaio-rigor:refs/heads/$versao"
      git fetch -q origin
      echo "Criada a $versao, a partir da ensaio-rigor."
    else
      echo "Em andamento: $versao."
      ! novidade || echo "A ensaio-rigor tem mudança do dono que falta aqui: scripts/versao.sh atualizar"
    fi
    base "$versao"
    ;;
  atualizar)
    em_andamento; limpo
    novidade || { echo "A $versao já tem tudo da ensaio-rigor."; exit 0; }
    ramo=atualiza-$versao-$(git rev-parse --short origin/ensaio-rigor)
    git checkout -q -B "$ramo" "origin/$versao"
    traz origin/ensaio-rigor || morre "resolva o conflito, faça o commit, git push -u origin $ramo e abra o PR para a $versao"
    git push -q -u origin "$ramo"
    gh pr create --base "$versao" --head "$ramo" --title "Traz a ensaio-rigor para a $versao" --body "O que o dono mudou na ensaio-rigor depois que esta versão começou."
    ;;
  juntar)
    em_andamento
    pr=${2:?uso: scripts/versao.sh juntar <número do PR> [número da issue]}
    dados=$(gh pr view "$pr" --json baseRefName,headRefOid,isCrossRepository)
    [ "$(jq -r .baseRefName <<< "$dados")" = "$versao" ] || morre "o PR $pr não é para a $versao. Na ensaio-rigor, quem faz merge é o dono."
    [ "$(jq -r .isCrossRepository <<< "$dados")" = false ] || morre "o PR $pr veio de fora do repositório. Avise o dono."
    # Logo depois do push, o GitHub ainda não sabe que há conferências a esperar.
    for _ in {1..24}; do [ -z "$(gh pr checks "$pr" --json name -q '.[].name' 2>/dev/null)" ] || break; sleep 5; done
    gh pr checks "$pr" --watch --interval 15 > /dev/null || { gh pr checks "$pr" || true; morre "o porteiro não está verde. O motivo: gh run view --log-failed"; }
    gh pr merge "$pr" --squash --delete-branch --match-head-commit "$(jq -r .headRefOid <<< "$dados")"
    [ "$(gh pr view "$pr" --json state -q .state)" = MERGED ] || morre "o GitHub não fez o merge"
    git fetch -q --prune origin
    git checkout -q --detach "origin/$versao"
    [ -z "${3:-}" ] || gh issue close "$3" --comment "Entregue na $versao, no PR #$pr."
    echo "O PR $pr entrou na $versao."
    ;;
  entregar)
    em_andamento; limpo
    ramo=entrega-$n
    if [ "$(git branch --show-current)" = "$ramo" ]; then : # volta depois de resolver um conflito
    elif git rev-parse -q --verify "origin/$ramo" >/dev/null; then git checkout -q -B "$ramo" "origin/$ramo"; else git checkout -q -B "$ramo" "origin/$versao"; fi
    for origem in "origin/$versao" origin/ensaio-rigor; do
      traz "$origem" || morre "resolva o conflito com $origem, faça o commit e rode de novo"
    done
    [ -s nunca.txt ] || morre "falta nunca.txt: o ARQUITETO escreve o que nunca pode acontecer e a prova de cada regra (papeis/ARQUITETO.md), numa issue da $versao. Se não há nenhuma, uma linha começando com # diz por quê"
    scripts/promessas.sh tudo || morre "regra de nunca.txt sem conferência: vira issue da $versao antes da entrega"
    git push -q -u origin "$ramo"
    base ensaio-rigor
    echo "Pronta a $ramo, com a $versao e a ensaio-rigor. As revisões agora comparam com a ensaio-rigor."
    ;;
  *) echo "Uso: scripts/versao.sh abrir | atualizar | juntar <PR> [issue] | entregar" >&2; exit 1 ;;
esac
