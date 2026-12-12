plugins {
    id("com.android.application") version "8.7.2"
    id("org.jetbrains.kotlin.android") version "2.0.21"
    id("org.jetbrains.kotlin.plugin.serialization") version "2.0.21"
}

android {
    namespace = "com.myapp.agent"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.myapp.agent"
        minSdk = 30
        targetSdk = 34
        versionCode = 1
        versionName = "0.1.0"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        ndk {
            abiFilters += listOf("arm64-v8a", "armeabi-v7a")
        }

        externalNativeBuild {
            cmake {
                // Host/app builds link a stub firmware target so NDK configure succeeds.
                // Product firmware trees select exactly one SoC via -DFW_TARGET_*=ON.
                arguments += listOf(
                    "-DANDROID_STL=c++_shared",
                    "-DFW_ANDROID_APP_BUILD=ON",
                )
            }
        }

        buildConfigField("String", "INGESTION_API_URL", "\"https://api.example.invalid\"")
    }

    externalNativeBuild {
        cmake {
            path = file("src/main/cpp/CMakeLists.txt")
            version = "3.22.1"
        }
    }

    buildFeatures {
        buildConfig = true
    }

    flavorDimensions += "channel"
    productFlavors {
        create("production") {
            dimension = "channel"
            buildConfigField("boolean", "RESEARCH_INJECTION", "false")
            buildConfigField("String", "LAB_BRIDGE_SECRET", "\"unset\"")
        }
        create("research") {
            dimension = "channel"
            applicationIdSuffix = ".research"
            versionNameSuffix = "-research"
            buildConfigField("boolean", "RESEARCH_INJECTION", "true")
            // Override at build time: -PLAB_BRIDGE_SECRET=...
            val labSecret = (project.findProperty("LAB_BRIDGE_SECRET") as String?) ?: "unset"
            buildConfigField("String", "LAB_BRIDGE_SECRET", "\"$labSecret\"")
        }
    }


    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }

    packaging {
        resources.excludes += setOf("/META-INF/{AL2.0,LGPL2.1}")
        // Allow the Rust cdylib (mock / exploit) shipped via jniLibs.
        jniLibs {
            useLegacyPackaging = true
        }
    }

    testOptions {
        unitTests.isIncludeAndroidResources = true
    }

    sourceSets {
        getByName("main") {
            // jniLibs populated by cargoNdkBuild (libagent_delivery.so per ABI)
            jniLibs.srcDirs("src/main/jniLibs")
        }
    }
}

// ---------------------------------------------------------------------------
// Style A: cargo-ndk builds the agent-delivery cdylib for Android ABIs and
// drops the .so files into src/main/jniLibs/<abi>/. delivery_jni.c then
// dlopen()s the path supplied by the registry (which may point at the
// packaged nativeLibraryDir copy or a downloaded exploit .so).
//
// Requires: cargo, cargo-ndk (cargo install cargo-ndk), ANDROID_NDK_HOME.
// Skip gracefully when the toolchain is absent so host-only builds still work.
// ---------------------------------------------------------------------------

val agentDeliveryDir = rootProject.projectDir.resolve("../agent-delivery")
val jniLibsDir = project.layout.projectDirectory.dir("src/main/jniLibs")

fun cargoNdkAvailable(): Boolean {
    val cargo = Runtime.getRuntime().exec(arrayOf("sh", "-c", "command -v cargo"))
    cargo.waitFor()
    if (cargo.exitValue() != 0) return false
    val ndk = Runtime.getRuntime().exec(arrayOf("sh", "-c", "command -v cargo-ndk || cargo ndk --help >/dev/null 2>&1"))
    ndk.waitFor()
    return ndk.exitValue() == 0
}

tasks.register<Exec>("cargoNdkBuild") {
    group = "build"
    description = "Build agent-delivery cdylib for Android ABIs via cargo-ndk"
    workingDir = agentDeliveryDir
    // Output layout from cargo-ndk -o: <out>/<abi>/libagent_delivery.so
    val outDir = jniLibsDir.asFile
    commandLine(
        "cargo", "ndk",
        "-t", "arm64-v8a",
        "-t", "armeabi-v7a",
        "-o", outDir.absolutePath,
        "build", "--release",
    )
    onlyIf {
        val ok = agentDeliveryDir.resolve("Cargo.toml").exists() && cargoNdkAvailable()
        if (!ok) {
            logger.warn(
                "cargoNdkBuild skipped: need cargo + cargo-ndk and " +
                    "${agentDeliveryDir}/Cargo.toml (set ANDROID_NDK_HOME)"
            )
        }
        ok
    }
    doFirst {
        outDir.mkdirs()
    }
}


// Discover every crate under agent-delivery/exploits/*/Cargo.toml with crate-type cdylib
// and build them into jniLibs. Also stage copies under src/main/assets/exploits/<abi>/
// so the app can extract to filesDir/exploits for registry so_path values.
val exploitsRoot = rootProject.projectDir.resolve("../agent-delivery/exploits")
val exploitsStageDir = project.layout.projectDirectory.dir("src/main/assets/exploits")

fun discoverExploitCrates(): List<File> {
    val root = exploitsRoot
    if (!root.isDirectory) return emptyList()
    return root.listFiles()
        ?.filter { it.isDirectory && !it.name.startsWith("_") && it.resolve("Cargo.toml").exists() }
        ?.toList()
        ?: emptyList()
}

tasks.register("cargoNdkExploits") {
    group = "build"
    description = "Build all agent-delivery/exploits/* cdylibs for Android ABIs into jniLibs + assets stage"
    onlyIf { cargoNdkAvailable() && exploitsRoot.isDirectory }
    doLast {
        val outDir = jniLibsDir.asFile
        outDir.mkdirs()
        val stage = exploitsStageDir.asFile
        stage.mkdirs()
        val crates = discoverExploitCrates()
        if (crates.isEmpty()) {
            logger.warn("cargoNdkExploits: no crates under ${exploitsRoot}")
            return@doLast
        }
        crates.forEach { crateDir ->
            logger.lifecycle("cargo-ndk exploit: ${crateDir.name}")
            providers.exec {
                workingDir = crateDir
                commandLine(
                    "cargo", "ndk",
                    "-t", "arm64-v8a",
                    "-t", "armeabi-v7a",
                    "-o", outDir.absolutePath,
                    "build", "--release",
                )
            }.result.get().assertNormalExitValue()
            // Stage per-ABI copies under assets/exploits/<abi>/<libname>.so
            listOf("arm64-v8a", "armeabi-v7a").forEach { abi ->
                val abiOut = outDir.resolve(abi)
                if (!abiOut.isDirectory) return@forEach
                abiOut.listFiles()?.filter { it.name.endsWith(".so") }?.forEach { so ->
                    val destDir = stage.resolve(abi)
                    destDir.mkdirs()
                    so.copyTo(destDir.resolve(so.name), overwrite = true)
                }
            }
        }
    }
}

tasks.named("preBuild").configure {
    dependsOn("cargoNdkBuild")
    dependsOn("cargoNdkExploits")
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("androidx.security:security-crypto:1.1.0-alpha06")
    implementation("androidx.work:work-runtime-ktx:2.9.1")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.7.3")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")

    testImplementation("junit:junit:4.13.2")
    testImplementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.9.0")
    testImplementation("org.mockito:mockito-core:5.14.2")
    testImplementation("org.mockito.kotlin:mockito-kotlin:5.4.0")
    testImplementation("org.robolectric:robolectric:4.13")

    androidTestImplementation("androidx.test.ext:junit:1.2.1")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.6.1")
}
