# Keep JNI entry points
-keepclasseswithmembernames class * {
    native <methods>;
}
-keep class com.myapp.agent.delivery.** { *; }
-keep class com.myapp.agent.NativeBuffer { *; }
