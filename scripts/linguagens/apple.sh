# shellcheck shell=bash disable=SC2034
# Aplicativo para iPhone e Mac, em Swift com SwiftUI. Veja em scripts/partes.sh o que é cada item.
# A regra de negócio (Nucleo) compila e é testada aqui mesmo, no Linux. Tela só compila num Mac: quem faz
# isso é uma máquina do GitHub, por scripts/mac.sh.
FERRAMENTAS="swift@6.4.3 swiftlint@0.65.1"
PACOTES="libncurses-dev libpython3-dev" # o Swift para Linux não abre sem eles
FONTES='\.swift$'
TESTES='/(Tests|TestesDeTela)/|/Package\.swift$'
CPD=swift
TRAVA=Nucleo/Package.resolved
PROTEGIDOS=".swiftlint.yml .swift-format TestesDeTela/TesteDeTela.swift"
export SWIFT_BACKTRACE=enable=no # sem isto, avisa a cada comando que não consegue vigiar as quedas
# O nome vai embaixo do ícone. A identidade é do projeto: com a mesma, um aplicativo substituiria o outro no iPhone.
batizar() { # batizar <nome do aplicativo> <nome do projeto>
  # O programa dentro dele continua "App" (EXECUTABLE_NAME): com acento, a assinatura da Apple falha.
  sed -i -E "s/(PRODUCT_NAME|CFBundleDisplayName) = App;/\\1 = \"$1\";/; s/ path = App\.app;/ path = \"$1.app\";/; s/com\.maenrico\.app/com.maenrico.$2/" App.xcodeproj/project.pbxproj
  sed -i "s/\"App\.app\"/\"$1.app\"/" App.xcodeproj/xcshareddata/xcschemes/App.xcscheme
}
preparar() { swift package --package-path Nucleo resolve; }
verificar() {
  if grep -rlE --include='*.swift' '^ *@Model' App | grep -v '^App/Dados/'; then
    echo "Tudo que é @Model fica em App/Dados/: é essa pasta que a esteira usa para provar que a atualização abre os dados de quem já usa."; return 1
  fi
  if [ -d App/Dados ] && ! { grep -rq 'func abrir(' App/Dados && grep -rq 'func exemplo(' App/Dados; }; then
    echo "Em App/Dados/ faltam Dados.abrir ou Dados.exemplo. Veja memoria/apple.md."; return 1
  fi
  swift format lint --strict --recursive App Nucleo/Sources Nucleo/Tests TestesDeTela &&
    swiftlint lint --strict --quiet &&
    swift test --package-path Nucleo --enable-code-coverage
}
# Aqui, só a do Nucleo. A das telas é medida no Mac.
cobertura() {
  jq -r '[.data[0].files[] | select(.filename | contains("/Sources/")) | .summary.lines] |
    (map(.count) | add // 0) as $t | if $t == 0 then 10000 else (map(.covered) | add) * 10000 / $t | floor end' \
    "$(swift test --package-path Nucleo --show-codecov-path)"
}
telas() { "$ESTEIRA_SCRIPTS/mac.sh" "$(basename "$PWD")"; }
construir() { :; }
contrato() {
  local log
  log=$(swift test --package-path Nucleo --filter Contrato 2>&1) || { echo "$log"; return 1; }
  # Um teste pulado também aparece como aprovado.
  if grep -q 'skipped' <<< "$log"; then grep 'skipped' <<< "$log"; echo "O teste de contrato não pode ser pulado aqui. O endereço vem em: $(compgen -e URL_ | xargs)"; return 1; fi
  grep -qE 'Test run with [1-9]' <<< "$log" || { echo "Falta Nucleo/Tests/NucleoTests/ContratoTests.swift, que fala com o servidor de verdade. Veja memoria/apple.md."; return 1; }
}
# Sem dependência, o Swift não cria o arquivo.
inventario() { [ -f Nucleo/Package.resolved ] || echo '{"pins": [], "version": 3}' > Nucleo/Package.resolved; }
