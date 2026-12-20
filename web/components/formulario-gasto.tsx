"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { lerValorDigitado, type ErroDeCampo } from "@/lib/gastos";

const FALHA = "Não foi possível registrar o gasto. Tente de novo.";

type Resultado = { salvo: boolean; erros: ErroDeCampo[]; falha?: string };

async function enviar(dados: FormData): Promise<Resultado> {
  try {
    const resposta = await fetch("/api/gastos", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        valor: lerValorDigitado(String(dados.get("valor"))),
        descricao: dados.get("descricao"),
      }),
    });
    if (resposta.status === 400) return { salvo: false, erros: (await resposta.json()).erros };
    return resposta.ok ? { salvo: true, erros: [] } : { salvo: false, erros: [], falha: FALHA };
  } catch {
    return { salvo: false, erros: [], falha: FALHA };
  }
}

type PropsDoCampo = { nome: ErroDeCampo["campo"]; rotulo: string; erros: ErroDeCampo[]; numerico?: boolean };

function Campo({ nome, rotulo, erros, numerico }: PropsDoCampo) {
  const mensagem = erros.find((erro) => erro.campo === nome)?.mensagem;
  return (
    <div className="campo">
      <label htmlFor={nome}>{rotulo}</label>
      <input
        id={nome}
        name={nome}
        inputMode={numerico ? "decimal" : "text"}
        autoComplete="off"
        aria-invalid={Boolean(mensagem)}
        aria-describedby={mensagem ? `erro-${nome}` : undefined}
      />
      {mensagem && (
        <p id={`erro-${nome}`} role="alert" className="erro">
          {mensagem}
        </p>
      )}
    </div>
  );
}

export function FormularioGasto() {
  const navegacao = useRouter();
  const [enviando, setEnviando] = useState(false);
  const [resultado, setResultado] = useState<Resultado>({ salvo: false, erros: [] });

  async function aoEnviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    const formulario = evento.currentTarget;
    setEnviando(true);
    const novo = await enviar(new FormData(formulario));
    setResultado(novo);
    setEnviando(false);
    if (!novo.salvo) return;
    formulario.reset();
    navegacao.refresh();
  }

  return (
    <form onSubmit={aoEnviar} noValidate>
      <Campo nome="valor" rotulo="Valor (R$)" erros={resultado.erros} numerico />
      <Campo nome="descricao" rotulo="Descrição" erros={resultado.erros} />
      <button type="submit" disabled={enviando}>
        Registrar
      </button>
      {resultado.falha && (
        <p role="alert" className="erro">
          {resultado.falha}
        </p>
      )}
    </form>
  );
}
