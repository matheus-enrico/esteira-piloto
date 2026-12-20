// Pedidos espera até 4 segundos pelo estoque: aqui precisa ser mais.
const TEMPO_LIMITE_MS = 5000;

export type Situacao = "disponivel" | "indisponivel" | "nao-encontrado" | "quantidade-invalida" | "falha";

export async function consultarDisponibilidade(produto: string, quantidade: string): Promise<Situacao> {
  const caminho = `/disponibilidade/${encodeURIComponent(produto)}?quantidade=${encodeURIComponent(quantidade)}`;
  try {
    const resposta = await fetch(`${process.env.URL_PEDIDOS}${caminho}`, {
      cache: "no-store",
      signal: AbortSignal.timeout(TEMPO_LIMITE_MS),
    });
    if (resposta.status === 404) return "nao-encontrado";
    if (resposta.status === 400) return "quantidade-invalida";
    if (!resposta.ok) throw new Error(`pedidos respondeu ${resposta.status}`);
    const { disponivel }: { disponivel: boolean } = await resposta.json();
    return disponivel ? "disponivel" : "indisponivel";
  } catch (erro) {
    process.stderr.write(`consulta a pedidos falhou: ${String(erro)}\n`);
    return "falha";
  }
}
