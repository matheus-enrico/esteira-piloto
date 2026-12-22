#!/usr/bin/env bash
# Reserva uma sala por horário e recusa horário já reservado ou pedido sem pessoa.
set -euo pipefail

python3 - "$URL_API" <<'PY'
import datetime, json, random, re, sys, urllib.error, urllib.request, zoneinfo

base = sys.argv[1].rstrip("/")
fuso = zoneinfo.ZoneInfo("America/New_York")
agora = datetime.datetime.now(fuso)

def post(sala, inicio, fim, pessoa=None):
    cabecalhos = {"Content-Type": "application/json"}
    if pessoa is not None:
        cabecalhos["X-Pessoa"] = pessoa
    corpo = json.dumps({"sala": sala, "inicio": inicio, "fim": fim}).encode()
    req = urllib.request.Request(f"{base}/reservas", data=corpo, headers=cabecalhos, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as err:
        return err.code, json.loads(err.read().decode())

# Não supõe o banco vazio: tenta horários futuros ao acaso até achar um livre.
pessoa = f"roteiro-{random.randint(100000, 999999)}"
escolhido = None
for _ in range(10):
    dia = (agora + datetime.timedelta(days=random.randint(1, 85))).date()
    minuto_inicio = 7 * 60 + 15 * random.randint(0, 55)
    inicio = f"{dia}T{minuto_inicio // 60:02d}:{minuto_inicio % 60:02d}"
    minuto_fim = minuto_inicio + 30
    fim = f"{dia}T{minuto_fim // 60:02d}:{minuto_fim % 60:02d}"
    status, dados = post("azul", inicio, fim, pessoa)
    if status == 201:
        escolhido = (inicio, fim, dados)
        break
    if status != 409:
        sys.exit(f"esperava 201 ou 409, veio {status}: {dados}")

if not escolhido:
    sys.exit("não achei horário livre após 10 tentativas")

inicio, fim, criada = escolhido
assert re.fullmatch(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}", criada["id"]), criada
assert criada["sala"] == "azul" and criada["pessoa"] == pessoa, criada
assert re.fullmatch(rf"{re.escape(inicio)}:00-0[45]:00", criada["inicio"]), criada
assert re.fullmatch(rf"{re.escape(fim)}:00-0[45]:00", criada["fim"]), criada

status, conflito = post("azul", inicio, fim, "outra-pessoa")
assert status == 409 and conflito == {"erro": "a sala já está reservada nesse horário"}, (status, conflito)
assert pessoa not in conflito["erro"], conflito

status, sem_pessoa = post("azul", inicio, fim)
assert status == 401 and sem_pessoa.get("erro"), (status, sem_pessoa)
PY
