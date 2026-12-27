plugins {
    application
    kotlin("jvm") version "2.5.0"
}

repositories {
    mavenCentral()
}

dependencies {
    implementation("io.ukku:runtime:0.3.0")
}

java {
    sourceCompatibility = JavaVersion.VERSION_17
    targetCompatibility = JavaVersion.VERSION_17
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
    }
}

application {
    mainClass.set("Inventory")
}

val exportChecks = sourceSets.create("exportChecks") {
    compileClasspath += sourceSets.main.get().output
    runtimeClasspath += sourceSets.main.get().output
}
configurations[exportChecks.implementationConfigurationName].extendsFrom(configurations.implementation.get())

val checkExamples = tasks.register<JavaExec>("checkExamples") {
    classpath = exportChecks.runtimeClasspath
    mainClass.set("ExportChecksKt")
}

tasks.check {
    dependsOn(checkExamples)
}
