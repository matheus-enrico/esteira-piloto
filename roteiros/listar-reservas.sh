#!/usr/bin/env bash
# Lista as reservas futuras da própria pessoa em ordem de início e recusa pedido sem X-Pessoa.
set -euo pipefail

python3 - "$URL_API" <<'PY'
import datetime, json, random, sys, urllib.error, urllib.request, zoneinfo

base = sys.argv[1].rstrip("/")
fuso = zoneinfo.ZoneInfo("America/New_York")
agora = datetime.datetime.now(fuso)

def pedir(metodo, caminho, pessoa=None, corpo=None):
    cabecalhos = {}
    if pessoa is not None:
        cabecalhos["X-Pessoa"] = pessoa
    data = None
    if corpo is not None:
        cabecalhos["Content-Type"] = "application/json"
        data = json.dumps(corpo).encode()
    req = urllib.request.Request(f"{base}{caminho}", data=data, headers=cabecalhos, method=metodo)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return resp.status, resp.read().decode()
    except urllib.error.HTTPError as err:
        return err.code, err.read().decode()

def reservar_livre(sala, pessoa, dias_min, dias_max):
    for _ in range(15):
        dia = (agora + datetime.timedelta(days=random.randint(dias_min, dias_max))).date()
        minuto_inicio = 7 * 60 + 15 * random.randint(0, 55)
        inicio = f"{dia}T{minuto_inicio // 60:02d}:{minuto_inicio % 60:02d}"
        minuto_fim = minuto_inicio + 30
        fim = f"{dia}T{minuto_fim // 60:02d}:{minuto_fim % 60:02d}"
        status, texto = pedir("POST", "/reservas", pessoa, {"sala": sala, "inicio": inicio, "fim": fim})
        if status == 201:
            return json.loads(texto)
        if status != 409:
            sys.exit(f"esperava 201 ou 409, veio {status}: {texto}")
    sys.exit(f"não achei horário livre na sala {sala} após 15 tentativas")

sufixo = random.randint(100000, 999999)
pessoa = f"roteiro-ls-{sufixo}"
outra = f"roteiro-ls-outra-{sufixo}"

# Sem reservas, devolve lista vazia.
status, texto = pedir("GET", "/reservas", pessoa)
assert status == 200 and texto.strip() == "[]", (status, texto)

# Grava a mais distante primeiro, outra de outra pessoa e depois a mais próxima.
distante = reservar_livre("verde", pessoa, 45, 85)
_ = reservar_livre("azul", outra, 2, 40)
proxima = reservar_livre("amarela", pessoa, 2, 40)

status, texto = pedir("GET", "/reservas", pessoa)
assert status == 200, (status, texto)
lista = json.loads(texto)
assert [r["id"] for r in lista] == [proxima["id"], distante["id"]], lista
assert all(r["pessoa"] == pessoa for r in lista), lista

# Erro mais comum: sem X-Pessoa devolve 401.
status, texto = pedir("GET", "/reservas")
assert status == 401 and "X-Pessoa" in json.loads(texto).get("erro", ""), (status, texto)
PY
