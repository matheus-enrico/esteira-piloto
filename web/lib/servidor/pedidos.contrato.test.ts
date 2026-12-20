// @vitest-environment node
import { beforeAll, expect, test } from "vitest";
import { consultarDisponibilidade } from "./pedidos";

let produto: string;

beforeAll(async () => {
  const resposta = await fetch(`${process.env.URL_ESTOQUE}/produtos`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ nome: "Caneta azul", quantidade: 5 }),
  });
  expect(resposta.status).toBe(201);
  produto = String((await resposta.json()).id);
});

test("sabe se o produto está disponível", async () => {
  expect(await consultarDisponibilidade(produto, "5")).toBe("disponivel");
  expect(await consultarDisponibilidade(produto, "6")).toBe("indisponivel");
});

test("reconhece produto que não existe", async () => {
  expect(await consultarDisponibilidade("999999999", "1")).toBe("nao-encontrado");
});

test("reconhece quantidade inválida", async () => {
  expect(await consultarDisponibilidade(produto, "1000001")).toBe("quantidade-invalida");
  expect(await consultarDisponibilidade(produto, "")).toBe("quantidade-invalida");
});
