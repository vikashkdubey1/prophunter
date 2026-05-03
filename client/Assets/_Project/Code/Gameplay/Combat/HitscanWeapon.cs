using FishNet.Connection;
using FishNet.Object;
using PropHunt.Networking.AntiCheat;
using UnityEngine;
using UnityEngine.InputSystem;

namespace PropHunt.Gameplay.Combat
{
    /// <summary>
    /// Server-authoritative hitscan weapon. The owner clicks → fires
    /// immediately on the local machine for snappy feel (VFX/SFX
    /// out-of-scope here) and asks the server to commit the actual hit.
    /// The server re-evaluates fire rate, raycasts at server time, and
    /// applies damage via <see cref="IDamageable"/>. Lag compensation
    /// (rewinding the world to the client's tick) lands in a later phase.
    /// </summary>
    public sealed class HitscanWeapon : NetworkBehaviour
    {
        [SerializeField] private WeaponConfig _config;

        [Tooltip("Camera the owner uses to compute the firing ray. Owner-only; can be left unassigned on remote instances.")]
        [SerializeField] private Camera _firingCamera;

        private float _ownerNextFireTime;
        private float _serverNextFireTime;
        private int _propLayer;

        // Optional anti-cheat observers — Phase 10. Found via GetComponent
        // so a player without them set up still works; when present they
        // record telemetry but don't gate gameplay (the existing
        // _serverNextFireTime + raycast remain authoritative).
        private FireRateValidator _fireRateValidator;
        private LineOfSightValidator _losValidator;

        private void Awake()
        {
            _propLayer = LayerMask.NameToLayer("Prop");
            _fireRateValidator = GetComponent<FireRateValidator>();
            _losValidator = GetComponent<LineOfSightValidator>();
        }

        private void Update()
        {
            if (!base.IsOwner) return;
            if (_config == null || _firingCamera == null) return;
            if (Mouse.current == null) return;
            if (!Mouse.current.leftButton.isPressed) return;
            if (Time.time < _ownerNextFireTime) return;

            _ownerNextFireTime = Time.time + 1f / Mathf.Max(0.001f, _config.FireRate);

            Vector3 origin = _firingCamera.transform.position;
            Vector3 direction = _firingCamera.transform.forward;

            // TODO: spawn local muzzle flash / tracer here for snappy feel.
            CmdFire((uint)base.TimeManager.LocalTick, origin, direction);
        }

        [ServerRpc]
        private void CmdFire(uint clientTick, Vector3 origin, Vector3 direction, NetworkConnection conn = null)
        {
            if (_config == null) return;

            // Anti-cheat (additive): validators observe every CmdFire and
            // record telemetry; they don't gate gameplay.
            if (_fireRateValidator != null) _fireRateValidator.NotifyShotAttempt(_config.FireRate);
            if (_losValidator != null) _losValidator.NotifyShotAttempt(clientTick, origin, direction, _config.Range);

            if (Time.time < _serverNextFireTime) return;
            _serverNextFireTime = Time.time + 1f / Mathf.Max(0.001f, _config.FireRate);

            // TODO: rewind world state to clientTick (proper lag comp)
            // before raycasting; for now we use the server's current state.
            if (Physics.Raycast(origin, direction, out RaycastHit hit, _config.Range, ~0, QueryTriggerInteraction.Ignore))
            {
                IDamageable damageable = hit.collider.GetComponentInParent<IDamageable>();
                if (damageable != null)
                {
                    damageable.TakeDamage(_config.Damage, conn);
                    return;
                }

                // Hit something on the Prop layer that isn't damageable —
                // wasted shot on scenery, small self-damage penalty.
                if (_propLayer >= 0 && hit.collider.gameObject.layer == _propLayer)
                {
                    DamageSelf(_config.FriendlyFireDamageOnProp, conn);
                }
                return;
            }

            DamageSelf(_config.SelfDamageOnMissedShot, conn);
        }

        private void DamageSelf(float amount, NetworkConnection source)
        {
            IDamageable self = GetComponent<IDamageable>();
            if (self != null) self.TakeDamage(amount, source);
        }
    }
}
