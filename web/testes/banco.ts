import { sql } from "drizzle-orm";
import { banco } from "@/lib/servidor/banco/conexao";

/** Esvazia todas as tabelas. Use em beforeEach, nos testes que usam o banco. */
export async function limparBanco() {
  const { rows } = await banco.execute<{ nome: string }>(
    sql`select quote_ident(tablename) as nome from pg_tables where schemaname = 'public'`,
  );
  if (rows.length === 0) return;
  await banco.execute(sql.raw(`truncate ${rows.map((tabela) => tabela.nome).join(", ")} restart identity cascade`));
}
