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
preparar() { swift package --package-path Nucleo resolve; }
verificar() {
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
# Sem dependência, o Swift não cria o arquivo.
inventario() { [ -f Nucleo/Package.resolved ] || echo '{"pins": [], "version": 3}' > Nucleo/Package.resolved; }
