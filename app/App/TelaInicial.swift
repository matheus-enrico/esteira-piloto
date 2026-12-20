import Nucleo
import SwiftUI

struct TelaInicial: View {
    @State private var estado = EstadoDoServidor(servidor: ServidorDaTela.escolhido())

    var body: some View {
        VStack(spacing: 8) {
            Text("Projeto novo")
                .font(.largeTitle)
            Text(Saudacao.texto(hora: Calendar.current.component(.hour, from: .now)))
            Text(estado.texto)
        }
        .padding()
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .task { await estado.conferir() }
    }
}

#Preview {
    TelaInicial()
}
