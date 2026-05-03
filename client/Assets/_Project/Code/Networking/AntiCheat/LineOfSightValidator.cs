using FishNet.Object;
using UnityEngine;

namespace PropHunt.Networking.AntiCheat
{
    /// <summary>
    /// Server-only line-of-sight watchdog for hitscan shots.
    ///
    /// TODO(future): proper lag compensation — rewind every networked
    /// player position to the client's reported tick before raycasting,
    /// so a client who fired at where their target appeared on their
    /// screen isn't unfairly flagged for missing the server-current
    /// target. For Phase 10 we run a non-rewound raycast from the
    /// reported origin/direction and treat "nothing in the way" as a
    /// pass.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class LineOfSightValidator : NetworkBehaviour
    {
        public void NotifyShotAttempt(uint clientTick, Vector3 origin, Vector3 direction, float range)
        {
            if (!base.IsServerStarted) return;

            // Non-rewound raycast — see TODO above.
            bool clear = !Physics.Raycast(origin, direction, range, ~0, QueryTriggerInteraction.Ignore);

            // We only flag obvious impossibilities here: an origin "stuck
            // inside geometry" results in immediate Physics.OverlapSphere
            // hits in any direction, which is suspicious.
            Collider[] enclosing = Physics.OverlapSphere(origin, 0.05f, ~0, QueryTriggerInteraction.Ignore);
            if (enclosing.Length == 0) return;

            int? clientId = base.Owner != null ? base.Owner.ClientId : (int?)null;
            Debug.LogWarning($"[LineOfSightValidator] origin-inside-geometry client={clientId} clientTick={clientTick} clear={clear}");

            if (AntiCheatTelemetry.Instance != null)
            {
                AntiCheatTelemetry.Instance.Report(new AntiCheatTelemetry.Event
                {
                    Kind = "fire.origin_inside_geometry",
                    PlayerId = clientId,
                    PayloadJson = $"{{\"client_tick\":{clientTick},\"enclosing_count\":{enclosing.Length}}}",
                });
            }
        }
    }
}
