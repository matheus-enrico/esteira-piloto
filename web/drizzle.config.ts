import { defineConfig } from "drizzle-kit";

export default defineConfig({
  dialect: "postgresql",
  schema: "./lib/servidor/banco/tabelas.ts",
  out: "./migracoes",
  dbCredentials: { url: process.env.DATABASE_URL ?? "" },
});
