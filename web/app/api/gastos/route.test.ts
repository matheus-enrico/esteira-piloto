// @vitest-environment node
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { limparBanco } from "@/testes/banco";
import { GET, POST } from "./route";

beforeEach(limparBanco);
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllEnvs();
  vi.resetModules();
});

function pedido(corpo: string) {
  return new Request("http://localhost/api/gastos", { method: "POST", body: corpo });
}

function registrar(gasto: unknown) {
  return POST(pedido(JSON.stringify(gasto)));
}

test("registra o gasto e devolve valor, descrição e data de hoje", async () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date(2026, 2, 5, 23, 30) });

  const resposta = await registrar({ valor: 12.5, descricao: "Almoço" });

  expect(resposta.status).toBe(201);
  expect(await resposta.json()).toEqual({ id: 1, valor: 12.5, descricao: "Almoço", data: "2026-03-05" });
});

const ERRO_VALOR = "O valor deve ser positivo e ter no máximo duas casas decimais.";
const ERRO_DESCRICAO = "A descrição deve ter de 1 a 200 caracteres.";

async function quantidadeDeGastos() {
  const { gastos } = await (await GET()).json();
  return gastos.length;
}

test.each([
  ["ausente", undefined],
  ["nulo", null],
  ["texto", "12.50"],
  ["booleano", true],
  ["zero", 0],
  ["negativo", -5],
  ["negativo pequeno", -0.01],
  ["com três casas", 1.234],
  ["menor que um centavo", 0.0000001],
])("recusa valor %s", async (_caso, valor) => {
  const resposta = await registrar({ valor, descricao: "Almoço" });

  expect(resposta.status).toBe(400);
  expect(await resposta.json()).toEqual({ erros: [{ campo: "valor", mensagem: ERRO_VALOR }] });
  expect(await quantidadeDeGastos()).toBe(0);
});

test.each([10_000_000_000_000, 1e21])("recusa valor grande demais: %s", async (valor) => {
  const resposta = await registrar({ valor, descricao: "Almoço" });

  expect(resposta.status).toBe(400);
  expect(await resposta.json()).toEqual({
    erros: [{ campo: "valor", mensagem: "O valor deve ser menor que 10 trilhões de reais." }],
  });
  expect(await quantidadeDeGastos()).toBe(0);
});

test.each([0.01, 0.29, 1.1, 1.15, 4.35, 1.005e3, 9_999_999_999_999.99])("guarda %s sem perder centavo", async (valor) => {
  const resposta = await registrar({ valor, descricao: "Almoço" });

  expect(resposta.status).toBe(201);
  expect((await (await GET()).json()).gastos[0].valor).toBe(valor);
});

test.each([
  ["ausente", undefined],
  ["vazia", ""],
  ["só com espaços", "   "],
  ["com 201 caracteres", "a".repeat(201)],
  ["com 201 emojis", "🍕".repeat(201)],
  ["que não é texto", 10],
])("recusa descrição %s", async (_caso, descricao) => {
  const resposta = await registrar({ valor: 10, descricao });

  expect(resposta.status).toBe(400);
  expect(await resposta.json()).toEqual({ erros: [{ campo: "descricao", mensagem: ERRO_DESCRICAO }] });
  expect(await quantidadeDeGastos()).toBe(0);
});

test("recusa descrição com caractere nulo, que o banco não guarda", async () => {
  const resposta = await registrar({ valor: 10, descricao: "a\u0000b" });

  expect(resposta.status).toBe(400);
  expect((await resposta.json()).erros[0].campo).toBe("descricao");
});

test.each(["a", "🍕"])("aceita descrição com 200 caracteres: %s", async (caractere) => {
  const resposta = await registrar({ valor: 10, descricao: caractere.repeat(200) });

  expect(resposta.status).toBe(201);
  expect((await resposta.json()).descricao).toBe(caractere.repeat(200));
});

