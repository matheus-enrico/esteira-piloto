import Nucleo
import SwiftUI

struct TelaInicial: View {
    @Bindable var lista: ListaDeGastos
    @FocusState private var digitando: Bool

    var body: some View {
        NavigationStack {
            Form {
                formulario
                if let gastos = lista.gastos {
                    total
                    registrados(gastos)
                } else {
                    Section {
                        Aviso("Não foi possível abrir os gastos salvos neste aparelho. Feche o app e abra de novo.")
                    }
                }
            }
            .formStyle(.grouped)
            .navigationTitle("Gastos")
        }
        #if os(macOS)
            .frame(minWidth: 380, minHeight: 520)
        #endif
    }

    private var formulario: some View {
        Section {
            campo("Valor em reais", texto: $lista.valor, aviso: lista.avisoDoValor)
                #if os(iOS)
                    .keyboardType(.decimalPad)
                #endif
            campo("Descrição", texto: $lista.descricao, aviso: lista.avisoDaDescricao)
            Button("Registrar gasto", action: registrar)
            if let aviso = lista.avisoAoGuardar { Aviso(aviso) }
        }
    }

    private var total: some View {
        Section {
            HStack {
                Text("Total")
                Spacer()
                Text(lista.total).accessibilityIdentifier("total")
            }
            .font(.title3.bold())
        }
    }

    private func registrados(_ gastos: [Gasto]) -> some View {
        Section {
            if gastos.isEmpty {
                Text("Nenhum gasto registrado")
            }
            ForEach(gastos) { LinhaDoGasto(gasto: $0) }
        }
    }

    @ViewBuilder
    private func campo(_ nome: String, texto: Binding<String>, aviso: String?) -> some View {
        VStack(alignment: .leading) {
            Text(nome).accessibilityHidden(true)
            // Com o nome no próprio campo, o Mac o lê duas vezes; sem accessibilityLabel, o iPhone não o lê.
            TextField(text: texto) { EmptyView() }
                .labelsHidden()
                .accessibilityLabel(nome)
                .textFieldStyle(.roundedBorder)
                .autocorrectionDisabled()
                .focused($digitando)
                .onSubmit(registrar)
        }
        if let aviso { Aviso(aviso) }
    }

    private func registrar() {
        digitando = false
        lista.registrar()
    }
}

private struct LinhaDoGasto: View {
    let gasto: Gasto

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(gasto.descricao).accessibilityIdentifier("descrição do gasto")
            HStack {
                Text(gasto.data.texto).accessibilityIdentifier("data do gasto")
                Spacer()
                Text(Reais.texto(centavos: Decimal(gasto.centavos))).accessibilityIdentifier("valor do gasto")
            }
        }
        .font(.headline)
    }
}

private struct Aviso: View {
    let texto: String

    init(_ texto: String) {
        self.texto = texto
    }

    var body: some View {
        Label(texto, systemImage: "exclamationmark.triangle")
            .bold()
    }
}

#Preview {
    TelaInicial(lista: ListaDeGastos(guarda: GuardaDeGastosNoAparelho(teste: "previa")))
}
