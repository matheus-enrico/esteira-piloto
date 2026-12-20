export type NovoGasto = { valor: number; descricao: string };
/** `valor` em reais; `data` em AAAA-MM-DD. */
export type Gasto = NovoGasto & { id: number; data: string };
export type ListaDeGastos = { gastos: Gasto[]; total: number };
export type ErroDeCampo = { campo: "corpo" | "valor" | "descricao"; mensagem: string };
export type Validacao = { gasto: NovoGasto } | { erros: ErroDeCampo[] };

// Até 15 algarismos, todo valor com centavos cabe num número do JSON sem mudar.
const LIMITE_DO_VALOR = 10_000_000_000_000;
const TAMANHO_DA_DESCRICAO = 200;

function problemaNoValor(valor: unknown) {
  if (typeof valor === "number" && valor >= LIMITE_DO_VALOR) return "O valor deve ser menor que 10 trilhões de reais.";
  // Confere as casas no texto do número: a conta com ponto flutuante recusaria 1.15 e 0.29.
  if (typeof valor === "number" && valor > 0 && /^\d+(\.\d{1,2})?$/.test(String(valor))) return null;
  return "O valor deve ser positivo e ter no máximo duas casas decimais.";
}

function problemaNaDescricao(descricao: unknown) {
  // Array.from conta como o varchar do Postgres: um emoji é um caractere, não dois como em `length`.
  if (typeof descricao !== "string" || !descricao.trim() || Array.from(descricao).length > TAMANHO_DA_DESCRICAO) {
    return `A descrição deve ter de 1 a ${TAMANHO_DA_DESCRICAO} caracteres.`;
  }
  // O Postgres não guarda o caractere nulo em texto.
  return descricao.includes("\u0000") ? "A descrição tem um caractere inválido." : null;
}

export function validarGasto(entrada: unknown): Validacao {
  if (typeof entrada !== "object" || entrada === null || Array.isArray(entrada)) {
    return { erros: [{ campo: "corpo", mensagem: "Envie um objeto JSON com valor e descricao." }] };
  }
  const { valor, descricao } = entrada as Record<string, unknown>;
  const erros: ErroDeCampo[] = [];
  const noValor = problemaNoValor(valor);
  if (noValor) erros.push({ campo: "valor", mensagem: noValor });
  const naDescricao = problemaNaDescricao(descricao);
  if (naDescricao) erros.push({ campo: "descricao", mensagem: naDescricao });
  return erros.length > 0 ? { erros } : { gasto: { valor, descricao } as NovoGasto };
}

/** Aceita vírgula ou ponto nos centavos. Texto fora desse formato vira `null`, que a validação recusa. */
export function lerValorDigitado(texto: string) {
  const limpo = texto.trim().replace(",", ".");
  return /^\d+(\.\d{1,2})?$/.test(limpo) ? Number(limpo) : null;
}

const reais = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

export function formatarReais(valor: number) {
  return reais.format(valor);
}

/** De AAAA-MM-DD para DD/MM/AAAA, sem passar por Date, que mudaria o dia conforme o fuso. */
export function formatarData(data: string) {
  return data.split("-").reverse().join("/");
}
