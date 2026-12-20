#!/usr/bin/env bash
# Compila o aplicativo e testa as telas no iPhone (simulador) e no Mac. Só para a parte "apple".
#   scripts/mac.sh <pasta>                 na microVM, que é Linux: manda o código para duas máquinas do GitHub
#                                          (ramificação mac/..., que some no fim), espera e traz o resultado
#   scripts/mac.sh <pasta> mac | iphone    o trabalho de cada máquina        .github/workflows/mac.yml
#   scripts/mac.sh <pasta> juntar          soma os dois resultados                      "
# São duas máquinas porque o simulador do iPhone ocupa uma inteira.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
pasta=${1:?uso: scripts/mac.sh <pasta>}
saida="$PWD/$pasta/.resultado"
MINIMO=80 # % das linhas de App/, somando iPhone e Mac. A do Nucleo é medida em scripts/verificar.sh

# O macOS não traz o comando timeout: o alarme do perl continua valendo depois do exec.
limite() { perl -e 'alarm shift; exec @ARGV' "$@"; }

xcode() { # xcode <segundos> <ação> <opções...>: o que ele diz vai para xcode.log
  local prazo=$1
  shift
  local assinatura=(CODE_SIGNING_ALLOWED=NO)
  # No Mac o aplicativo precisa de assinatura para rodar fechado na própria caixa; "-" é a local, sem conta.
  if [ "$alvo" = mac ]; then assinatura=(CODE_SIGN_IDENTITY=- CODE_SIGN_STYLE=Manual DEVELOPMENT_TEAM=); fi
  (cd "$pasta" && limite "$prazo" xcodebuild "$@" -project App.xcodeproj -scheme App -destination "$destino" "${assinatura[@]}") >> "$saida/xcode.log" 2>&1
}

