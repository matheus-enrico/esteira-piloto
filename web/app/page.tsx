import { FormularioGasto } from "@/components/formulario-gasto";
import { ListaGastos } from "@/components/lista-gastos";
import { avisarFalhaDoBanco, consultarGastos } from "@/lib/servidor/gastos";

export const dynamic = "force-dynamic";

async function buscarLista() {
  try {
    return await consultarGastos();
  } catch (erro) {
    avisarFalhaDoBanco("consultar gastos", erro);
    return null;
  }
}

export default async function Inicio() {
  const lista = await buscarLista();
  return (
    <main>
      <h1>Meus gastos</h1>
      <FormularioGasto />
      {lista ? (
        <ListaGastos {...lista} />
      ) : (
        <p role="alert" className="erro">
          Não foi possível carregar os gastos.
        </p>
      )}
    </main>
  );
}
