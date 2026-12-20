import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import Inicio from "./page";

test("mostra a página inicial", () => {
  render(<Inicio />);

  expect(screen.getByRole("heading", { name: "Projeto novo" })).toBeVisible();
});
