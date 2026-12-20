import { formatarData, formatarReais, type ListaDeGastos } from "@/lib/gastos";

export function ListaGastos({ gastos, total }: ListaDeGastos) {
  return (
    <section aria-labelledby="titulo-lista">
      <h2 id="titulo-lista">Gastos registrados</h2>
      <p className="total">{`Total: ${formatarReais(total)}`}</p>
      {gastos.length === 0 ? (
        <p>Nenhum gasto registrado</p>
      ) : (
        <ul className="gastos">
          {gastos.map((gasto) => (
            <li key={gasto.id}>
              <span className="descricao">{gasto.descricao}</span>
              <span>{formatarReais(gasto.valor)}</span>
              <time dateTime={gasto.data}>{formatarData(gasto.data)}</time>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
