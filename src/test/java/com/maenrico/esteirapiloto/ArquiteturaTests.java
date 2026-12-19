package com.maenrico.esteirapiloto;

import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.noClasses;
import static com.tngtech.archunit.library.Architectures.layeredArchitecture;
import static com.tngtech.archunit.library.GeneralCodingRules.NO_CLASSES_SHOULD_USE_FIELD_INJECTION;

import com.tngtech.archunit.core.importer.ImportOption;
import com.tngtech.archunit.junit.AnalyzeClasses;
import com.tngtech.archunit.junit.ArchTest;
import com.tngtech.archunit.lang.ArchRule;

/** A tabela de memoria/arquitetura.md em forma de teste. Mudou uma, mude a outra. */
@AnalyzeClasses(packagesOf = ArquiteturaTests.class, importOptions = ImportOption.DoNotIncludeTests.class)
class ArquiteturaTests {

    @ArchTest
    static final ArchRule camadas = layeredArchitecture().consideringOnlyDependenciesInLayers()
            .withOptionalLayers(true)
            .layer("controller").definedBy("..controller..")
            .layer("service").definedBy("..service..")
            .layer("repository").definedBy("..repository..")
            .layer("client").definedBy("..client..")
            .layer("config").definedBy("..config..")
            .whereLayer("controller").mayOnlyBeAccessedByLayers("config")
            .whereLayer("service").mayOnlyBeAccessedByLayers("controller", "config")
            .whereLayer("repository").mayOnlyBeAccessedByLayers("service", "config")
            .whereLayer("client").mayOnlyBeAccessedByLayers("service", "config");

    @ArchTest
    static final ArchRule modeloNaoDependeDasCamadas = noClasses().that().resideInAPackage("..model..")
            .should().dependOnClassesThat()
            .resideInAnyPackage("..controller..", "..service..", "..repository..", "..client..", "..config..")
            .allowEmptyShould(true);

    @ArchTest
    static final ArchRule injecaoPeloConstrutor = NO_CLASSES_SHOULD_USE_FIELD_INJECTION.allowEmptyShould(true);
}
