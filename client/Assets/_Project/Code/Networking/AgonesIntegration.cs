// AgonesIntegration is a no-op unless the Agones Unity SDK is installed
// AND the AGONES_PRESENT scripting define symbol is set. To wire it up:
//
//   1. Install the package via Package Manager → Add from git URL:
//        https://github.com/googleforgames/agones.git?path=/sdks/unity#release-1.43
//      (use the latest release tag).
//   2. Project Settings → Player → Other Settings → Scripting Define
//      Symbols → add  AGONES_PRESENT
//
// See deploy/k8s/README.md for the rest of the Agones plumbing.

#if AGONES_PRESENT
using Agones;
#endif

using FishNet.Object;
using PropHunt.Gameplay.MatchFlow;
using UnityEngine;

namespace PropHunt.Networking
{
    /// <summary>
    /// Bridge between the headless Unity dedicated server and its Agones
    /// sidecar. Server-only: every Agones call short-circuits when the
    /// process isn't running with -batchmode (i.e. the editor / a client).
    ///
    /// Lifecycle on a headless server:
    ///   1. Awake — instantiate the Agones SDK MonoBehaviour, fire-and-
    ///      forget Connect, start the 2 s health-ping loop.
    ///   2. OnStartServer — call SDK.Ready() once. By the time FishNet
    ///      spawns this NetworkBehaviour on the server the ServerManager
    ///      has already started.
    ///   3. Each health tick also polls MatchState.Phase; when it reaches
    ///      MatchPhase.MatchEnd we call SDK.Shutdown() exactly once so the
    ///      Agones controller can recycle the GameServer pod.
    ///
    /// All SDK calls are fire-and-forget. They return Task&lt;bool&gt;,
    /// errors are logged, and nothing in this script blocks the game loop.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class AgonesIntegration : NetworkBehaviour
    {
        [SerializeField] private float _healthIntervalSeconds = 2f;

        private bool _isHeadless;
        private bool _readyCalled;
        private bool _shutdownCalled;
        private MatchState _matchState;

#if AGONES_PRESENT
        private AgonesSdk _sdk;
#endif

        private void Awake()
        {
            _isHeadless = Application.isBatchMode;
            if (!_isHeadless) return;

#if AGONES_PRESENT
            _sdk = GetComponent<AgonesSdk>();
            if (_sdk == null) _sdk = gameObject.AddComponent<AgonesSdk>();
            ConnectAndStartHealth();
#else
            Debug.LogWarning("[AgonesIntegration] AGONES_PRESENT not defined; Agones calls skipped. " +
                             "Install the Agones Unity SDK and add AGONES_PRESENT to Scripting Define Symbols.");
            // Still tick a no-op health loop so MatchEnd polling runs and
            // the script's lifecycle behaves the same in non-Agones dev
            // builds.
            InvokeRepeating(nameof(TickHealth), _healthIntervalSeconds, _healthIntervalSeconds);
#endif
        }

        public override void OnStartServer()
        {
            if (!_isHeadless) return;
            CallReadyOnce();
        }

        public override void OnStopServer()
        {
            if (!_isHeadless) return;
            CancelInvoke();
        }

#if AGONES_PRESENT
        // async void is the right tool here: Awake / Invoke can't await,
        // and we explicitly want fire-and-forget with logged errors.
        private async void ConnectAndStartHealth()
        {
            try
            {
                bool ok = await _sdk.Connect();
                if (!ok) Debug.LogError("[AgonesIntegration] Connect() returned false");
            }
            catch (System.Exception e)
            {
                Debug.LogError("[AgonesIntegration] Connect: " + e.Message);
            }
            InvokeRepeating(nameof(TickHealth), _healthIntervalSeconds, _healthIntervalSeconds);
        }
#endif

        private async void CallReadyOnce()
        {
            if (_readyCalled) return;
            _readyCalled = true;
#if AGONES_PRESENT
            try { await _sdk.Ready(); }
            catch (System.Exception e) { Debug.LogError("[AgonesIntegration] Ready: " + e.Message); }
#else
            await System.Threading.Tasks.Task.CompletedTask;
#endif
        }

        private async void TickHealth()
        {
#if AGONES_PRESENT
            try { await _sdk.Health(); }
            catch (System.Exception e) { Debug.LogWarning("[AgonesIntegration] Health: " + e.Message); }
#else
            await System.Threading.Tasks.Task.CompletedTask;
#endif

            // Piggy-back match-end detection on the same tick so we don't
            // need a second timer.
            CheckMatchEnd();
        }

        private void CheckMatchEnd()
        {
            if (_shutdownCalled) return;
            if (_matchState == null) _matchState = FindObjectOfType<MatchState>();
            if (_matchState == null) return;
            if (_matchState.Phase != MatchPhase.MatchEnd) return;
            CallShutdownOnce();
        }

        private async void CallShutdownOnce()
        {
            if (_shutdownCalled) return;
            _shutdownCalled = true;
#if AGONES_PRESENT
            try { await _sdk.Shutdown(); }
            catch (System.Exception e) { Debug.LogError("[AgonesIntegration] Shutdown: " + e.Message); }
#else
            await System.Threading.Tasks.Task.CompletedTask;
#endif
        }
    }
}
