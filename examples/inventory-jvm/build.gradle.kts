plugins {
    application
    kotlin("jvm") version "2.5.0"
}

repositories { mavenCentral() }

dependencies { implementation("io.ukku:runtime:0.1.0") }
kotlin { compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) }
tasks.withType<JavaCompile>().configureEach { options.release.set(17) }
application { mainClass.set(if (project.findProperty("language") == "kotlin") "InventoryKt" else "Inventory") }

val exportChecks = sourceSets.create("exportChecks")
dependencies {
    add(exportChecks.implementationConfigurationName, sourceSets["main"].output)
}
configurations[exportChecks.implementationConfigurationName].extendsFrom(configurations.implementation.get())

val checkExports = tasks.register<JavaExec>("checkExports") {
    classpath = exportChecks.runtimeClasspath
    mainClass.set("ExportChecksKt")
}
tasks.check { dependsOn(checkExports) }
