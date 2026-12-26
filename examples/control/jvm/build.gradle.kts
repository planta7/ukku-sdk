plugins {
    application
    kotlin("jvm") version "2.5.0"
}

repositories { mavenCentral() }

dependencies { implementation("io.ukku:control:0.2.0") }
kotlin { compilerOptions.jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) }
tasks.withType<JavaCompile>().configureEach { options.release.set(17) }
application { mainClass.set(if (project.findProperty("language") == "kotlin") "ProductsKt" else "Products") }
