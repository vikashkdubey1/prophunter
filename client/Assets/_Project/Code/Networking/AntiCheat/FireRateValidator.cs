using FishNet.Object;
using UnityEngine;

namespace PropHunt.Networking.AntiCheat
{
    /// <summary>
    /// Server-only fire-rate observer. <c>HitscanWeapon</c> calls
    /// <see cref="NotifyShotAttempt"/> every time a client requests a
    /// shot; this validator tracks the per-player tick window and flags
    /// shots that arrive sooner than the configured cadence permits.
    ///
    /// Phase 10 is observe-only — the existing server-side cooldown in
    /// <c>HitscanWeapon</c> still gates whether the shot fires. This
    /// validator just records suspicious cadence so telemetry sees it.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class FireRateValidator : NetworkBehaviour
    {
        [Tooltip("Multiplier on the configured min interval. <1 means accept slightly faster shots without flagging.")]
        [SerializeField] private float _intervalTolerance = 0.85f;

        private float _lastShotTime = float.NegativeInfinity;

        public void NotifyShotAttempt(float configuredFireRate)
        {
            if (!base.IsServerStarted) return;

            float now = Time.time;
            float minInterval = 1f / Mathf.Max(0.001f, configuredFireRate);
            float allowance = minInterval * _intervalTolerance;

            float observed = now - _lastShotTime;
            _lastShotTime = now;

            if (!float.IsFinite(observed) || observed >= allowance) return;

            int? clientId = base.Owner != null ? base.Owner.ClientId : (int?)null;
            Debug.LogWarning($"[FireRateValidator] over-rate client={clientId} interval={observed:F3}s allowance={allowance:F3}s");

            if (AntiCheatTelemetry.Instance != null)
            {
                AntiCheatTelemetry.Instance.Report(new AntiCheatTelemetry.Event
                {
                    Kind = "fire.over_rate",
                    PlayerId = clientId,
                    PayloadJson = $"{{\"interval\":{observed:F3},\"allowance\":{allowance:F3}}}",
                });
            }
        }
    }
}
