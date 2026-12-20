import Nucleo

final class GuardaDeGastosNoAparelho: GuardaDeGastos {
    private var gastos: [Gasto] = []

    init(_ lugar: LugarDosDados) {}

    func listar() throws -> [Gasto] { gastos }

    func guardar(_ gasto: Gasto) throws { gastos.append(gasto) }
}
