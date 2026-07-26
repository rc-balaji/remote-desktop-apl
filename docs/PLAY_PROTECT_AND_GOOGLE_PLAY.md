# Google Play packaging — controller-only Android app

The Android package only controls a receiving Windows PC. It does not share the phone screen and does not expose an Android remote-control host.

The manifest does not declare AccessibilityService, MediaProjection, screen-capture foreground services, camera permission, install-packages permission, overlay permission, or background startup.

Use the `.aab` with a permanent signing key for Google Play Internal Testing. Keep the same signing key for all future updates.
