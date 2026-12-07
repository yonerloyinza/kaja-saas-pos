plugins {
    alias(libs.plugins.multiplatform) apply false
    alias(libs.plugins.application) apply false
    alias(libs.plugins.compose) apply false
    alias(libs.plugins.serialization) apply false
    alias(libs.plugins.sqldelight) apply false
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
                implementation(libs.kotlinx.coroutines.core)
                implementation(libs.kotlinx.serialization.json)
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
            }
        }
        val iosMain by getting {
            dependencies {
                implementation(libs.coil.compose)
            }
        }
    }
}