#!/usr/bin/env bash
# Testa os testes: estraga de propósito, uma por vez, as linhas de código que a mudança trouxe, e confere se algum
# teste percebe. Cobertura só diz que a linha rodou. Aqui, se ninguém reclama, a linha não está testada.
# Uso: scripts/mutacoes.sh     rode com tudo no commit. Trabalha numa cópia: não toca nos arquivos do projeto.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1

MINIMO=80    # de cada 100 estragos, quantos os testes têm de pegar. Não é 100: alguns não mudam nada de fato
MAXIMO=40    # por parte. Mudança grande vai por amostra, sempre a mesma para o mesmo código
TEMPO=${MUTACOES_TEMPO:-240} # segundos por parte

[ -z "$(git status --porcelain --untracked-files=no)" ] || { echo "Há mudança sem commit."; exit 1; }
base=$(git merge-base "${BASE_REF:-$(base_da_mudanca)}" HEAD) || exit 1
# O mesmo código que já passou não roda de novo aqui: o QA testa, e o MAESTRO aproveita. O porteiro sempre roda.
chave="$(git rev-parse "HEAD^{tree}" "$base^{tree}" | xargs) $(cksum < "${BASH_SOURCE[0]}")" guardado=$(git rev-parse --git-path esteira-mutacoes) resumo=
if [ -z "${CI:-}" ] && [ "$(head -1 "$guardado" 2>/dev/null)" = "$chave" ]; then
  tail -n +2 "$guardado"; echo "Mutações ok, no mesmo código de antes: não rodei de novo."; exit 0
fi
copia=$(mktemp -d)
trap 'git worktree remove --force "$copia/p" >/dev/null 2>&1; rm -rf "$copia"' EXIT
git worktree add -q --detach "$copia/p" HEAD || exit 1

estragos='
import hashlib, re, subprocess, sys
base, maximo, arquivos = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
TROCAS = [  # (o que procurar, pelo que trocar), sempre fora de texto entre aspas
    (r"(?<=\s)>=(?=\s)", ">"), (r"(?<=\s)<=(?=\s)", "<"), (r"(?<=\s)>(?=\s)", ">="), (r"(?<=\s)<(?=\s)", "<="),
    (r"(?<=\s)===?(?=\s)", "!="), (r"(?<=\s)!==?(?=\s)", "=="), (r"&&", "||"), (r"\|\|", "&&"),
    (r"(?<=\s)and(?=\s)", "or"), (r"(?<=\s)or(?=\s)", "and"), (r"\btrue\b", "false"), (r"\bfalse\b", "true"),
    (r"\bTrue\b", "False"), (r"\bFalse\b", "True"), (r"(?<=[\w)\]] )\+(?= [\w(])", "-"), (r"(?<=[\w)\]] )-(?= [\w(])", "+"),
    (r"(?<![\w.])[1-9]\d*(?![\w.])", lambda m: str(int(m.group()) + 1)),
]
CHAMADA = re.compile(r"^\s*(await )?[A-Za-z_][\w.]*\(.*\);?\s*$")
FORA = re.compile(r"^\s*(//|#|\*|/\*|import\b|from\b|using\b|package\b|require\b|@|\[|}|$)")
def esconde(linha):
    return re.sub(r"\"(\\.|[^\"\\])*\"|\x27(\\.|[^\x27\\])*\x27|`[^`]*`", lambda m: "\0" * len(m.group()), linha)
