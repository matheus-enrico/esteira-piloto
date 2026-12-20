import Foundation
import Nucleo
import Testing

/// O disco do aparelho, que pode falhar.
private final class DiscoSimulado: GuardaDeGastos {
    struct Falha: Error {}
    var guardados: [Gasto] = []
    var falhaAoListar = false
    var falhaAoGuardar = false

    func listar() throws -> [Gasto] {
        if falhaAoListar { throw Falha() }
        return guardados
    }

    func guardar(_ gasto: Gasto) throws {
        if falhaAoGuardar { throw Falha() }
        guardados.append(gasto)
    }
}

private func gasto(_ centavos: Int, _ descricao: String, segundo: Double) -> Gasto {
    Gasto(
        centavos: centavos, descricao: descricao, data: Dia(ano: 2026, mes: 12, dia: 20),
        registradoEm: Date(timeIntervalSince1970: segundo))
}

@MainActor
struct ListaDeGastosTests {
    private let disco = DiscoSimulado()

    @Test("registra o gasto com a data de hoje e limpa o formulário")
    func registra() throws {
        let agora = Date(timeIntervalSince1970: 1_797_768_000)
        let lista = ListaDeGastos(guarda: disco, agora: { agora })
        lista.valor = "12,50"
        lista.descricao = "  Mercado "
        lista.registrar()

        let registrado = try #require(lista.gastos?.first)
        #expect(registrado.centavos == 1250)
        #expect(registrado.descricao == "Mercado")
        #expect(registrado.data == Dia(agora))
        #expect(disco.guardados == [registrado])
        #expect(lista.total == "R$\u{A0}12,50")
        #expect(lista.valor.isEmpty && lista.descricao.isEmpty)
    }

    @Test("mostra do registro mais recente ao mais antigo")
    func ordena() {
        disco.guardados = [gasto(1, "b", segundo: 2), gasto(1, "c", segundo: 3), gasto(1, "a", segundo: 1)]
        #expect(ListaDeGastos(guarda: disco).gastos?.map(\.descricao) == ["c", "b", "a"])
    }

    @Test("sem gastos, o total é zero")
    func vazia() {
        let lista = ListaDeGastos(guarda: disco)
        #expect(lista.gastos == [])
        #expect(lista.total == "R$\u{A0}0,00")
    }

    @Test("soma valores enormes sem travar")
    func somaEnorme() {
        disco.guardados = [gasto(.max, "a", segundo: 1), gasto(.max, "b", segundo: 2)]
        #expect(ListaDeGastos(guarda: disco).total == "R$\u{A0}184.467.440.737.095.516,14")
    }

    @Test("avisa os dois campos errados de uma vez e não registra")
    func avisaOsDoisCampos() {
        let lista = ListaDeGastos(guarda: disco)
        lista.valor = "0"
        lista.descricao = " \n "
        lista.registrar()
        #expect(lista.avisoDoValor == "O valor deve ser maior que zero e ter no máximo duas casas decimais.")
        #expect(lista.avisoDaDescricao == "A descrição é obrigatória.")
        #expect(disco.guardados.isEmpty)
        #expect(lista.valor == "0")
    }

    @Test("se não conseguir guardar, avisa, não lista e mantém o que foi digitado")
    func falhaAoGuardar() {
        let lista = ListaDeGastos(guarda: disco)
        disco.falhaAoGuardar = true
        lista.valor = "5"
        lista.descricao = "Café"
        lista.registrar()
        #expect(lista.avisoAoGuardar == "Não foi possível guardar o gasto. Tente de novo.")
        #expect(lista.gastos == [])
        #expect(lista.valor == "5" && lista.descricao == "Café")

        disco.falhaAoGuardar = false
        lista.registrar()
        #expect(lista.avisoAoGuardar == nil)
        #expect(lista.gastos?.count == 1)
    }

    @Test("se os dados não abrirem, não finge que a lista está vazia")
    func falhaAoListar() {
        disco.falhaAoListar = true
        #expect(ListaDeGastos(guarda: disco).gastos == nil)
    }

    @Test("permite gastos repetidos com mesmo valor e descrição")
    func gastosRepetidos() throws {
        var instante = 1_797_768_000.0
        let lista = ListaDeGastos(
            guarda: disco,
            agora: {
                instante += 1
                return Date(timeIntervalSince1970: instante)
            })
        lista.valor = "5,50"
        lista.descricao = "Café"
        lista.registrar()
        lista.valor = "5.5"
        lista.descricao = "Café"
        lista.registrar()

        let gastos = try #require(lista.gastos)
        #expect(gastos.count == 2)
        #expect(gastos[0].id != gastos[1].id)
        #expect(gastos[0].registradoEm > gastos[1].registradoEm)
        #expect(gastos.map(\.descricao) == ["Café", "Café"])
        #expect(lista.total == "R$\u{A0}11,00")
    }

    @Test("aceita descrição longa sem cortar")
    func descricaoLonga() throws {
        let longa = String(repeating: "Pão de açúcar e café da manhã ", count: 20).trimmingCharacters(in: .whitespaces)
        let lista = ListaDeGastos(guarda: disco)
        lista.valor = "0,01"
        lista.descricao = "  \(longa)  "
        lista.registrar()

        #expect(try #require(lista.gastos?.first).descricao == longa)
        #expect(lista.total == "R$\u{A0}0,01")
    }

    @Test("tentativa inválida mantém os gastos já registrados e limpa avisos ao corrigir")
    func invalidoMantemExistentesELimpaAvisos() {
        var instante = 1_797_768_000.0
        let lista = ListaDeGastos(
            guarda: disco,
            agora: {
                instante += 1
                return Date(timeIntervalSince1970: instante)
            })
        lista.valor = "10"
        lista.descricao = "Almoço"
        lista.registrar()

        lista.valor = "0"
        lista.descricao = "  "
        lista.registrar()
        #expect(lista.avisoDoValor == "O valor deve ser maior que zero e ter no máximo duas casas decimais.")
        #expect(lista.avisoDaDescricao == "A descrição é obrigatória.")
        #expect(lista.gastos?.map(\.descricao) == ["Almoço"])
        #expect(lista.total == "R$\u{A0}10,00")

        lista.valor = "2,50"
        lista.registrar()
        #expect(lista.avisoDoValor == nil)
        #expect(lista.avisoDaDescricao == "A descrição é obrigatória.")
        #expect(lista.gastos?.map(\.descricao) == ["Almoço"])

        lista.descricao = "Café"
        lista.registrar()
        #expect(lista.avisoDoValor == nil)
        #expect(lista.avisoDaDescricao == nil)
        #expect(lista.gastos?.map(\.descricao) == ["Café", "Almoço"])
        #expect(lista.total == "R$\u{A0}12,50")
    }
}

@Test("o dia é o do fuso em que a pessoa está")
func diaNoFuso() throws {
    let instante = Date(timeIntervalSince1970: 1_767_229_200)  // 2026-01-01 01:00 UTC
    #expect(Dia(instante, fuso: .gmt).texto == "01/01/2026")
    #expect(Dia(instante, fuso: try #require(TimeZone(secondsFromGMT: -3 * 3600))).texto == "31/12/2025")
}
