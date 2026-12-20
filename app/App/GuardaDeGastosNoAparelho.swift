import Foundation
import Nucleo
import OSLog
import SwiftData

/// Como o gasto fica guardado no aparelho.
@Model
final class GastoSalvo {
    var identificador: UUID
    var centavos: Int
    var descricao: String
    var ano: Int
    var mes: Int
    var dia: Int
    var registradoEm: Date

    init(_ gasto: Gasto) {
        identificador = gasto.id
        centavos = gasto.centavos
        descricao = gasto.descricao
        ano = gasto.data.ano
        mes = gasto.data.mes
        dia = gasto.data.dia
        registradoEm = gasto.registradoEm
    }

    var gasto: Gasto {
        Gasto(
            id: identificador, centavos: centavos, descricao: descricao, data: Dia(ano: ano, mes: mes, dia: dia),
            registradoEm: registradoEm)
    }
}

final class GuardaDeGastosNoAparelho: GuardaDeGastos {
    private let configuracao: ModelConfiguration
    private var aberto: ModelContext?
    private let diario = Logger(subsystem: "com.maenrico.app", category: "gastos")

    /// Nos testes, `teste` é o nome do arquivo temporário que fica no lugar dos dados da pessoa.
    init(teste: String?) {
        configuracao =
            if let teste {
                ModelConfiguration(url: URL.temporaryDirectory.appending(path: teste), cloudKitDatabase: .none)
            } else {
                ModelConfiguration(cloudKitDatabase: .none)
            }
    }

    func listar() throws -> [Gasto] {
        try anotandoErro("listar") {
            try contexto().fetch(FetchDescriptor<GastoSalvo>()).map(\.gasto)
        }
    }

    func guardar(_ gasto: Gasto) throws {
        try anotandoErro("guardar") {
            let contexto = try contexto()
            contexto.insert(GastoSalvo(gasto))
            do {
                try contexto.save()
            } catch {
                // Sem isto, o gasto recusado pelo disco apareceria na lista e iria junto com o próximo.
                contexto.rollback()
                throw error
            }
        }
    }

    /// Abre os dados no primeiro uso. Se falhar, a próxima chamada tenta de novo.
    private func contexto() throws -> ModelContext {
        if let aberto { return aberto }
        let novo = ModelContext(try ModelContainer(for: GastoSalvo.self, configurations: configuracao))
        novo.autosaveEnabled = false
        aberto = novo
        return novo
    }

    /// A tela avisa a pessoa; a causa fica no diário do sistema.
    private func anotandoErro<Resultado>(_ acao: String, _ fazer: () throws -> Resultado) throws -> Resultado {
        do {
            return try fazer()
        } catch {
            diario.error("Falha ao \(acao, privacy: .public) gastos: \(error)")
            throw error
        }
    }
}
