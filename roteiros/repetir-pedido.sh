#!/usr/bin/env bash
# Repetir o mesmo pedido com Chave-Pedido devolve a mesma reserva e recusa conteúdo diferente ou chave inválida.
set -euo pipefail

python3 - "$URL_API" <<'PY'
import datetime, json, random, sys, urllib.error, urllib.request, zoneinfo

base = sys.argv[1].rstrip("/")
fuso = zoneinfo.ZoneInfo("America/New_York")
agora = datetime.datetime.now(fuso)

def post(sala, inicio, fim, pessoa, chave=None):
    cabecalhos = {"Content-Type": "application/json", "X-Pessoa": pessoa}
    if chave is not None:
        cabecalhos["Chave-Pedido"] = chave
    corpo = json.dumps({"sala": sala, "inicio": inicio, "fim": fim}).encode()
    req = urllib.request.Request(f"{base}/reservas", data=corpo, headers=cabecalhos, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return resp.status, resp.read().decode()
    except urllib.error.HTTPError as err:
        return err.code, err.read().decode()

def reservar_livre(sala, pessoa, chave):
    for _ in range(10):
        dia = (agora + datetime.timedelta(days=random.randint(1, 85))).date()
        minuto_inicio = 7 * 60 + 15 * random.randint(0, 55)
        inicio = f"{dia}T{minuto_inicio // 60:02d}:{minuto_inicio % 60:02d}"
        minuto_fim = minuto_inicio + 30
        fim = f"{dia}T{minuto_fim // 60:02d}:{minuto_fim % 60:02d}"
        status, corpo = post(sala, inicio, fim, pessoa, chave)
        if status == 201:
            return inicio, fim, corpo
        if status != 409:
            sys.exit(f"esperava 201 ou 409, veio {status}: {corpo}")
    sys.exit(f"não achei horário livre na sala {sala} após 10 tentativas")

# Não supõe o banco vazio: procura um horário livre aleatório.
pessoa = f"roteiro-ch-{random.randint(100000, 999999)}"
chave = f"ch-{random.randint(100000, 999999)}"
inicio, fim, primeira = reservar_livre("azul", pessoa, chave)
# Repetir o mesmo pedido com a mesma chave devolve exatamente a mesma resposta 201.
status, repetida = post("azul", inicio, fim, pessoa, chave)
assert status == 201 and repetida == primeira, (status, repetida, primeira)

# Reusar a mesma chave com outro conteúdo devolve 422 mencionando Chave-Pedido.
status, outro = post("verde", inicio, fim, pessoa, chave)
erro_outro = json.loads(outro)
assert status == 422 and "Chave-Pedido" in erro_outro.get("erro", ""), (status, erro_outro)

# Outra pessoa pode usar a mesma chave para fazer a reserva dela.
outra_pessoa = f"roteiro-ch-outra-{random.randint(100000, 999999)}"
_, _, da_outra = reservar_livre("verde", outra_pessoa, chave)
assert json.loads(da_outra)["id"] != json.loads(primeira)["id"], da_outra

# Chave vazia devolve 422.
status, vazia = post("amarela", inicio, fim, pessoa, "")
erro_vazia = json.loads(vazia)
assert status == 422 and "Chave-Pedido" in erro_vazia.get("erro", ""), (status, erro_vazia)
PY