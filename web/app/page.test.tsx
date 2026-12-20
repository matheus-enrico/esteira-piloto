import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { limparBanco } from "@/testes/banco";
import { POST } from "./api/gastos/route";
import Carregando from "./loading";
import Inicio from "./page";

const navegacao = vi.hoisted(() => ({ refresh: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => navegacao }));

beforeEach(async () => {
  await limparBanco();
  // No lugar da rede: o pedido da tela chega direto na rota de verdade.
  vi.stubGlobal("fetch", (caminho: string, opcoes: RequestInit) =>
    POST(new Request(new URL(caminho, "http://localhost"), opcoes)),
  );
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  vi.resetModules();
});

async function abrirTela() {
  const { rerender } = render(await Inicio());
  navegacao.refresh.mockImplementation(async () => rerender(await Inicio()));
}

async function registrar(valor: string, descricao: string) {
  const campoValor = screen.getByLabelText("Valor (R$)");
  const campoDescricao = screen.getByLabelText("Descrição");
  await userEvent.clear(campoValor);
  await userEvent.clear(campoDescricao);
  if (valor) await userEvent.type(campoValor, valor);
  if (descricao) await userEvent.type(campoDescricao, descricao);
  await userEvent.click(screen.getByRole("button", { name: "Registrar" }));
}

test("sem gastos, mostra o aviso e o total zerado", async () => {
  await abrirTela();

  expect(screen.getByText("Nenhum gasto registrado")).toBeVisible();
  expect(screen.getByText("Total: R$ 0,00")).toBeVisible();
});

test("gasto salvo aparece no topo, com a data de hoje, e o total muda", async () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date(2026, 2, 5, 23, 30) });
  await abrirTela();

  await registrar("1000", "Aluguel");
  expect(await screen.findByText("Total: R$ 1.000,00")).toBeVisible();
  await registrar("12,50", "Almoço");
  expect(await screen.findByText("Total: R$ 1.012,50")).toBeVisible();
  await registrar("0.29", "Bala");
  expect(await screen.findByText("Total: R$ 1.012,79")).toBeVisible();

  const itens = screen.getAllByRole("listitem");
  expect(itens).toHaveLength(3);
  expect(within(itens[0]).getByText("Bala")).toBeVisible();
  expect(within(itens[0]).getByText("R$ 0,29")).toBeVisible();
  expect(within(itens[0]).getByText("05/03/2026")).toBeVisible();
  expect(within(itens[1]).getByText("R$ 12,50")).toBeVisible();
  expect(screen.getByLabelText("Valor (R$)")).toHaveValue("");
  expect(screen.getByLabelText("Descrição")).toHaveValue("");
});

test.each(["", "abc", "-5", "0", "1,234", "1.234,56", "0.10000000000000000001"])("recusa na tela o valor '%s'", async (valor) => {
  await abrirTela();

  await registrar(valor, "Almoço");

  expect(await screen.findByText("O valor deve ser positivo e ter no máximo duas casas decimais.")).toBeVisible();
  expect(screen.getByLabelText("Valor (R$)")).toBeInvalid();
  expect(screen.getByLabelText("Descrição")).toHaveValue("Almoço");
  expect(screen.getByText("Nenhum gasto registrado")).toBeVisible();
});

test("mostra o problema no campo descrição", async () => {
  await abrirTela();

  await registrar("10", "");

  expect(await screen.findByText("A descrição deve ter de 1 a 200 caracteres.")).toBeVisible();
  expect(screen.getByLabelText("Descrição")).toBeInvalid();
});

test("com o banco fora do ar, avisa nas duas pontas e guarda o que foi digitado", async () => {
  const avisar = vi.spyOn(process, "emitWarning").mockImplementation(() => {});
  await abrirTela();
  vi.stubEnv("DATABASE_URL", "postgres://pessoa:segredo@127.0.0.1:1/nada");
  vi.resetModules();
  const rotaSemBanco = await import("./api/gastos/route");
  const telaSemBanco = await import("./page");
  vi.stubGlobal("fetch", (caminho: string, opcoes: RequestInit) =>
    rotaSemBanco.POST(new Request(new URL(caminho, "http://localhost"), opcoes)),
  );

  await registrar("10", "Almoço");
  expect(await screen.findByText("Não foi possível registrar o gasto. Tente de novo.")).toBeVisible();
  expect(screen.getByLabelText("Valor (R$)")).toHaveValue("10");
  expect(screen.getByLabelText("Descrição")).toHaveValue("Almoço");
  expect(screen.getByRole("button", { name: "Registrar" })).toBeEnabled();

  render(await telaSemBanco.default());
  expect(screen.getByText("Não foi possível carregar os gastos.")).toBeVisible();
  avisar.mockRestore();
});

test("sem resposta do servidor, avisa e deixa tentar de novo", async () => {
  await abrirTela();
  const rede = globalThis.fetch;
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("Failed to fetch")));
  await registrar("10", "Almoço");
  expect(await screen.findByText("Não foi possível registrar o gasto. Tente de novo.")).toBeVisible();

  vi.stubGlobal("fetch", rede);
  await userEvent.click(screen.getByRole("button", { name: "Registrar" }));

  expect(await screen.findByText("Total: R$ 10,00")).toBeVisible();
  expect(screen.queryByText("Não foi possível registrar o gasto. Tente de novo.")).not.toBeInTheDocument();
});

test("enquanto carrega, avisa", () => {
  render(<Carregando />);

  expect(screen.getByRole("status")).toHaveTextContent("Carregando gastos…");
});