test("informa os dois campos quando os dois estão errados", async () => {
  const resposta = await registrar({});

  expect(resposta.status).toBe(400);
  expect((await resposta.json()).erros.map((erro: { campo: string }) => erro.campo)).toEqual(["valor", "descricao"]);
});

test.each(["", "isto não é JSON", "null", "[]", "12", '"texto"'])("recusa corpo que não é um objeto JSON: %s", async (corpo) => {
  const resposta = await POST(pedido(corpo));

  expect(resposta.status).toBe(400);
  expect(await resposta.json()).toEqual({
    erros: [{ campo: "corpo", mensagem: "Envie um objeto JSON com valor e descricao." }],
  });
});

test("consulta do mais recente para o mais antigo, também no mesmo dia, com a soma", async () => {
  await registrar({ valor: 0.1, descricao: "primeiro" });
  await registrar({ valor: 0.2, descricao: "segundo" });
  await registrar({ valor: 12.5, descricao: "terceiro" });

  const resposta = await GET();

  expect(resposta.status).toBe(200);
  const { gastos, total } = await resposta.json();
  expect(gastos.map((gasto: { descricao: string }) => gasto.descricao)).toEqual(["terceiro", "segundo", "primeiro"]);
  expect(total).toBe(12.8);
});

test("ignora data e id enviados no pedido e usa a data atual do servidor", async () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date(2026, 2, 5, 10, 0) });

  const resposta = await registrar({ id: 999, valor: 10, descricao: "Almoço", data: "2020-01-01" });

  expect(resposta.status).toBe(201);
  expect(await resposta.json()).toEqual({ id: 1, valor: 10, descricao: "Almoço", data: "2026-03-05" });
});

test("permite registrar gastos repetidos com ids distintos e soma ambos no total", async () => {
  const primeiro = await registrar({ valor: 5.5, descricao: "Café" });
  const segundo = await registrar({ valor: 5.5, descricao: "Café" });

  expect(primeiro.status).toBe(201);
  expect(segundo.status).toBe(201);
  const { gastos, total } = await (await GET()).json();
  expect(gastos).toHaveLength(2);
  expect(gastos[0].id).not.toBe(gastos[1].id);
  expect(total).toBe(11);
});

test("ordena gastos de dias diferentes do mais recente para o mais antigo preservando cada data", async () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date(2026, 2, 4, 18, 0) });
  await registrar({ valor: 20, descricao: "Ontem" });
  vi.setSystemTime(new Date(2026, 2, 5, 9, 0));
  await registrar({ valor: 30, descricao: "Hoje" });

  const { gastos, total } = await (await GET()).json();

  expect(gastos.map((gasto: { descricao: string; data: string }) => [gasto.descricao, gasto.data])).toEqual([
    ["Hoje", "2026-03-05"],
    ["Ontem", "2026-03-04"],
  ]);
  expect(total).toBe(50);
});

test("sem gastos, devolve lista vazia e total zero", async () => {
  expect(await (await GET()).json()).toEqual({ gastos: [], total: 0 });
});

test("com o banco fora do ar, responde 503 sem detalhe interno", async () => {
  vi.stubEnv("DATABASE_URL", "postgres://pessoa:segredo@127.0.0.1:1/nada");
  vi.resetModules();
  const avisos: string[] = [];
  const avisar = vi.spyOn(process, "emitWarning").mockImplementation((aviso) => void avisos.push(String(aviso)));
  const semBanco = await import("./route");

  const consulta = await semBanco.GET();
  const registro = await semBanco.POST(pedido(JSON.stringify({ valor: 10, descricao: "Almoço" })));
  avisar.mockRestore();

  expect(consulta.status).toBe(503);
  expect(await consulta.json()).toEqual({ mensagem: "Não foi possível carregar os gastos." });
  expect(registro.status).toBe(503);
  expect(await registro.json()).toEqual({ mensagem: "Não foi possível registrar o gasto. Tente de novo." });
  expect(avisos).toHaveLength(2);
  expect(avisos.join()).toContain("ECONNREFUSED");
  expect(avisos.join()).not.toMatch(/Almoço|segredo/);
});
