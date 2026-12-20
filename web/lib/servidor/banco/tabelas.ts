// As tabelas do projeto. Mudou aqui? Gere a migração: veja memoria/nextjs-banco.md.
import { sql } from "drizzle-orm";
import { bigint, check, date, integer, pgTable, timestamp, varchar } from "drizzle-orm/pg-core";

export const gastos = pgTable(
  "gastos",
  {
    id: integer().primaryKey().generatedAlwaysAsIdentity(),
    /** Em centavos. */
    valor: bigint({ mode: "number" }).notNull(),
    descricao: varchar({ length: 200 }).notNull(),
    data: date({ mode: "string" }).notNull(),
    criadoEm: timestamp("criado_em", { withTimezone: true }).notNull().defaultNow(),
  },
  (tabela) => [check("gastos_valor_positivo", sql`${tabela.valor} > 0`)],
);
