# Required GitHub Actions secrets

Configure under **Settings → Secrets and variables → Actions** for the repo,
or per-environment under **Settings → Environments → \<env\> → Secrets**.

## Always required

| Secret           | Used by                              | How to obtain                                                                                                                                                                                                                                                                                                                                              |
| ---------------- | ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `UNITY_LICENSE`  | client-ci, gameserver-ci             | Personal license. Run `game-ci/unity-request-activation-file@v2` once locally to download a `Unity_v*.alf`, upload it to <https://license.unity3d.com/manual> to get a `.ulf`, then base64-encode (`base64 -w0 Unity_*.ulf` on Linux, `base64 -i Unity_*.ulf` on macOS) and paste the output as the secret. Pro/Plus users use `UNITY_SERIAL` instead — see <https://game.ci/docs/github/activation>. |
| `UNITY_EMAIL`    | client-ci, gameserver-ci             | The email of the Unity ID that owns the license above.                                                                                                                                                                                                                                                                                                     |
| `UNITY_PASSWORD` | client-ci, gameserver-ci             | The password for that Unity ID.                                                                                                                                                                                                                                                                                                                            |
| `GITHUB_TOKEN`   | gameserver-ci, server-deploy         | Auto-injected by Actions. No setup needed; just make sure the repo has `Settings → Actions → General → Workflow permissions` set to **Read and write** (so we can `docker push` to ghcr.io).                                                                                                                                                              |

## server-deploy (per environment)

| Secret               | Used by         | How to obtain                                                                                                                                                                                                                |
| -------------------- | --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `KUBECONFIG_DEV`     | server-deploy   | base64-encoded kubeconfig for the dev cluster: `cat ~/.kube/config | base64 -w0` (Linux) or `base64 -i ~/.kube/config` (macOS).                                                                                              |
| `KUBECONFIG_STAGING` | server-deploy   | Same, for staging.                                                                                                                                                                                                            |
| `KUBECONFIG_PROD`    | server-deploy   | Same, for prod. Wrap the prod environment with **Settings → Environments → prod → Required reviewers** so deploys need approval.                                                                                              |

## Tablet build (Phase 8 / Phase 9 add-on, not used by current workflows)

When you wire the iOS/Android signed-build path:

| Secret                                | Notes                                                                                                                                                                |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `APPLE_DEVELOPER_TEAM_ID`             | Apple Team ID (10-char string).                                                                                                                                      |
| `APPLE_API_KEY_ID` / `APPLE_API_ISSUER_ID` / `APPLE_API_KEY_BASE64` | App Store Connect API key for Fastlane — see <https://docs.fastlane.tools/app-store-connect-api/>.                                                                  |
| `MATCH_PASSWORD` / `MATCH_GIT_URL`    | Fastlane Match config for shared signing certs.                                                                                                                      |
| `ANDROID_KEYSTORE_BASE64`             | base64-encoded `.keystore` file.                                                                                                                                     |
| `ANDROID_KEYSTORE_PASSWORD` / `ANDROID_KEY_ALIAS` / `ANDROID_KEY_PASSWORD` | Match the values used during keystore creation (`docs/build-tablet.md`).                                                                                              |

## Behaviour when Unity secrets are absent

`client-ci` and `gameserver-ci` each begin with a tiny `secrets-check`
job that reads `UNITY_LICENSE` into env and sets a boolean output.
Downstream jobs (`test`, `build`) carry `needs: secrets-check` plus
`if: needs.secrets-check.outputs.have-license == 'true'`, so:

- **Secrets present**: full pipeline runs — EditMode tests, then matrix
  builds (or the gameserver build).
- **Secrets absent**: `secrets-check` succeeds (it never fails — it
  just reports), downstream jobs are reported as **Skipped** (neutral,
  not red), and the workflow's overall conclusion is **success**.

This keeps the workflow list green-or-skipped on a fresh clone, on
forks where secrets aren't passed, and during the bootstrap window
before someone adds the Unity license. Adding the secrets flips the
gate to `true` on the next commit with no workflow file changes.

## Verification

After adding the four "Always required" secrets, push a commit that
touches `client/` and confirm `client-ci` test job passes. Until then,
both Unity workflows show as ✓ green with their downstream jobs marked
Skipped.
