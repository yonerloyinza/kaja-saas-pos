plugins {
    alias(libs.plugins.multiplatform) apply false
    alias(libs.plugins.application) apply false
}

kotlin {
    iosArm64()
    iosSimulatorArm64()

    binaries {
        executable {
            entryPoint = "org.jetbrains.kotlin.sample.main"
            linkerOpts = list.of(
                "-objc_opts", "-framework Foundation",
                "-objc_opts", "-framework UIKit"
            )
        }
    }

    sourceSets {
        val iosMain by getting {
            dependencies {
                implementation(libs.coil.compose)
            }
        }
    }
}