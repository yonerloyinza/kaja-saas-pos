plugins {
    alias(libs.plugins.multiplatform)
    alias(libs.plugins.application) apply false
    alias(libs.plugins.compose) apply false
    alias(libs.plugins.serialization)
}

kotlin {
    jvmToolchain(17)

    val iosTarget = when {
        targets.containsKey(iosTargetName) -> {
            targets.get(iosTargetName)
        }
        targets.containsKey(iosSimulatorTargetName) -> {
            targets.get(iosSimulatorTargetName)
        }
        else -> {
            throw GradleException("No iOS target found")
        }
    }

    iosTarget.apply {
        binaries.framework {
            baseName = "shared"
            isStatic = true
        }
    }

    androidTarget {
        compilations.all {
            kotlinOptions {
                jvmTarget = "17"
                allWarningsAsErrors = false
            }
        }
    }

    sourceSets {
        val commonMain by getting {
            dependencies {
                implementation(libs.androidx.core.ktx)
                implementation(libs.ktor.client.core)
                implementation(libs.ktor.client.content.negotiation)
                implementation(libs.ktor.serialization.json)
                implementation(libs.ktor.client.cio)
                implementation(libs.kotlinx.coroutines.core)
                implementation(libs.kotlinx.serialization.json)
                implementation(libs.kotlinx.crypto.core)
                implementation(libs.compose.runtime)
                implementation(libs.compose.foundation)
                implementation(libs.compose.material)
                implementation(libs.compose.ui)
                implementation(libs.material3)
                implementation(libs.coil.compose)
            }
        }
        val androidMain by getting {
            dependencies {
                implementation(libs.androidx.activity.compose)
                implementation(libs.jmdns)
                implementation(libs.ktor.server.core)
                implementation(libs.ktor.server.ktor.io)
            }
        }
        val iosMain by getting {
            dependencies {
                implementation(libs.coil.compose)
            }
        }
    }
}
