#!/usr/bin/env bash
# Instala as linguagens que o projeto usa e as ferramentas de medir código.
# Roda como root na microVM ("esteira vm" e "esteira spec") e na máquina do porteiro: as versões são as mesmas nos dois.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "${PROJETO:-$(git rev-parse --show-toplevel)}"
DESTINO=${DESTINO:-/opt/esteira}

MISE=2026.12.14 PMD=7.30.0 LIZARD=1.26.2 JAVA=temurin-21.0.13.1+2.0.LTS
PMD_SHA=14fbf34dbcb51e895e27c33898cd6d7e9d028b1cc22ae23a5e8b100f7538446e
case $(uname -m) in
  aarch64) arq=arm64 MISE_SHA=ccb47c46a9e728ab2fb7943219d8ea42ab290084febd5fe090253d1a6484aba7 ;;
  x86_64) arq=x64 MISE_SHA=84f22ab67d913ff12e98d6275c0a5aa4d11bcfa6cd2e55deda364982575c336a ;;
  *) echo "Processador sem suporte: $(uname -m)" >&2; exit 1 ;;
esac

mkdir -p "$DESTINO/bin"
export MISE_DATA_DIR=$DESTINO/mise MISE_GLOBAL_CONFIG_FILE=$DESTINO/mise.toml MISE_YES=1
export PATH="$DESTINO/bin:$MISE_DATA_DIR/shims:$PATH"
baixa() { # baixa <sha256> <endereço> <arquivo>
  curl -sSfL --retry 3 -o "$3" "$2"
  echo "$1  $3" | sha256sum -c --quiet -
}

[ "$("$DESTINO/bin/mise" --version 2>/dev/null | cut -d' ' -f1)" = "$MISE" ] || {
  baixa $MISE_SHA "https://github.com/jdx/mise/releases/download/v$MISE/mise-v$MISE-linux-$arq" "$DESTINO/bin/mise.novo"
  chmod 755 "$DESTINO/bin/mise.novo" && mv "$DESTINO/bin/mise.novo" "$DESTINO/bin/mise"
}

# O Java vem sempre: o PMD, que acha trecho repetido em qualquer linguagem, precisa dele.
lista=("java@$JAVA") faltam=()
while IFS=$'\t' read -r _ linguagem _; do
  read -ra novas <<< "$(na_parte . "$linguagem" valor FERRAMENTAS)"
  lista+=("${novas[@]}")
  for pacote in $(na_parte . "$linguagem" valor PACOTES); do dpkg -s "$pacote" >/dev/null 2>&1 || faltam+=("$pacote"); done
done < <(partes)
if [ ${#faltam[@]} -gt 0 ]; then
  raiz=() # na máquina do porteiro, quem roda isto não é o root
  [ "$(id -u)" = 0 ] || raiz=(sudo)
  "${raiz[@]}" apt-get update -qq
  "${raiz[@]}" apt-get -o DPkg::Lock::Timeout=180 install -y -qq --no-install-recommends "${faltam[@]}" >/dev/null
fi
mise use --global --pin "${lista[@]}"

[ -x "$DESTINO/pmd-bin-$PMD/bin/pmd" ] || {
  baixa $PMD_SHA "https://github.com/pmd/pmd/releases/download/pmd_releases/$PMD/pmd-dist-$PMD-bin.zip" "$DESTINO/pmd.zip"
  python3 -I -m zipfile -e "$DESTINO/pmd.zip" "$DESTINO" && rm "$DESTINO/pmd.zip"
  chmod 755 "$DESTINO/pmd-bin-$PMD/bin/pmd"
}
ln -sfn "$DESTINO/pmd-bin-$PMD/bin/pmd" "$DESTINO/bin/pmd"
[ -d "$DESTINO/lizard-$LIZARD" ] || {
  python3 -I -m venv "$DESTINO/lizard-$LIZARD"
  cat > "$DESTINO/lizard.txt" <<FIM
lizard==$LIZARD --hash=sha256:0c479896a9042a016dbc6696532ccb14a4c9331be2378eb8bea5f1d2f0cef182
pygments==2.21.0 --hash=sha256:2363c69b61c4a97c838da3b130dcd6468f4848992b21a82f2a63ec34377137d9
pathspec==1.1.1 --hash=sha256:a00ce642f577bf7f473932318056212bc4f8bfdf53128c78bbd5af0b9b20b189
FIM
  "$DESTINO/lizard-$LIZARD/bin/pip" install -q --disable-pip-version-check --no-deps --only-binary :all: --require-hashes -r "$DESTINO/lizard.txt"
}
ln -sfn "$DESTINO/lizard-$LIZARD/bin/lizard" "$DESTINO/bin/lizard"
chmod -R a+rX "$DESTINO"
mise ls --global
