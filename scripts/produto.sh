#!/usr/bin/env bash
# Usa o produto inteiro de fora, como quem o recebe: sobe tudo, repete os roteiros e mede o desempenho.
# Uso: scripts/produto.sh [nome do roteiro]
#   roteiros/<funcao>.sh   um por função, com a resposta esperada. Recebe URL_<PASTA> de cada parte e falha se algo
#                          sair diferente. A primeira linha diz o que a função faz para a pessoa: juntos, são o mapa do produto.
#   roteiros/_<nome>.sh    peça usada pelos outros, como pegar um token. Não roda sozinho.
#   desempenho.json        os limites da seção 8 do SPEC: [{"nome": "listar recados", "parte": "api", "caminho": "/recados",
#                          "antes": "roteiros/_dados.sh", "contem": "\"texto\"", "simultaneos": 10, "pedidos": 300, "p95_ms": 200}]
#                          Também aceita "metodo" e "corpo". O "antes" prepara os dados, e cada linha que ele escreve
#                          vira um cabeçalho dos pedidos. O "contem" é um texto que toda resposta tem de trazer: uma lista
#                          vazia é rápida, e não prova nada.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
FOLGA=${DESEMPENHO_FOLGA:-1} # o porteiro usa 2: a máquina do GitHub é mais lenta e varia

shopt -s nullglob
roteiros=(roteiros/[!_]*.sh)
[ -z "${1:-}" ] || roteiros=("roteiros/$1.sh")
if [ "$(partes | wc -l)" -eq 0 ]; then echo "O projeto ainda não tem código."; exit 0; fi
if [ ${#roteiros[@]} -eq 0 ] && [ ! -s desempenho.json ]; then echo "Ainda não há roteiros nem limites de desempenho."; exit 0; fi

export DESLOCA=$((20000 + PORTAS_DA_COPIA))
trap '"$ESTEIRA_SCRIPTS/aplicacao.sh" parar' EXIT
"$ESTEIRA_SCRIPTS/aplicacao.sh" subir > /dev/null || exit 1
registra produto "${1:-tudo}"
erros=0
for roteiro in ${roteiros[@]+"${roteiros[@]}"}; do
  [ -f "$roteiro" ] || { echo "Não existe $roteiro."; exit 1; }
  oque=$(sed -nE '2s/^# *//p' "$roteiro")
  [ -n "$oque" ] || { echo "FALHOU: $roteiro: a segunda linha tem de dizer, num comentário, o que a função faz."; erros=1; continue; }
  if grep -q '\bnavegador\b' "$roteiro" && ! command -v navegador > /dev/null; then echo "pulado  $oque (precisa do navegador, que só existe na microVM)"; continue; fi
  saida=$(
    while IFS=$'\t' read -r pasta _ porta; do export "$(variavel "$pasta")=http://localhost:$((porta + DESLOCA))"; done < <(partes)
    NO_PROXY=localhost timeout -k 5 120 bash -euo pipefail "$roteiro" 2>&1 < /dev/null
  ) && certo=sim || certo=
  # Roteiro que passa com tudo fora do ar não confere nada.
  if [ -n "$certo" ] && (
    while IFS=$'\t' read -r pasta _ _; do export "$(variavel "$pasta")=http://localhost:9"; done < <(partes)
    timeout -k 5 60 bash -euo pipefail "$roteiro" > /dev/null 2>&1 < /dev/null
  ); then echo "FALHOU: $oque ($roteiro): passa até com a aplicação fora do ar, então não confere nada."; erros=1; continue; fi
  if [ -n "$certo" ]; then echo "ok      $oque"; else printf 'FALHOU: %s (%s)\n%s\n' "$oque" "$roteiro" "$(tail -15 <<< "$saida")"; erros=1; fi
done

if [ -s desempenho.json ] && [ -z "${1:-}" ]; then
  while IFS=$'\t' read -r parte porta; do export "$(variavel "$parte")=http://localhost:$((porta + DESLOCA))"; done < <(partes | cut -f1,3)
  python3 -I - "$FOLGA" <<'PY' || erros=1
import concurrent.futures as cf, http.client, json, os, statistics, subprocess, sys, time, urllib.parse
folga, ruim = float(sys.argv[1]), False
for m in json.load(open("desempenho.json")):
    url = urllib.parse.urlsplit(os.environ["URL_" + m["parte"].upper().replace("-", "_")])
    cabecalhos = {"Content-Type": "application/json"} if m.get("corpo") is not None else {}
    if m.get("antes"):
        r = subprocess.run(["bash", "-euo", "pipefail", m["antes"]], capture_output=True, text=True, timeout=180)
        if r.returncode: print(f"FALHOU: desempenho: {m['antes']}: {r.stderr[-300:]}"); ruim = True; continue
        cabecalhos.update(l.split(": ", 1) for l in r.stdout.splitlines() if ": " in l)
    contem = m.get("contem")
    if not contem: print(f'FALHOU: {m["nome"]}: falta "contem" em desempenho.json, um texto que toda resposta certa traz'); ruim = True; continue
    corpo = m.get("corpo")
    corpo = json.dumps(corpo).encode() if corpo is not None and not isinstance(corpo, str) else corpo
    quem, total = int(m.get("simultaneos", 1)), int(m.get("pedidos", 200))
    def pessoa(quantos):
        tempos, falhas, c = [], 0, http.client.HTTPConnection(url.hostname, url.port, timeout=30)
        for _ in range(quantos):
            t = time.perf_counter()
            try:
                c.request(m.get("metodo", "GET"), m["caminho"], corpo, cabecalhos); r = c.getresponse(); veio = r.read()
                falhas += r.status >= 400 or contem.encode() not in veio
            except OSError: falhas += 1; c.close()
            tempos.append((time.perf_counter() - t) * 1000)
        return tempos, falhas
    medidas, falhas = [], 0
    for rodada in range(4):  # a primeira só aquece
        with cf.ThreadPoolExecutor(quem) as grupo: partes = list(grupo.map(pessoa, [max(1, total // quem)] * quem))
        tempos = sorted(t for p, _ in partes for t in p)
        if rodada: medidas.append(tempos[min(len(tempos) - 1, int(len(tempos) * .95))]); falhas += sum(f for _, f in partes)
    p95, limite = statistics.median(medidas), m["p95_ms"] * folga
    certo = p95 <= limite and not falhas
    ruim |= not certo
    print(f"{'ok     ' if certo else 'FALHOU:'} {m['nome']}: 95% das respostas em até {p95:.0f} ms, com {quem} ao mesmo tempo (limite {limite:.0f} ms)" + (f", {falhas} respostas com erro ou sem {contem}" if falhas else ""))
sys.exit(ruim)
PY
fi
[ $erros -ne 0 ] || echo "Produto ok."
exit $erros
