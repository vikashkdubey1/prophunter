# Unity setup

Manual steps to bring up the Unity client. Claude Code can't drive Unity Hub, so do these once locally.

## 1. Install Unity Hub + Unity 2022.3 LTS

1. Download **Unity Hub** from <https://unity.com/download>.
2. In Unity Hub → **Installs** → **Install Editor** → pick the **2022.3 LTS** stream.
3. **Pin this exact patch:** `2022.3.50f1`. If 50f1 isn't available, pick the closest later 2022.3 LTS patch and update this file (and the README) to match — everyone on the team must use the same patch.
4. Modules to include during install:
   - **macOS Build Support (IL2CPP)** — required for Mac standalone builds.
   - **Windows Build Support (IL2CPP)** — required for Windows standalone builds.
   - **Linux Build Support (IL2CPP)** — required for the headless dedicated server image (`gameserver/`).
   - **Android Build Support** (with OpenJDK + Android SDK + NDK) — for Android tablet builds.
   - **iOS Build Support** — for iPadOS builds.

## 2. Create the Unity project at `client/`

> The `client/` folder already exists in this repo with `Assets/_Project/...` scaffolding. Don't delete it — point Unity Hub at it.

1. Unity Hub → **Projects** → **Open** → select the `client/` folder.
2. If Hub asks "this folder is not a Unity project, create one?", say **yes** and pick the **3D (URP)** template. Project name: `prophunt-client`. Project location: the parent of `client/` (so the `client/` folder itself becomes the project root).
3. Wait for the first import to finish (a few minutes — Unity creates `Library/`, `Packages/`, `ProjectSettings/`, etc.).

You should now see `client/Assets/_Project/Code/...` populated with the marker `.cs` files that Phase 1 created.

## 3. Install FishNet via OpenUPM

[OpenUPM](https://openupm.com/) is the simplest path. The CLI requires Node.js.

```bash
# one-time install of the OpenUPM CLI
npm install -g openupm-cli

# from the client/ folder
cd client
openupm add com.firstgeargames.fishnet
```

This edits `client/Packages/manifest.json` to add the FishNet scoped registry and dependency. Commit that change.

If you can't use the CLI, edit `client/Packages/manifest.json` by hand — add to `scopedRegistries`:

```json
{
  "name": "package.openupm.com",
  "url": "https://package.openupm.com",
  "scopes": ["com.firstgeargames.fishnet"]
}
```

…and add `"com.firstgeargames.fishnet": "<latest-version>"` to `dependencies`.

Alternative: install the free FishNet from the Unity Asset Store. OpenUPM is preferred because the version is locked in `manifest.json` (reproducible across machines).

> **Heads-up:** until FishNet is installed, `client/Assets/_Project/Code/PropHunt.asmdef` will report a missing reference to `FishNet.Runtime` in the Unity console. That's expected and resolves the moment OpenUPM finishes the import.

## 4. Project Settings

Open **Edit → Project Settings** and set:

### Player

- **Other Settings → Configuration → Api Compatibility Level**: `.NET Standard 2.1`

### Editor

- **Asset Serialization → Mode**: `Force Text` (required for diff-able assets in git).
- **Version Control → Mode**: `Visible Meta Files` (required so `.meta` files are tracked).

Both are mandatory for the repo to round-trip cleanly through git.

## 5. `client/.gitignore`

Already created at `client/.gitignore` (Unity-specific ignores scoped to the client workspace, in addition to the repo-root `.gitignore`). Don't ignore `.meta` files — Unity needs them and the Version Control setting above makes sure they're text.

## 6. Player prefab (Phase 2)

Phase 2 ships the C# scripts for client-predicted, server-reconciled movement. Wire them into a Unity prefab manually.

### 6a. Input Actions asset

1. **Project window** → `Assets/_Project/Settings/` → right-click → **Create → Input Actions**. Name it `PlayerInput.inputactions`.
2. Open the asset and create one Action Map (e.g. `Player`) with three actions:
   - `Move` — Action type **Value**, Control type **Vector2**. Add a 2D Vector composite bound to WASD; add Left Stick on a Gamepad.
   - `Jump` — Action type **Button**. Bind to Space and Gamepad South Button.
   - `Sprint` — Action type **Button**. Bind to Left Shift and Gamepad Left Stick Press.
3. Save the asset.

### 6b. Player prefab

1. **Hierarchy** → right-click → **3D Object → Capsule**. Rename to `Player`.
2. Add components:
   - **Rigidbody** — Mass 1, Use Gravity ✓, Interpolate = **Interpolate**, Collision Detection = **Continuous Dynamic**, Constraints → Freeze Rotation **X** and **Z**.
   - **NetworkObject** (FishNet).
   - **PropHuntMovement** (the script from this phase).
   - **PlayerInput** (the script from this phase). Drag `PlayerInput.inputactions` into its **Actions** slot.
3. Drag the `Player` GameObject into `Assets/_Project/Prefabs/Player/` to make it a prefab.
4. Delete the scene instance — spawning is handled by the network manager later.

### 6c. Physics + prediction

FishNet Prediction v2 takes over physics stepping. On the GameObject hosting your `NetworkManager`:

- Add a **PredictionManager** component (if not auto-added).
- Set its **Physics Mode** to **TimeManager** (not **Unity**) so `Physics.Simulate` is driven on the network tick. Without this, Rigidbody-based prediction will drift.

Spawning the prefab through a `NetworkManager`/`PlayerSpawner` is out of scope for Phase 2 — covered in a later phase.

## 7. Verify

- Open the project in Unity → Console should show **zero compile errors** after FishNet finishes importing.
- All marker classes from Phase 1 (minus `MovementMarker.cs`, which Phase 2 deletes) should be visible under `Assets/_Project/Code/...`.
- `Assets/_Project/Code/PropHunt.asmdef` should show in the inspector as one assembly named `PropHunt` with `FishNet.Runtime` listed under **Assembly Definition References** (no longer red).
- The four Phase 2 scripts (`PlayerInput.cs`, `MoveData.cs`, `ReconcileData.cs`, `PropHuntMovement.cs`) compile cleanly under the same assembly.

If any of those fail, stop and fix before moving to the next phase.
