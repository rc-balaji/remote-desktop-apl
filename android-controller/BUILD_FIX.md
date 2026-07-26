# Android build fix — v0.8.1

## Compilation failure

`IntentIntegrator.QR_CODE_TYPES` is not defined by ZXing Android Embedded 4.3.0.

## Applied change

```java
import com.google.zxing.BarcodeFormat;

integrator.setDesiredBarcodeFormats(BarcodeFormat.QR_CODE.name());
```

The scanner remains restricted to QR codes. The deprecation notes produced by the current activity-result implementation are warnings and do not fail the build.
