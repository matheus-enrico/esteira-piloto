import type { Metadata } from "next";
import { consultarDisponibilidade, type Situacao } from "@/lib/servidor/pedidos";

export const metadata: Metadata = { title: "Comprar" };

const MENSAGENS: Record<Situacao, string> = {
  disponivel: "Disponível",
  indisponivel: "Indisponível",
  "nao-encontrado": "Produto não encontrado",
  "quantidade-invalida": "Informe uma quantidade de 0 a 1000000.",
  falha: "Não foi possível consultar agora. Tente de novo.",
};

export default async function Comprar({ searchParams }: PageProps<"/comprar">) {
  const { produto, quantidade } = await searchParams;
  const situacao = await consultar(texto(produto), texto(quantidade));
  return (
    <main>
      <h1>Comprar</h1>
      <p>{MENSAGENS[situacao]}</p>
    </main>
  );
}

async function consultar(produto: string, quantidade: string): Promise<Situacao> {
  // Só número vira caminho em pedidos: vazio ou ".." cairia em outra rota.
  if (!/^\d+$/.test(produto)) return "nao-encontrado";
  return consultarDisponibilidade(produto, quantidade);
}

// Parâmetro repetido no endereço chega como lista, e nenhum dos valores é confiável.
function texto(valor: string | string[] | undefined): string {
  return typeof valor === "string" ? valor : "";
}
