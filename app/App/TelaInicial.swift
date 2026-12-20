import Nucleo
import SwiftUI

struct TelaInicial: View {
    var body: some View {
        VStack(spacing: 8) {
            Text("Projeto novo")
                .font(.largeTitle)
            Text(Saudacao.texto(hora: Calendar.current.component(.hour, from: .now)))
        }
        .padding()
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

#Preview {
    TelaInicial()
}
