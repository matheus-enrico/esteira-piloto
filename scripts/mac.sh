#!/usr/bin/env bash
# Compila o aplicativo e testa as telas no iPhone (simulador) e no Mac. Só para partes "apple".
# Uso: scripts/mac.sh <pasta>
# Num Mac, faz o trabalho. Na microVM, que é Linux, manda o código para uma máquina do GitHub (ramificação
# mac/..., que some no fim), espera e traz o resultado: de 3 a 8 minutos. O que já passou não vai de novo.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
pasta=${1:?uso: scripts/mac.sh <pasta>}
saida="$PWD/$pasta/.resultado"
MINIMO=80 # % das linhas, somando telas e Nucleo

# ---------- no Mac (bash antigo: nada de mapfile nem ${x,,})
# O macOS não traz o comando timeout: o alarme do perl continua valendo depois do exec.
limite() { perl -e 'alarm shift; exec @ARGV' "$@"; }

xcode() { # xcode <iphone|mac> <ação> <opções...>: guarda tudo em <iphone|mac>.log
  local onde=$1 assinatura=(CODE_SIGNING_ALLOWED=NO)
  shift
  # No Mac o aplicativo precisa de assinatura para rodar fechado na própria caixa; "-" é a local, sem conta.
  if [ "$onde" = mac ]; then assinatura=(CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM=); fi
  (cd "$pasta" && limite 600 xcodebuild "$@" -project App.xcodeproj -scheme App -destination "$(destino "$onde")" \
    -derivedDataPath .resultado/build -enableCodeCoverage YES "${assinatura[@]}") >> "$saida/$onde.log" 2>&1
}
destino() { if [ "$1" = mac ]; then echo "platform=macOS,arch=arm64"; else echo "platform=iOS Simulator,id=$aparelho"; fi; }

monta() { # monta <iphone|mac>
  local inicio=$SECONDS
  if xcode "$1" build-for-testing; then echo "$1: compilou, $((SECONDS - inicio))s"; return 0; fi
  echo "FALHOU: $1: não compilou"
  grep -E '^[^ |].*(error|warning): ' "$saida/$1.log" | grep -v appintentsmetadataprocessor | sed "s#$PWD/##g" | sort -u | head -30
  return 1
}

testa() { # testa <iphone|mac>
  local onde=$1 inicio=$SECONDS saiu=0 anexos
  xcode "$onde" test-without-building -resultBundlePath "$saida/$onde.xcresult" \
    -test-timeouts-enabled YES -default-test-execution-time-allowance 180 -maximum-test-execution-time-allowance 300 || saiu=1
  anexos=$(mktemp -d)
  xcrun xcresulttool export attachments --path "$saida/$onde.xcresult" --output-path "$anexos" >> "$saida/$onde.log" 2>&1
  guarda_fotos "$onde" "$anexos"
  if [ $saiu -eq 0 ]; then echo "$onde: passou nos testes de tela, $((SECONDS - inicio))s"; return 0; fi
  echo "FALHOU: $onde"
  xcrun xcresulttool get test-results summary --path "$saida/$onde.xcresult" 2>/dev/null |
    jq -r '.testFailures[]? | "\(.testIdentifierString // .testName): \(.failureText)"' | head -20
  # O que havia na tela na hora da falha: um agente não tem como ver o aparelho.
  find "$anexos" -name '*.txt' -exec head -c 3000 {} \; | head -60
  [ -d "$saida/$onde.xcresult" ] || tail -5 "$saida/$onde.log"
  return 1
}

guarda_fotos() { # guarda_fotos <iphone|mac> <anexos>: cada foto fica com o nome que o teste escolheu
  local arquivo nome
  mkdir -p "$saida/fotos"
  jq -r '.[].attachments[] | [.exportedFileName, (.suggestedHumanReadableName | sub("_[0-9]+_[0-9A-F-]{36}"; ""))] | @tsv' "$2/manifest.json" 2>/dev/null |
    while IFS=$'\t' read -r arquivo nome; do
      case $nome in *.png | *.jpg | *.jpeg | *.heic) cp "$2/$arquivo" "$saida/fotos/$1 - $nome" ;; esac
    done
}

