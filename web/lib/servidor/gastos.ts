import { desc } from "drizzle-orm";
import type { Gasto, ListaDeGastos, NovoGasto } from "@/lib/gastos";
import { banco } from "./banco/conexao";
import { gastos } from "./banco/tabelas";

function hoje() {
  const agora = new Date();
  const doisDigitos = (numero: number) => String(numero).padStart(2, "0");
  return `${agora.getFullYear()}-${doisDigitos(agora.getMonth() + 1)}-${doisDigitos(agora.getDate())}`;
}

function paraGasto({ id, valor, descricao, data }: typeof gastos.$inferSelect): Gasto {
  return { id, valor: valor / 100, descricao, data };
}

export async function registrarGasto({ valor, descricao }: NovoGasto): Promise<Gasto> {
  // 1.15 * 100 dá 114.99999999999999: sem arredondar, o centavo se perde.
  const centavos = Math.round(valor * 100);
  const [salvo] = await banco.insert(gastos).values({ valor: centavos, descricao, data: hoje() }).returning();
  return paraGasto(salvo);
}

export async function consultarGastos(): Promise<ListaDeGastos> {
  const salvos = await banco.select().from(gastos).orderBy(desc(gastos.criadoEm), desc(gastos.id));
  // Soma em centavos: em reais, 0.1 + 0.2 não dá 0.3.
  const total = salvos.reduce((soma, gasto) => soma + gasto.valor, 0);
  return { gastos: salvos.map(paraGasto), total: total / 100 };
}

/** Registra a falha sem a mensagem do Drizzle, que traz a consulta e o que a pessoa digitou. */
export function avisarFalhaDoBanco(acao: string, erro: unknown) {
  const causa = erro instanceof Error && erro.cause instanceof Error ? erro.cause : erro;
  const codigo = causa instanceof Error ? ("code" in causa ? causa.code : causa.name) : "desconhecido";
  process.emitWarning(`Falha ao ${acao}: ${codigo}`);
}
