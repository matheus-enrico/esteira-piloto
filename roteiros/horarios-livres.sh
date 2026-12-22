#!/usr/bin/env bash
# Mostra os horários livres de uma sala num dia, sem revelar quem reservou, e recusa sala inexistente ou dia inválido.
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

def parse_dt(texto):
    return datetime.datetime.fromisoformat(texto)

sufixo = random.randint(100000, 999999)
dona = f"roteiro-livres-{sufixo}"
visitante = f"roteiro-visita-{sufixo}"

# Não supõe banco vazio: escolhe um dia futuro com intervalo livre de pelo menos 60 min.
escolhido = None
for _ in range(20):
    dia = (agora + datetime.timedelta(days=random.randint(2, 85))).date()
    status, texto = pedir("GET", f"/salas/azul/livres?dia={dia}", visitante)
    assert status == 200, (status, texto)
    intervalos = json.loads(texto)
    for item in intervalos:
        assert set(item.keys()) == {"inicio", "fim"}, item
        ini, fim = parse_dt(item["inicio"]), parse_dt(item["fim"])
        if (fim - ini) >= datetime.timedelta(minutes=60):
            escolhido = (dia, ini, fim, intervalos)
            break
    if escolhido:
        break

if not escolhido:
    sys.exit("não achei intervalo livre de 60 min na sala azul após 20 tentativas")

dia, ini_livre, fim_livre, antes = escolhido
s1 = ini_livre
s2 = ini_livre + datetime.timedelta(minutes=30)
s3 = ini_livre + datetime.timedelta(minutes=60)
fmt = lambda dt: dt.strftime("%Y-%m-%dT%H:%M")

# Duas reservas encostadas somem juntas dos livres, sem revelar quem reservou.
st1, r1_txt = pedir("POST", "/reservas", dona, {"sala": "azul", "inicio": fmt(s1), "fim": fmt(s2)})
assert st1 == 201, (st1, r1_txt)
r1 = json.loads(r1_txt)
st2, r2_txt = pedir("POST", "/reservas", dona, {"sala": "azul", "inicio": fmt(s2), "fim": fmt(s3)})
assert st2 == 201, (st2, r2_txt)
r2 = json.loads(r2_txt)

try:
    st, depois_txt = pedir("GET", f"/salas/azul/livres?dia={dia}", visitante)
    assert st == 200, (st, depois_txt)
    assert dona not in depois_txt, depois_txt
    depois = json.loads(depois_txt)
    for item in depois:
        assert set(item.keys()) == {"inicio", "fim"}, item
        a, b = parse_dt(item["inicio"]), parse_dt(item["fim"])
        assert a < b, item
        assert not (a < s3 and b > s1), f"horário reservado apareceu livre: {item}"
finally:
    assert pedir("DELETE", f"/reservas/{r1['id']}", dona)[0] == 204
    assert pedir("DELETE", f"/reservas/{r2['id']}", dona)[0] == 204

# Depois de cancelar as duas, os intervalos voltam ao estado anterior.
st, final_txt = pedir("GET", f"/salas/azul/livres?dia={dia}", visitante)
assert st == 200 and json.loads(final_txt) == antes, (st, final_txt, antes)

# Erros mais comuns: sala inexistente (404), dia inválido (422) e sem X-Pessoa (401).
st_rosa, corpo_rosa = pedir("GET", f"/salas/rosa/livres?dia={dia}", visitante)
assert st_rosa == 404 and json.loads(corpo_rosa) == {"erro": "sala não encontrada"}, (st_rosa, corpo_rosa)

st_azul_m, corpo_azul_m = pedir("GET", f"/salas/AZUL/livres?dia={dia}", visitante)
assert st_azul_m == 404 and json.loads(corpo_azul_m) == {"erro": "sala não encontrada"}, (st_azul_m, corpo_azul_m)

st_dia, corpo_dia = pedir("GET", "/salas/azul/livres?dia=invalido", visitante)
assert st_dia == 422 and json.loads(corpo_dia) == {"erro": "dia deve estar no formato AAAA-MM-DD"}, (st_dia, corpo_dia)

st_sem_p, corpo_sem_p = pedir("GET", f"/salas/azul/livres?dia={dia}")
assert st_sem_p == 401 and "X-Pessoa" in json.loads(corpo_sem_p).get("erro", ""), (st_sem_p, corpo_sem_p)
PY