no_mac() {
  local aparelho nome app total erros=0
  rm -rf "$saida" && mkdir -p "$saida"
  # O iPhone comum mais novo, no sistema mais novo que houver.
  IFS=$'\t' read -r aparelho nome < <(xcrun simctl list devices available -j | jq -r '
    [.devices | to_entries[] | select(.key | contains("iOS")) | (.key | [scan("[0-9]+") | tonumber]) as $v
      | .value[] | select(.name | startswith("iPhone")) | {v: $v, udid, name, n: (.name | capture("^iPhone (?<n>[0-9]+)( Pro)?$").n // "0" | tonumber)}]
    | sort_by(.v, .n, .name) | last // empty | [.udid, .name] | @tsv')
  [ -n "$aparelho" ] || { echo "Não achei simulador de iPhone."; return 1; }
  echo "$(xcodebuild -version | paste -sd' ' -), $nome"
  # O simulador leva alguns minutos para ligar: já começo, enquanto o resto anda.
  (xcrun simctl boot "$aparelho"; limite 900 xcrun simctl bootstatus "$aparelho") > "$saida/simulador.log" 2>&1 &
  monta mac || erros=1
  monta iphone || erros=1
  [ $erros -eq 0 ] || return 1
  testa mac || erros=1
  wait
  testa iphone || erros=1
  [ $erros -eq 0 ] || return 1

  app="$pasta/.resultado/build/Build/Products/Debug/App.app"
  if [[ "$(codesign -d --entitlements - --xml "$app" 2>/dev/null | tr -d ' \n\t')" != *'com.apple.security.app-sandbox</key><true/>'* ]]; then
    echo "FALHOU: no Mac, o aplicativo precisa rodar dentro da própria caixa (App Sandbox)."; erros=1
  fi
  # Uma linha vale como testada se o iPhone ou o Mac passou por ela.
  total=$(for onde in iphone mac; do xcrun xccov view --report --json "$saida/$onde.xcresult"; done |
    jq -s '[.[].targets[] | select(.name | test("xctest$") | not) | .files[]] | group_by(.path)
      | map(max_by(.coveredLines)) | (map(.executableLines) | add // 0) as $t | if $t == 0 then 100 else (map(.coveredLines) | add) * 100 / $t | floor end')
  echo "cobertura com as telas: $total%"
  [ "${total:-0}" -ge $MINIMO ] || { echo "FALHOU: o mínimo é $MINIMO%."; erros=1; }
  # Para experimentar: o aplicativo do simulador e o do Mac.
  (cd "$pasta/.resultado/build/Build/Products" &&
    ditto -c -k --keepParent Debug-iphonesimulator/App.app "$saida/App-iphone.zip" && ditto -c -k --keepParent Debug/App.app "$saida/App-mac.zip") ||
    { echo "FALHOU: não consegui guardar o aplicativo montado."; erros=1; }
  return $erros
}

# ---------- na microVM
no_github() {
  local arvore commit ramo guardado execucao situacao aviso
  # O que está na pasta agora, mesmo sem commit, sem mexer no que o agente está fazendo.
  arvore=$(export GIT_INDEX_FILE; GIT_INDEX_FILE=$(mktemp -u); git read-tree HEAD && git add -A && git write-tree; rm -f "$GIT_INDEX_FILE") || return 1
  guardado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/mac-$(git rev-parse "$arvore:$pasta")"
  if [ -f "$guardado" ]; then cat "$guardado"; echo "(resultado de antes: nada mudou em $pasta)"; return 0; fi
  commit=$(git commit-tree "$arvore" -p HEAD -m "Prova no Mac") || return 1
  ramo=mac/$(git rev-parse --short "$commit")
  aviso=$(git push -q origin "$commit:refs/heads/$ramo" 2>&1) || { echo "Não consegui enviar o código para o GitHub: $aviso"; return 1; }
  for _ in $(seq 1 30); do
    execucao=$(gh run list --workflow mac.yml --commit "$commit" --json databaseId -q '.[0].databaseId // empty' 2>/dev/null)
    [ -z "$execucao" ] || break
    sleep 4
  done
  [ -n "$execucao" ] || { echo "A máquina do GitHub não começou. Veja em Actions, no repositório."; git push -q origin ":$ramo"; return 1; }
  while :; do
    situacao=$(gh run view "$execucao" --json status,conclusion -q '"\(.status) \(.conclusion)"' 2>/dev/null)
    case $situacao in completed*) break ;; esac
    sleep 10
  done
  rm -rf "$saida"
  gh run download "$execucao" -n telas -D "$saida" >/dev/null 2>&1
  git push -q origin ":$ramo"
  [ ! -f "$saida/resumo.txt" ] || cat "$saida/resumo.txt"
  if [ "$situacao" = "completed success" ]; then
    mkdir -p "$(dirname "$guardado")" && cp "$saida/resumo.txt" "$guardado"
    echo "fotos das telas em $pasta/.resultado/fotos"
    return 0
  fi
  [ -f "$saida/resumo.txt" ] || { echo "A máquina do GitHub falhou antes dos testes:"; gh run view "$execucao" --log-failed 2>/dev/null | tail -20; }
  return 1
}

if [ "$(uname)" = Darwin ]; then
  no_mac 2>&1 | tee "$pasta.resumo"
  saiu=${PIPESTATUS[0]}
  mkdir -p "$saida" && mv "$pasta.resumo" "$saida/resumo.txt"
  exit "$saiu"
fi
no_github
