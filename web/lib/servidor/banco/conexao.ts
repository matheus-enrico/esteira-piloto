import { drizzle } from "drizzle-orm/node-postgres";
import { Pool } from "pg";

const conexoes = new Pool({ connectionString: process.env.DATABASE_URL });
// Sem isto, uma ligação parada que o banco derruba encerraria a aplicação.
conexoes.on("error", (erro) => process.emitWarning(erro));

export const banco = drizzle(conexoes);
