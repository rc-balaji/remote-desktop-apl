# Single Git Repository

Upload the contents of this directory to the repository root. Do not nest the project inside another folder.

Run **Actions → Build Windows and Android**. The workflow builds the Windows EXE from `cmd/lctremote` and the Android APK from `android-controller`.

The signed Windows workflow accepts optional certificate secrets through job environment variables, avoiding the invalid direct `secrets.*` step condition that failed in v0.8.1.
