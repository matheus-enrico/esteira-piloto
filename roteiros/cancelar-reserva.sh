#!/usr/bin/env bash
# Cancela a própria reserva futura, libera o horário e dá o mesmo 404 para reserva alheia ou inexistente.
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

def reservar_livre(sala, pessoa):
    for _ in range(15):
        dia = (agora + datetime.timedelta(days=random.randint(2, 85))).date()
        minuto_inicio = 7 * 60 + 15 * random.randint(0, 55)
        inicio = f"{dia}T{minuto_inicio // 60:02d}:{minuto_inicio % 60:02d}"
        minuto_fim = minuto_inicio + 30
        fim = f"{dia}T{minuto_fim // 60:02d}:{minuto_fim % 60:02d}"
        status, texto = pedir("POST", "/reservas", pessoa, {"sala": sala, "inicio": inicio, "fim": fim})
        if status == 201:
            return inicio, fim, json.loads(texto)
        if status != 409:
            sys.exit(f"esperava 201 ou 409, veio {status}: {texto}")
    sys.exit(f"não achei horário livre na sala {sala} após 15 tentativas")

sufixo = random.randint(100000, 999999)
dona = f"roteiro-can-{sufixo}"
outra = f"roteiro-can-outra-{sufixo}"

inicio, fim, reserva = reservar_livre("azul", dona)
rid = reserva["id"]

# Reserva alheia, inexistente e id inválido devolvem exatamente o mesmo 404.
st_alheia, corpo_alheia = pedir("DELETE", f"/reservas/{rid}", outra)
st_inex, corpo_inex = pedir("DELETE", "/reservas/0b0e3c1a-4d2f-4c8e-9a6b-1f2e3d4c5b6a", outra)
st_inv, corpo_inv = pedir("DELETE", "/reservas/%ff", outra)
assert st_alheia == 404 and st_inex == 404 and st_inv == 404, (st_alheia, st_inex, st_inv)
assert corpo_alheia == corpo_inex == corpo_inv, (corpo_alheia, corpo_inex, corpo_inv)

# Dona cancela a própria reserva: 204 e some da lista.
status, corpo = pedir("DELETE", f"/reservas/{rid}", dona)
assert status == 204 and corpo == "", (status, corpo)
status, lista_texto = pedir("GET", "/reservas", dona)
assert status == 200 and json.loads(lista_texto) == [], (status, lista_texto)

# Repetir o cancelamento devolve 404.
st_rep, corpo_rep = pedir("DELETE", f"/reservas/{rid}", dona)
assert st_rep == 404 and corpo_rep == corpo_inex, (st_rep, corpo_rep)

# O horário volta a ficar disponível para nova reserva.
status, nova = pedir("POST", "/reservas", outra, {"sala": "azul", "inicio": inicio, "fim": fim})
assert status == 201 and json.loads(nova)["id"] != rid, (status, nova)

# Erro mais comum: sem X-Pessoa devolve 401.
status, sem_pessoa = pedir("DELETE", f"/reservas/{rid}")
assert status == 401 and "X-Pessoa" in json.loads(sem_pessoa).get("erro", ""), (status, sem_pessoa)
PY
