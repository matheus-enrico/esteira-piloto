import Foundation
import SwiftData

enum EsquemaV1: VersionedSchema {
    static let versionIdentifier = Schema.Version(1, 0, 0)
    static var models: [any PersistentModel.Type] { [Visita.self] }

    @Model
    final class Visita {
        var quando: Date

        init(quando: Date) {
            self.quando = quando
        }
    }
}

enum Plano: SchemaMigrationPlan {
    static var schemas: [any VersionedSchema.Type] { [EsquemaV1.self] }
    static var stages: [MigrationStage] { [] }
}

enum Dados {
    static func abrir(_ configuracao: ModelConfiguration) throws -> ModelContainer {
        try ModelContainer(for: EsquemaV1.Visita.self, migrationPlan: Plano.self, configurations: configuracao)
    }

    #if DEBUG
        static func exemplo(_ contexto: ModelContext) {
            contexto.insert(EsquemaV1.Visita(quando: .now))
        }
    #endif
}