achados = []
for arquivo in arquivos:
    diff = subprocess.run(["git", "diff", "-U0", "--no-color", base + "...HEAD", "--", arquivo], capture_output=True, text=True).stdout
    linhas = open(arquivo, encoding="utf-8").read().split("\n")
    for inicio, quantas in re.findall(r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", diff, re.M):
        for n in range(int(inicio), int(inicio) + int(quantas or 1)):
            linha = linhas[n - 1]
            if FORA.match(linha) or "\t" in linha.strip(): continue
            visivel = re.split(r"\s(?://|#)", esconde(linha))[0]
            for padrao, novo in TROCAS:
                m = re.search(padrao, visivel)
                if m:
                    troca = novo(m) if callable(novo) else novo
                    achados.append((arquivo, n, linha[:m.start()] + troca + linha[m.end():]))
            if CHAMADA.match(linha) and not re.match(r"\s*(return|super|throw|raise|panic)\b|.*\b(s?log|logger|LOG|console|Rails\.logger|_logger)\.", linha):
                achados.append((arquivo, n, re.match(r"\s*", linha).group() + "\0"))
achados.sort(key=lambda a: hashlib.sha256(repr(a).encode()).hexdigest())
for arquivo, n, nova in achados[:maximo]:
    print(arquivo, n, nova.replace("\0", "") if nova.strip("\0 \t") else "", sep="\t")
'
erros=0
while IFS=$'\t' read -r pasta linguagem _ <&3; do
  # O código inicial de uma parte nova vem pronto da esteira, junto com o SPEC. Conta o que se escreve depois.
  if ! git show "$base:partes.json" 2>/dev/null | jq -e --arg p "$pasta" 'any(.[]; .pasta == $p)' > /dev/null; then echo "$pasta: parte nova, só com o código inicial."; continue; fi
  # O arquivo que só liga a aplicação fica de fora: quem o confere é scripts/produto.sh.
  mapfile -t arquivos < <(comm -12 <(fontes "$pasta" "$linguagem" | grep -vE '(^|/)(main\.go|\w*Application\.java|vitest\.setup\.\w+)$' | sort) <(git diff --name-only --diff-filter=d "$base...HEAD" | sort))
  [ ${#arquivos[@]} -gt 0 ] || continue
  python3 -I -c "$estragos" "$base" $MAXIMO "${arquivos[@]}" > "$copia/lista" || { echo "$pasta: não consegui montar os estragos."; exit 1; }
  [ -s "$copia/lista" ] || { echo "$pasta: a mudança não tem o que estragar."; continue; }
  cd "$copia/p" || exit 1
  passo "$pasta: baixar dependências" na_parte "$pasta" "$linguagem" preparar < /dev/null || exit 1
  testa() { bancos_vazios teste "$pasta" && com_bancos teste "$pasta" na_parte "$pasta" "$linguagem" migrar && com_bancos teste "$pasta" timeout -k 5 "$1" bash -c 'source "$1/partes.sh"; na_parte "$2" "$3" testar' _ "$ESTEIRA_SCRIPTS" "$pasta" "$linguagem"; }
  inicio=$SECONDS
  passo "$pasta: testes sem estrago" testa 600 < /dev/null || { cd - >/dev/null || exit 1; erros=1; continue; }
  limite=$(((SECONDS - inicio) * 3 + 20)) inicio=$SECONDS
  pegos=0 vivos=0 invalidos=0 sobraram=
  while IFS=$'\t' read -r arquivo linha nova <&4; do
    [ $((SECONDS - inicio)) -lt "$TEMPO" ] || { echo "$pasta: parei por tempo; o resto ficou de fora."; break; }
    velha=$(sed -n "${linha}p" "$arquivo")
    NOVA=$nova awk -v n="$linha" 'NR == n { print ENVIRON["NOVA"]; next } { print }' "$arquivo" > "$copia/novo" && cat "$copia/novo" > "$arquivo"
    if ! na_parte "$pasta" "$linguagem" compila > /dev/null 2>&1 < /dev/null; then invalidos=$((invalidos + 1))
    elif testa "$limite" > /dev/null 2>&1 < /dev/null; then
      vivos=$((vivos + 1))
      sobraram+="  $arquivo:$linha"$'\n'"    era:  $(xargs -0 <<< "$velha" | sed 's/^ *//')"$'\n'"    pôs:  $(sed 's/^[[:space:]]*//' <<< "${nova:-(linha apagada)}")"$'\n'
    else pegos=$((pegos + 1)); fi
    git checkout -q -- "$arquivo"
  done 4< "$copia/lista"
  cd - >/dev/null || exit 1
  validos=$((pegos + vivos))
  [ $validos -gt 0 ] || { echo "$pasta: nenhum estrago compilou."; continue; }
  nota=$((pegos * 100 / validos))
  frase="$pasta: os testes pegaram $pegos de $validos estragos ($nota%), em $((SECONDS - inicio))s."
  [ -z "$sobraram" ] || frase+=$'\n'"Ninguém percebeu:"$'\n'"${sobraram%$'\n'}"
  echo "$frase"; resumo+="$frase"$'\n'
  # Com poucos estragos, um só já derrubaria a nota: um sobrevivente é aceito.
  if [ $nota -lt $MINIMO ] && [ $vivos -gt 1 ]; then
    echo "FALHOU: $pasta: o mínimo é $MINIMO%. Escreva o teste que perceberia cada um."; erros=1
  fi
done 3< <(partes)
[ $erros -ne 0 ] || { printf '%s\n%s' "$chave" "$resumo" > "$guardado"; echo "Mutações ok."; }
exit $erros
