#!/usr/bin/env bash
# As varreduras do porteiro, rodadas antes do PR: o que uma ferramenta acha não precisa gastar
# revisão de IA. Quem decide é o porteiro, que tem a própria cópia destas regras, fora do alcance
# dos agentes. Mudou lá, mude aqui.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1

if [ -n "$(git status --porcelain)" ]; then
  echo "Há mudança sem commit. As varreduras olham só o que está no commit."
  exit 1
fi
base=$(git merge-base origin/main HEAD) || exit 1

# As exceções que o dono abriu no porteiro valem aqui também.
porteiro=.github/workflows/porteiro.yml
excecoes=$(sed -nE "s/^ *EXCECOES: '(.*)'.*/\1/p" "$porteiro")
liberados=$(sed -nE "s/^ *LIBERADOS: '(.*)'.*/\1/p" "$porteiro")
regras_fora=$(grep -oE -- '--exclude-rule[ =][^ ]+' "$porteiro" | tr '\n' ' ')

# Numa cópia limpa: só com o que vai para o PR e sem os arquivos que silenciam os scanners.
copia=$(mktemp -d)
trap 'rm -rf "$copia"' EXIT
git -c advice.detachedHead=false -c init.defaultBranch=main clone -q --shared . "$copia/projeto" && cd "$copia/projeto" || exit 1
find . \( -name .semgrepignore -o -name .gitleaksignore -o -name .gitleaks.toml \) -delete

erros=0

echo "Senhas e chaves (gitleaks)"
tr ' ' '\n' <<< "$liberados" > "$copia/liberados"
gitleaks git --redact --verbose --no-banner --no-color --log-level error --ignore-gitleaks-allow \
  --gitleaks-ignore-path "$copia/liberados" --log-opts="$base..HEAD" . || erros=1

echo "Código perigoso (Semgrep)"
# shellcheck disable=SC2086 # são opções separadas por espaço
semgrep scan --error --quiet --metrics=off --disable-nosem --no-git-ignore $regras_fora \
  --config p/java --config p/security-audit --config p/owasp-top-ten . || erros=1

echo "Dependências vulneráveis (OSV-Scanner)"
./mvnw -B -ntp -q org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json -DoutputName=bom || erros=1
saida=0
osv-scanner scan source --lockfile target/bom.json --all-packages --format json > osv.json 2> osv.log || saida=$?
if [ "$saida" -gt 1 ] || [ "$(jq '[.results[]?.packages[]?] | length' osv.json)" -eq 0 ]; then
  echo "O scanner não conseguiu ler as dependências."
  tail -3 osv.log
  erros=1
else
  # Gravidade 7 ou mais, ou sem nota, bloqueia. Abaixo disso, só avisa.
  jq -r --arg excecoes "$excecoes" '
    .results[].packages[] | .package as $p | .groups[]?
    | select(any(.ids[], .aliases[]?; IN($excecoes | split(" ")[])) | not)
    | ((.max_severity // "") | if . == "" then 10 else tonumber end) as $nota
    | "\(if $nota >= 7 then "BLOQUEIA" else "aviso" end) \($p.name) \($p.version): \(.ids[0]), gravidade \(.max_severity // "sem nota")"
  ' osv.json | sort -u > achados.txt
  cat achados.txt
  ! grep -q '^BLOQUEIA' achados.txt || erros=1
fi

echo
[ $erros -eq 0 ] && echo "Varreduras ok." || echo "Varreduras com problema: devolva ao DEV."
exit $erros
