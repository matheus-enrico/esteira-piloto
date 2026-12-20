// @vitest-environment node
import { beforeEach, expect, test } from "vitest";
import { limparBanco } from "@/testes/banco";
import { GET } from "./route";

beforeEach(limparBanco);

test("responde que está no ar, com o banco ligado", async () => {
  const resposta = await GET();

  expect(resposta.status).toBe(200);
  expect(await resposta.json()).toEqual({ situacao: "ok" });
});
