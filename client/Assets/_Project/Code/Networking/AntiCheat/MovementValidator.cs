using System.Collections.Generic;
using FishNet.Managing.Server;
using FishNet.Object;
using UnityEngine;

namespace PropHunt.Networking.AntiCheat
{
    /// <summary>
    /// Server-only watchdog over a player's tick-by-tick movement. Runs
    /// independently of <c>PropHuntMovement</c> via TimeManager hooks so
    /// it observes whatever the authoritative simulation actually
    /// produced rather than re-deriving it.
    ///
    /// On every server tick:
    ///   1. Pre-tick: snapshot transform.position.
    ///   2. Post-tick: compute the tick delta. Compare to
    ///      configuredMaxSpeed * tickDelta * tolerance, and to the
    ///      maxTeleportDistance hard ceiling.
    ///   3. Each violation is logged + reported to telemetry. When
    ///      violations within a 60s rolling window cross
    ///      <see cref="_kickThresholdPerMinute"/> the player is kicked.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class MovementValidator : NetworkBehaviour
    {
        [Tooltip("Multiplier applied to (configuredMaxSpeed * tickDelta) before flagging speed.")]
        [SerializeField] private float _maxSpeedTolerance = 1.5f;
        [SerializeField] private float _maxTeleportDistance = 5f;
        [SerializeField] private float _configuredMaxSpeed = 5f;
        [SerializeField] private int _kickThresholdPerMinute = 10;

        private Vector3 _previousPosition;
        private bool _hasPrevious;
        private readonly Queue<float> _violationTimes = new Queue<float>();

        public override void OnStartServer()
        {
            base.TimeManager.OnTick += OnPreTick;
            base.TimeManager.OnPostTick += OnPostTick;
        }

        public override void OnStopServer()
        {
            if (base.TimeManager == null) return;
            base.TimeManager.OnTick -= OnPreTick;
            base.TimeManager.OnPostTick -= OnPostTick;
        }

        private void OnPreTick()
        {
            _previousPosition = transform.position;
            _hasPrevious = true;
        }

        private void OnPostTick()
        {
            if (!_hasPrevious) return;
            Vector3 current = transform.position;
            float distance = Vector3.Distance(_previousPosition, current);
            float tickDelta = (float)base.TimeManager.TickDelta;
            float maxSpeedAllowance = _configuredMaxSpeed * tickDelta * _maxSpeedTolerance;

            if (distance > _maxTeleportDistance)
            {
                ReportViolation("teleport", distance, maxSpeedAllowance);
                return;
            }
            if (distance > maxSpeedAllowance)
            {
                ReportViolation("speed", distance, maxSpeedAllowance);
            }
        }

        private void ReportViolation(string kind, float distance, float allowance)
        {
            int? clientId = base.Owner != null ? base.Owner.ClientId : (int?)null;
            Debug.LogWarning($"[MovementValidator] {kind} client={clientId} distance={distance:F2} allowance={allowance:F2}");

            if (AntiCheatTelemetry.Instance != null)
            {
                AntiCheatTelemetry.Instance.Report(new AntiCheatTelemetry.Event
                {
                    Kind = "movement." + kind,
                    PlayerId = clientId,
                    PayloadJson = $"{{\"distance\":{distance:F3},\"allowance\":{allowance:F3}}}",
                });
            }

            float now = Time.time;
            _violationTimes.Enqueue(now);
            // Slide the 60s window forward.
            while (_violationTimes.Count > 0 && now - _violationTimes.Peek() > 60f)
            {
                _violationTimes.Dequeue();
            }

            if (_violationTimes.Count >= _kickThresholdPerMinute && base.Owner != null && base.NetworkManager != null)
            {
                Debug.LogError($"[MovementValidator] kick client={clientId} violations={_violationTimes.Count} in 60s");
                base.NetworkManager.ServerManager.Kick(base.Owner, KickReason.ExploitAttempt);
            }
        }
    }
}
