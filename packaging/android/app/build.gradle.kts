plugins {
    id("com.android.application")
}

val appVersionName: String = (project.findProperty("versionName") as String?) ?: "1.2.0"
val appVersionCode: Int = ((project.findProperty("versionCode") as String?)?.toIntOrNull()) ?: 120

android {
    namespace = "fun.raagnix.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "fun.raagnix.app"
        minSdk = 24
        targetSdk = 35
        versionCode = appVersionCode
        versionName = appVersionName
    }

    signingConfigs {
        create("release") {
            val ks = System.getenv("ANDROID_KEYSTORE")
            if (!ks.isNullOrBlank()) {
                storeFile = file(ks)
                storePassword = System.getenv("ANDROID_STORE_PASSWORD") ?: "raagnix"
                keyAlias = System.getenv("ANDROID_KEY_ALIAS") ?: "raagnix"
                keyPassword = System.getenv("ANDROID_KEY_PASSWORD") ?: "raagnix"
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            val ks = System.getenv("ANDROID_KEYSTORE")
            signingConfig = if (!ks.isNullOrBlank()) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    implementation("androidx.media3:media3-exoplayer:1.5.0")
}