# O iPhone comum mais novo, no sistema mais novo que este Xcode conhece: com um mais novo que ele, trava.
escolhe_iphone() {
  limite 120 xcrun simctl list devices available -j | jq -r --arg sdk "$(xcrun --sdk iphonesimulator --show-sdk-version)" '
    ($sdk | split(".") | map(tonumber)) as $sdk
    | [.devices | to_entries[] | select(.key | contains("iOS")) | (.key | [scan("[0-9]+") | tonumber]) as $v | select($v <= $sdk)
      | .value[] | select(.name | startswith("iPhone")) | {v: $v, udid, name, n: (.name | capture("^iPhone (?<n>[0-9]+)( Pro)?$").n // "0" | tonumber)}]
    | sort_by(.n > 0, .v, .n, .name) | last // empty | [.udid, "\(.name), iOS \(.v | join("."))"] | @tsv'
}

diz() { echo "== $(date +%T) $*" >> "$saida/xcode.log"; } # para saber onde o tempo foi

# Às vezes o simulador trava ao ligar. Desligado e ligado de novo, costuma ir.
liga_simulador() {
  diz "simulador"
  {
    limite 60 xcrun simctl shutdown "$aparelho"
    limite 120 xcrun simctl boot "$aparelho"
    limite 300 xcrun simctl bootstatus "$aparelho" -b || return 1
  } >> "$saida/xcode.log" 2>&1
  sleep 60 # recém-ligado, ele ainda está se arrumando
}

# No Mac rodam todos os testes; no iPhone, que aqui é dez vezes mais lento, só o passeio, com as fotos.
roda_testes() {
  rm -rf "$saida/r.xcresult"
  diz "testes"
  xcode 600 test-without-building -derivedDataPath .resultado/build -enableCodeCoverage YES -resultBundlePath "$saida/r.xcresult" \
    ${aparelho:+-only-testing:TestesDeTela/Passeio} -collect-test-diagnostics never
}

testa() {
  local inicio=$SECONDS saiu=0 anexos="$saida/anexos" arquivo nome aparelho=
  if [ "$alvo" = iphone ]; then
    IFS=$'\t' read -r aparelho nome < <(escolhe_iphone)
    [ -n "$aparelho" ] || { echo "FALHOU: não achei simulador de iPhone"; return 1; }
    destino="platform=iOS Simulator,id=$aparelho"
  else
    nome="macOS $(sw_vers -productVersion)" destino="platform=macOS,arch=arm64"
  fi
  if ! xcode 600 build-for-testing -derivedDataPath .resultado/build -enableCodeCoverage YES; then
    echo "FALHOU: $alvo: não compilou"
    grep -E '^[^ |].*(error|warning): ' "$saida/xcode.log" | grep -v appintentsmetadataprocessor | sed "s#$PWD/##g" | sort -u | head -30 |
      grep . || tail -15 "$saida/xcode.log" # não é erro de código: mostro o que o Xcode disse por último
    return 1
  fi
  if [ -n "$aparelho" ] && ! liga_simulador && ! liga_simulador; then
    echo "FALHOU: iphone: o simulador não ligou. Não é o código: rode de novo."; return 1
  fi
  roda_testes || saiu=$?
  # O simulador às vezes engasga e perde um toque. Nele, o passeio que falhou tem uma segunda chance.
  if [ $saiu -ne 0 ] && [ -n "$aparelho" ]; then saiu=0; roda_testes || saiu=$?; fi
  diz "fim dos testes"
  # Ligado, o simulador ocupa tanto a máquina que o GitHub não consegue nem encerrar o trabalho.
  if [ -n "$aparelho" ]; then limite 120 xcrun simctl shutdown "$aparelho" >> "$saida/xcode.log" 2>&1; fi

  # Cada foto fica com o nome que o teste escolheu.
  limite 120 xcrun xcresulttool export attachments --path "$saida/r.xcresult" --output-path "$anexos" >> "$saida/xcode.log" 2>&1
  mkdir -p "$saida/fotos"
  jq -r '.[].attachments[] | [.exportedFileName, (.suggestedHumanReadableName | sub("_[0-9]+_[0-9A-F-]{36}"; ""))] | @tsv' "$anexos/manifest.json" 2>/dev/null |
    while IFS=$'\t' read -r arquivo nome; do
      case $nome in *.png | *.jpg | *.jpeg | *.heic) cp "$anexos/$arquivo" "$saida/fotos/$alvo - $nome" ;; esac
    done
  if [ $saiu -ne 0 ]; then
    echo "FALHOU: $alvo ($nome)"
    [ $saiu -ne 142 ] || echo "os testes passaram do limite de 10 minutos" # 142 é o alarme de limite()
    limite 120 xcrun xcresulttool get test-results summary --path "$saida/r.xcresult" 2>/dev/null |
      jq -r '[.testFailures[]? | "\(.testIdentifierString // .testName): \(.failureText)"] | unique[]' | head -30
    # O que havia na tela na hora da falha: um agente não tem como ver o aparelho.
    arquivo=$(jq -r '[.[].attachments[] | select(.suggestedHumanReadableName | startswith("tela na hora da falha")) | .exportedFileName][0] // empty' "$anexos/manifest.json" 2>/dev/null)
    if [ -n "$arquivo" ]; then grep -vE 'Menu(Bar|Item)?,' "$anexos/$arquivo" | head -60; else tail -5 "$saida/xcode.log"; fi
    return 1
  fi
  # Sem o teste Passeio, o Xcode não roda nada e diz que deu certo.
  [ -n "$(ls "$saida/fotos")" ] || { echo "FALHOU: $alvo: nenhuma foto. O teste TestesDeTela/Passeio.swift precisa existir e fotografar cada tela."; return 1; }
  limite 120 xcrun xccov view --report --json "$saida/r.xcresult" |
    jq '[.targets[] | select(.name | endswith(".app")) | .files[] | {path, executableLines, coveredLines}]' > "$saida/cobertura.json"
  echo "$alvo ($nome): compilou e passou nos testes de tela, $((SECONDS - inicio))s"
}

# Quem já usa o aplicativo não pode perder o que guardou: o que a versão da main guardou tem de abrir nesta.
dados() { # dados criar | abrir <pasta do aplicativo> <arquivo de dados>: compila só App/Dados e o Nucleo
  local prova
  prova=$(mktemp -d)
  mkdir -p "$prova/Sources/Abre" && cp -R "$2/App/Dados/." "$prova/Sources/Abre/" && cp -R "$2/Nucleo" "$prova/Nucleo" || return 1
  cat > "$prova/Package.swift" <<'FIM'
// swift-tools-version: 6.2
import PackageDescription
let package = Package(
    name: "Abre", platforms: [.macOS(.v26)], dependencies: [.package(path: "Nucleo")],
    targets: [.executableTarget(name: "Abre", dependencies: ["Nucleo"], swiftSettings: [.defaultIsolation(MainActor.self)])])
FIM
  cat > "$prova/Sources/Abre/Abre.swift" <<'FIM'
import Foundation
import SwiftData
@main enum Abre {
    static func main() throws {
        let arquivo = URL(filePath: CommandLine.arguments[2])
        let contexto = ModelContext(try Dados.abrir(ModelConfiguration(url: arquivo, cloudKitDatabase: .none)))
        guard CommandLine.arguments[1] == "criar" else { return }
        Dados.exemplo(contexto)
        try contexto.save()
    }
}
FIM
  limite 300 xcrun swift run --package-path "$prova" Abre "$1" "$3" > "$saida/dados.log" 2>&1
}
modelos() { sqlite3 "$1" "select Z_NAME from Z_PRIMARYKEY where Z_ENT < 16000 and Z_SUPER = 0 and Z_MAX $2 0 order by 1"; } # = sem registro, > com
motivo() {
  { grep -oE 'reason ?[:=] ?[^,}]+' "$saida/dados.log" || grep -E 'error: ' "$saida/dados.log" || tail -5 "$saida/dados.log"; } |
    sed -E 's#^/[^ ]*/Sources/Abre/#App/Dados/#' | sort -u | cut -c1-400 | head -8
}
atualizacao() {
  local base novo antes tinha falta
  base=$(git merge-base HEAD "origin/${BASE:-ensaio-dois}") || return 1 # o que a main ganhou depois não é desta tarefa
  novo=$(mktemp -d) antes=$(mktemp -d)
  git archive "$base" "$pasta" 2>/dev/null | tar xf - -C "$antes" 2>/dev/null
  [ -d "$pasta/App/Dados" ] || [ -d "$antes/$pasta/App/Dados" ] || return 0
  ! git diff --quiet "$base" -- "$pasta/App/Dados" "$pasta/Nucleo/Sources" || return 0
  # O exemplo desta versão é o que vai provar a próxima.
  dados criar "$pasta" "$novo/dados.store" || { echo "FALHOU: App/Dados precisa compilar só com o Nucleo e ter Dados.abrir e Dados.exemplo:"; motivo; return 1; }
  falta=$(modelos "$novo/dados.store" = | xargs)
  [ -z "$falta" ] || { echo "FALHOU: Dados.exemplo precisa guardar um de cada modelo. Falta: $falta"; return 1; }
  [ -d "$antes/$pasta/App/Dados" ] || return 0
  dados criar "$antes/$pasta" "$antes/dados.store" || { echo "FALHOU: não consegui criar os dados da versão da main:"; motivo; return 1; }
  tinha=$(modelos "$antes/dados.store" ">")
  if ! dados abrir "$pasta" "$antes/dados.store"; then
    echo "FALHOU: quem já usa o aplicativo perderia o que guardou: esta versão não abre os dados da versão da main."
    echo "Campo novo precisa ser opcional ou ter valor padrão. Mudança maior pede uma versão nova do esquema, com migração."
    motivo; return 1
  fi
  # Apagar tudo e começar de novo também "abre".
  falta=$(comm -12 <(echo "$tinha") <(modelos "$antes/dados.store" =) | xargs)
  [ -z "$falta" ] || { echo "FALHOU: ao abrir, esta versão apaga o que a pessoa já tinha guardado: $falta"; return 1; }
  echo "atualização: abre os dados de quem já usa"
}

# O aplicativo de Mac para o dono experimentar, só no PR. Montado à parte, porque o que é usado nos testes
# recebe do Xcode permissão para ler o disco inteiro.
entrega() {
  local app
  xcode 600 build -derivedDataPath .resultado/final -configuration Release || { echo "FALHOU: a versão final não compilou"; tail -5 "$saida/xcode.log"; return 1; }
  for app in "$pasta"/.resultado/final/Build/Products/Release/*.app; do break; done # o nome é o do aplicativo
  if [[ "$(codesign -d --entitlements - --xml "$app" 2>/dev/null | tr -d ' \n\t')" != *'com.apple.security.app-sandbox</key><true/>'* ]]; then
    echo "FALHOU: no Mac, o aplicativo precisa rodar dentro da própria caixa (App Sandbox)"; return 1
  fi
  ditto -c -k --keepParent "$app" "$saida/App-mac.zip"
  # O iPhone é testado com o Xcode anterior. O dono vai usar o mais novo, que é o desta máquina.
  if ! (alvo=iphone destino="generic/platform=iOS"; xcode 600 build -derivedDataPath .resultado/final -configuration Release); then
    echo "FALHOU: a versão de iPhone não compilou no Xcode mais novo"; grep -E '^[^ |].*error: ' "$saida/xcode.log" | sed "s#$PWD/##g" | sort -u | head; return 1
  fi
}

juntar() {
  local erros=0 alvo total
  mkdir -p "$saida/fotos"
  for alvo in mac iphone; do
    if [ ! -s "$saida/telas-$alvo/resumo.txt" ]; then echo "FALHOU: $alvo: a máquina do GitHub parou no meio. Rode de novo."; erros=1; continue; fi
    cat "$saida/telas-$alvo/resumo.txt"
    ! grep -q '^FALHOU' "$saida/telas-$alvo/resumo.txt" || erros=1
    cp "$saida/telas-$alvo"/fotos/* "$saida/fotos/" 2>/dev/null
    cp "$saida/telas-$alvo"/*.zip "$saida/" 2>/dev/null
    cp "$saida/telas-$alvo/xcode.log" "$saida/$alvo.log" 2>/dev/null
  done
  [ $erros -eq 0 ] || return 1
  # Uma linha vale como testada se o iPhone ou o Mac passou por ela.
  total=$(jq -s 'add | group_by(.path) | map(max_by(.coveredLines)) | (map(.executableLines) | add // 0) as $t
    | if $t == 0 then 100 else (map(.coveredLines) | add) * 100 / $t | floor end' "$saida"/telas-*/cobertura.json)
  echo "cobertura das telas: $total%"
  [ "$total" -ge $MINIMO ] || { echo "FALHOU: o mínimo é $MINIMO%"; return 1; }
}

na_microvm() {
  local arvore commit ramo guardado execucao situacao aviso
  # O que está na pasta agora, mesmo sem commit, sem mexer no que o agente está fazendo.
  arvore=$(export GIT_INDEX_FILE; GIT_INDEX_FILE=$(mktemp -u); git read-tree HEAD && git add -A && git write-tree; rm -f "$GIT_INDEX_FILE") || return 1
  # O que já passou não vai de novo.
  guardado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/mac-$(git rev-parse "$arvore:$pasta")"
  if [ -f "$guardado" ] && [ -d "$saida/fotos" ]; then cat "$guardado"; echo "(resultado de antes: nada mudou em $pasta)"; return 0; fi
  mkdir -p "$(dirname "$guardado")"
  # Se a chamada anterior foi cortada pelo tempo limite, continuo esperando a mesma execução.
  if [ -f "$guardado.andando" ]; then
    read -r execucao ramo < "$guardado.andando"
  else
    commit=$(git commit-tree "$arvore" -p HEAD -m "Prova no Mac") || return 1
    ramo=mac/$(git rev-parse --short "$commit")
    aviso=$(git push -q origin "$commit:refs/heads/$ramo" 2>&1) || { echo "Não consegui enviar o código para o GitHub: $aviso"; return 1; }
    for _ in {1..30}; do
      execucao=$(gh run list --workflow mac.yml --commit "$commit" --json databaseId -q '.[0].databaseId // empty' 2>/dev/null)
      [ -z "$execucao" ] || break
      sleep 4
    done
    [ -n "$execucao" ] || { echo "A máquina do GitHub não começou. Veja em Actions, no repositório."; git push -q origin ":$ramo"; return 1; }
    echo "$execucao $ramo" > "$guardado.andando"
  fi
  for _ in {1..400}; do
    situacao=$(gh run view "$execucao" --json status,conclusion,jobs -q '"\(.status) \(.conclusion) " + ([.jobs[] | select(.conclusion == "failure") | .name] | join(","))' 2>/dev/null)
    case $situacao in completed* | *mac*) break ;; esac
    sleep 10
  done
  rm -f "$guardado.andando"
  git push -q origin ":$ramo"
  rm -rf "$saida"
  # O Mac responde em 3 minutos, e o iPhone em 10. Se o Mac já falhou, não espero o outro.
  if [[ $situacao != completed* ]] && gh run download "$execucao" -n telas-mac -D "$saida" >/dev/null 2>&1; then
    cat "$saida/resumo.txt"
    echo "Não esperei o iPhone terminar: corrija isto primeiro."
    return 1
  fi
  gh run download "$execucao" -n telas -D "$saida" >/dev/null 2>&1 || { echo "A máquina do GitHub não devolveu o resultado. Rode de novo."; return 1; }
  cat "$saida/resumo.txt"
  [[ $situacao == "completed success"* ]] || return 1
  cp "$saida/resumo.txt" "$guardado"
  echo "fotos das telas em $pasta/.resultado/fotos"
}

alvo=${2:-}
case $alvo in
  '') na_microvm; exit ;;
  mac | iphone) rm -rf "$saida"; mkdir -p "$saida"; faz() {
    testa || return 1
    [ "$alvo" = mac ] || return 0
    atualizacao || return 1
    [ "${GITHUB_EVENT_NAME:-}" != pull_request ] || entrega
  } ;;
  juntar) faz() { juntar; } ;;
  *) echo "uso: scripts/mac.sh <pasta>"; exit 1 ;;
esac
# Para um arquivo, e não por um cano: um programa que ficasse para trás seguraria o cano, e o script, para sempre.
faz > "$saida/resumo.txt" 2>&1
saiu=$?
cat "$saida/resumo.txt"
exit $saiu
