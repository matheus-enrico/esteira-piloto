import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import Carregando from "./loading";
import Comprar from "./page";

const PEDIDOS = "http://pedidos.teste";

// Imita a parte pedidos: responde conforme o endereço, como a de verdade.
const respostas: Record<string, () => Response> = {
  "/disponibilidade/1?quantidade=2": () => Response.json({ produto: "Caneta azul", disponivel: true }),
  "/disponibilidade/1?quantidade=6": () => Response.json({ produto: "Caneta azul", disponivel: false }),
  "/disponibilidade/9?quantidade=2": () => Response.json({ detail: "produto não encontrado" }, { status: 404 }),
  "/disponibilidade/1?quantidade=-1": () => Response.json({ detail: "quantidade: ..." }, { status: 400 }),
  "/disponibilidade/1?quantidade=": () => Response.json({ detail: "quantidade: ..." }, { status: 400 }),
  "/disponibilidade/503?quantidade=2": () => Response.json({ detail: "estoque" }, { status: 503 }),
};

beforeEach(() => {
  vi.stubEnv("URL_PEDIDOS", PEDIDOS);
  vi.stubGlobal("fetch", async (endereco: string) => {
    const resposta = respostas[endereco.replace(PEDIDOS, "")];
    if (!resposta) throw new TypeError("fetch failed");
    return resposta();
  });
});

afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

async function abrir(busca: Record<string, string | string[] | undefined>) {
  render(await Comprar({ params: Promise.resolve({}), searchParams: Promise.resolve(busca) }));
}

test.each([
  ["1", "2", "Disponível"],
  ["1", "6", "Indisponível"],
  ["9", "2", "Produto não encontrado"],
  ["abc", "2", "Produto não encontrado"],
  ["..", "2", "Produto não encontrado"],
  ["1", "-1", "Informe uma quantidade de 0 a 1000000."],
  ["503", "2", "Não foi possível consultar agora. Tente de novo."],
])("produto %s com quantidade %s mostra %s", async (produto, quantidade, mensagem) => {
  await abrir({ produto, quantidade });

  expect(screen.getByText(mensagem)).toBeVisible();
});

test("avisa quando pedidos está fora do ar", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));

  await abrir({ produto: "1", quantidade: "2" });

  expect(screen.getByText("Não foi possível consultar agora. Tente de novo.")).toBeVisible();
});

test("sem produto no endereço, não encontra", async () => {
  await abrir({ quantidade: "2" });

  expect(screen.getByText("Produto não encontrado")).toBeVisible();
});

test.each([{ produto: "1" }, { produto: "1", quantidade: ["2", "3"] }])(
  "sem uma quantidade única, pede a quantidade: %o",
  async (busca) => {
    await abrir(busca);

    expect(screen.getByText("Informe uma quantidade de 0 a 1000000.")).toBeVisible();
  },
);

test("mostra que está consultando", () => {
  render(<Carregando />);

  expect(screen.getByRole("status")).toHaveTextContent("Consultando...");
});
