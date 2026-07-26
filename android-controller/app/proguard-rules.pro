# Keep WebView JavaScript bridge methods.
-keepclassmembers class * {
    @android.webkit.JavascriptInterface <methods>;
}

# Preserve the launcher activity and Android component constructors.
-keep public class com.laconfianza.lctremote.MainActivity { public <init>(); }
-keep public class * extends android.app.Activity

# Google Play services and ML Kit publish their own consumer rules.
-dontwarn com.google.mlkit.**
