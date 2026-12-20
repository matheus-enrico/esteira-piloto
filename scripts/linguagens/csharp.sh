# shellcheck shell=bash disable=SC2034
# C# com ASP.NET Core. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="dotnet@10.0.405"
FONTES='\.cs$'
TESTES='/Testes/'
CPD=cs
TRAVA=App/packages.lock.json
PROTEGIDOS="Directory.Build.props .editorconfig"
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1
preparar() { dotnet restore --locked-mode; }
verificar() {
  rm -rf .cobertura
  dotnet format --verify-no-changes --no-restore &&
    dotnet test --no-restore --results-directory "$PWD/.cobertura" --coverage --coverage-output-format cobertura --coverage-output total.xml
}
cobertura() {
  local taxa
  # Só o pacote App: os testes não contam como código testado.
  taxa=$(grep -oE '<package [^>]*name="App[^>]*' .cobertura/total.xml | grep -oE 'line-rate="[0-9.]+"' | head -1 | tr -dc '0-9.')
  awk -v t="$taxa" 'BEGIN { if (t != "") printf "%d\n", t * 10000 }'
}
construir() { dotnet publish App --no-restore -c Release -o .montado; }
subir() { cd .montado && ASPNETCORE_URLS="http://0.0.0.0:$1" dotnet App.dll; }
