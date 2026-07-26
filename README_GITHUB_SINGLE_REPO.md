# Single Git repository upload

1. Extract the complete ZIP.
2. Upload the **contents** of the extracted directory to the repository root.
3. Run `Actions -> Build Dexk Windows and Android`.
4. For permanent Android updates, configure the Android keystore secrets.
5. For trusted Windows distribution, configure the Texiol Authenticode certificate secrets.
6. Push tag `v1.3.1` to publish raw EXE/APK/AAB files as GitHub Release assets.

There is no relay job or relay server in v1.3.1.
