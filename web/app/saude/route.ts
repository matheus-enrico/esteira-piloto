import { sql } from "drizzle-orm";
import { banco } from "@/lib/servidor/banco/conexao";

export const dynamic = "force-dynamic";

export async function GET() {
  await banco.execute(sql`select 1`);
  return Response.json({ situacao: "ok" });
}
