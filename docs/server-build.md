# Building the headless Unity dedicated server

Claude can't build Unity binaries — Unity Editor isn't headless on the dev
loop. Run these steps once on your workstation; the output feeds into
`gameserver/Dockerfile`.

## Prerequisites

- Unity Hub + Unity 2022.3 LTS (the patch pinned in `docs/unity-setup.md`).
- The **Linux Dedicated Server Build Support** module installed for that
  Unity version. Add it via Unity Hub → **Installs** → ⋯ → **Add Modules**.

## Build

1. Open the project (`client/`) in Unity.
2. **File → Build Profiles** (Unity 2022.3+) — or **Build Settings** on older
   patches.
3. Click **Add Build Profile** → **Dedicated Server**, name it
   `Linux Dedicated Server`. Set **Target Platform = Linux**, **Architecture = x86_64**.
4. Set the active scenes (`Scenes In Build`) to whatever your gameplay scene
   list is. At minimum the scene that hosts the `NetworkManager` GameObject.
5. **Player Settings** for this profile — set:
   - **Server Build** ✓ (auto-set on the Dedicated Server profile, but
     double-check).
   - **Headless Mode** ✓ (set automatically).
   - **Scripting Backend = IL2CPP**, **Api Compatibility = .NET Standard 2.1**
     (matches the rest of the project).
6. Click **Build** and choose `gameserver/build/` (relative to the repo
   root) as the output folder.
7. Confirm the output looks like:
   ```
   gameserver/build/
   ├── PropHuntServer.x86_64                    # the binary
   ├── PropHuntServer_Data/                     # game data
   ├── UnityPlayer.so                           # runtime
   └── …                                         # dependencies
   ```
   The exact binary name is whatever you set as **Product Name** in Player
   Settings; if it isn't `PropHuntServer.x86_64` you'll need to set
   `PROPHUNT_SERVER_BIN` when running the container, or rename the file.

## Containerise

From the repo root:

```bash
./gameserver/build.sh gameserver/build/
```

This:
1. Copies the build into `gameserver/build/` (it already is, but the script
   also accepts an external path).
2. Runs `docker build -t prophunt-gameserver:dev gameserver/`.

To smoke-test the image:

```bash
docker run --rm -p 7777:7777/udp prophunt-gameserver:dev
```

The container should boot, the Unity dedicated server should print its
startup log to stdout, and UDP 7777 should accept connections.

## When to rebuild

- Any time game-server code changes (anything under `client/Assets/...`
  that compiles into the server build, including FishNet networked
  behaviours).
- Whenever you bump Unity LTS patch.

CI builds for the dedicated server are out of scope here; Phase 9 wires
them up.
