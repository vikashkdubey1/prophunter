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

## 7. Prop layer + Registry (Phase 3)

Phase 3 ships the prop-transform and combat scripts. Two pieces of authoring data live in Unity (created by hand, since Claude can't author `.asset` files):

### 7a. "Prop" layer

1. **Edit → Project Settings → Tags and Layers** → expand **Layers**.
2. In the first empty **User Layer** slot (e.g. User Layer 6), type `Prop`. Save.
3. Every world-prop GameObject the player can transform into (and any scenery you want hunters to be penalised for shooting) goes on this layer.

### 7b. Sample PropDefinition asset

1. **Project window** → `Assets/_Project/` → right-click → **Create → PropHunt → Prop Definition**. Name it e.g. `Crate.asset` and put it under `Assets/_Project/Art/Props/` (create the folder).
2. Fill in:
   - **Id** — unique integer (e.g. `1`).
   - **Display Name** — short label.
   - **Mesh** — the prop's mesh.
   - **Material** — the prop's material.
   - **Scale** — usually `(1, 1, 1)`.
   - **Health Multiplier** — defaults to `1.0`.
3. Repeat for each prop the design wants to ship.

### 7c. PropRegistry asset (must be in Resources)

1. **Project window** → right-click `Assets/_Project/Resources/Registries/` → **Create → PropHunt → Prop Registry**. Name it **exactly** `PropRegistry.asset` (path matters — `PropRegistry.cs` loads it via `Resources.Load<PropRegistry>("Registries/PropRegistry")`).
2. Drag every `PropDefinition` you authored in 7b into the registry's **Props** list.

### 7d. World props

For each prop a player can transform into:

1. Place a GameObject in the level with a Collider, on the `Prop` layer.
2. Add the **PropTarget** component (Phase 3 script). Set its **Prop Id** to match a `PropDefinition.Id` in the registry.

### 7e. Player components for combat

When you extend the Player prefab from §6 to support combat:

- Add the **Health** component (server-authoritative, `IDamageable`).
- Add **HitscanWeapon** + assign a **WeaponConfig** asset (created via **Create → PropHunt → Weapon Config**) and the player's first-person/firing camera.
- Optionally add **PropTransformController** if every player can transform; otherwise it's enabled per-role in a later phase.

## 8. Verify

- Open the project in Unity → Console should show **zero compile errors** after FishNet and Input System finish importing.
- All marker classes from Phase 1 (minus `MovementMarker.cs`, `PropTransformMarker.cs`, `CombatMarker.cs`, `MatchFlowMarker.cs` — replaced by real code) should be visible under `Assets/_Project/Code/...`.
- `Assets/_Project/Code/PropHunt.asmdef` shows one assembly named `PropHunt` with `FishNet.Runtime` referenced (no longer red).
- The Phase 2 scripts (`PlayerInput.cs`, `MoveData.cs`, `ReconcileData.cs`, `PropHuntMovement.cs`) and Phase 3 scripts (`PropDefinition.cs`, `PropRegistry.cs`, `PropTarget.cs`, `PropTransformController.cs`, `WeaponConfig.cs`, `IDamageable.cs`, `Health.cs`, `HitscanWeapon.cs`, `MatchState.cs`) all compile cleanly under that same assembly.
- **Window → General → Test Runner** → **EditMode** → run all. The two `PropRegistryTests` cases should pass green.

If any of those fail, stop and fix before moving to the next phase.
