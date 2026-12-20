import Foundation

/// Valor em reais que a pessoa registrou, com descrição e data.
public struct Gasto: Identifiable, Equatable, Sendable {
    public let id: UUID
    public let centavos: Int
    public let descricao: String
    public let data: Dia
    public let registradoEm: Date

    public init(id: UUID = UUID(), centavos: Int, descricao: String, data: Dia, registradoEm: Date) {
        self.id = id
        self.centavos = centavos
        self.descricao = descricao
        self.data = data
        self.registradoEm = registradoEm
    }
}

/// Um dia do calendário, sem hora: o gasto de hoje continua no mesmo dia se a pessoa mudar de fuso.
public struct Dia: Equatable, Sendable {
    public let ano: Int
    public let mes: Int
    public let dia: Int

    public init(ano: Int, mes: Int, dia: Int) {
        self.ano = ano
        self.mes = mes
        self.dia = dia
    }

    public init(_ instante: Date, fuso: TimeZone = .current) {
        var calendario = Calendar(identifier: .gregorian)
        calendario.timeZone = fuso
        let partes = calendario.dateComponents([.year, .month, .day], from: instante)
        self.init(ano: partes.year ?? 0, mes: partes.month ?? 0, dia: partes.day ?? 0)
    }

    public var texto: String {
        String(format: "%02d/%02d/%04d", dia, mes, ano)
    }
}
