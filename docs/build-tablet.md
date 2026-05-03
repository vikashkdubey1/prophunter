# Building tablet clients

Both flows assume you've got a working desktop build via Unity, the
`InputActions.inputactions` asset wired up (see `docs/input-actions.md`),
and the Phase 8 touch components on a `TouchControlsCanvas` GameObject in
your gameplay scene.

---

## iOS / iPadOS — App Store / TestFlight

### Prerequisites

- macOS host with Xcode (latest stable for the iOS SDK you're targeting).
- Unity 2022.3 LTS with the **iOS Build Support** module installed
  (Unity Hub → Installs → ⋯ → Add Modules).
- Apple Developer Program membership and a configured Team ID.
- [Fastlane](https://fastlane.tools): `brew install fastlane` (or
  `gem install fastlane`).
- A `Match` repo (private git repo holding signing certs), set up once
  per organisation: `fastlane match init`.

### Unity → Xcode

1. **File → Build Profiles** → select the iOS profile (create one if it
   doesn't exist; **Target Platform = iOS**).
2. **Player Settings** for the iOS profile:
   - **Bundle Identifier** = `com.<your-org>.prophunt` (must match the
     App Store Connect record).
   - **Target minimum iOS Version** = iOS 14.0 (or newer; iPad-only floor
     can be higher).
   - **Target Device** = iPad-Only initially (covers iPadPro / iPadAir
     QualityProfile tiers).
   - **Scripting Backend** = IL2CPP, **Architecture** = ARM64.
3. **Build** → choose an output dir like `client/Builds/ios/`. Unity
   produces an Xcode project there (no `.app` yet).

### Xcode build + Fastlane sign

From the Xcode project dir:

```bash
cd client/Builds/ios/

# One-time: pull/install certs from your Match repo.
fastlane match appstore

# Build a signed .ipa for TestFlight upload.
fastlane gym \
  --workspace Unity-iPhone.xcworkspace \
  --scheme Unity-iPhone \
  --export_method app-store \
  --output_directory ./out

# Upload to TestFlight (needs an API key configured in Fastlane).
fastlane pilot upload --ipa ./out/Unity-iPhone.ipa
```

A `Fastfile` template lives at the root of most teams' iOS projects to
collapse this into `fastlane beta`. CI for this lands in Phase 9.

---

## Android — Play Store internal track / sideload

### Prerequisites

- Unity 2022.3 LTS with the **Android Build Support** module
  (includes OpenJDK + Android SDK + NDK).
- A signing keystore. One-time creation:
  ```bash
  keytool -genkeypair -v \
    -keystore ~/.config/prophunt/upload.keystore \
    -alias prophunt-upload \
    -keyalg RSA -keysize 2048 -validity 10000
  ```
  Store the resulting keystore + password somewhere safe (1Password,
  GitHub Actions secrets, etc. — never commit it).

### Unity build

1. **File → Build Profiles** → select the Android profile (create with
   **Target Platform = Android**).
2. **Player Settings** for the Android profile:
   - **Package Name** = `com.<your-org>.prophunt`.
   - **Minimum API Level** = 26 (Android 8.0; needed for tablet-class
     features and matches Play Store policy floor).
   - **Target API Level** = highest available in your installed SDK.
   - **Scripting Backend** = IL2CPP, **Target Architectures** = ARM64
     (drop ARMv7 — Play Store no longer accepts ARMv7-only on tablets).
3. **Publishing Settings** → **Custom Keystore** ✓ → point at your
   keystore + alias from above; enter the passwords (Unity stores them
   in `ProjectSettings/ProjectSettings.asset` — fine for personal dev,
   but inject via env vars on CI).
4. **Build App Bundle (Google Play)** ✓ — the Play Store requires AABs
   for new tablets/phones.
5. **Build** → choose output `client/Builds/android/prophunt.aab`.

### Verify the AAB

```bash
# Inspect the bundle (shipped with Android Studio's bundletool):
bundletool dump manifest --bundle=client/Builds/android/prophunt.aab

# Generate device-specific APKs and install one to a connected tablet:
bundletool build-apks \
  --bundle=client/Builds/android/prophunt.aab \
  --output=/tmp/prophunt.apks \
  --connected-device

bundletool install-apks --apks=/tmp/prophunt.apks
```

### Upload to Play Console

Manual: Play Console → your app → **Internal testing → Create new
release → Upload** `prophunt.aab`. Roll out to your internal testers.

CI flow (Phase 9): `fastlane supply` posts the AAB to the internal
track on every merge to `main`.

---

## Smoke test on device

After install:

1. Launch the app — `QualityProfile` logs the detected tier on the first
   line of `adb logcat | grep QualityProfile` (Android) or in the Xcode
   console (iOS).
2. Confirm the touch overlay appears (`TouchControlsCanvas` enables only
   when `InputSchemeRouter.IsTouchActive`).
3. Confirm Move responds to the left joystick and Jump/Fire/Transform/
   Taunt buttons trigger the same actions a keyboard does.
4. Rotate the device — `SafeAreaFitter` should keep buttons clear of
   the notch / cutouts.
