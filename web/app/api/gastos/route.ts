import { validarGasto } from "@/lib/gastos";
import { avisarFalhaDoBanco, consultarGastos, registrarGasto } from "@/lib/servidor/gastos";

export const dynamic = "force-dynamic";

export async function GET() {
  try {
    return Response.json(await consultarGastos());
  } catch (erro) {
    avisarFalhaDoBanco("consultar gastos", erro);
    return Response.json({ mensagem: "Não foi possível carregar os gastos." }, { status: 503 });
  }
}

export async function POST(pedido: Request) {
  const validacao = validarGasto(await pedido.json().catch(() => null));
  if ("erros" in validacao) return Response.json(validacao, { status: 400 });
  try {
    return Response.json(await registrarGasto(validacao.gasto), { status: 201 });
  } catch (erro) {
    avisarFalhaDoBanco("registrar gasto", erro);
    return Response.json({ mensagem: "Não foi possível registrar o gasto. Tente de novo." }, { status: 503 });
  }
}
