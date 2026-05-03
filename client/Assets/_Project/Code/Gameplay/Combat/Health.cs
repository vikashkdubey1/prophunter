using System;
using FishNet.Connection;
using FishNet.Object;
using FishNet.Object.Synchronizing;
using PropHunt.Gameplay.MatchFlow;
using UnityEngine;

namespace PropHunt.Gameplay.Combat
{
    /// <summary>
    /// Server-authoritative health pool. Mutates only on the server; the
    /// resulting value is replicated to all observers via a SyncVar.
    /// Crossing zero raises <see cref="OnDeath"/> on the server only and is
    /// also forwarded to <c>MatchState.Server.PlayerDied</c> so the match
    /// state machine can decrement alive-prop count and end the round.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class Health : NetworkBehaviour, IDamageable
    {
        [SerializeField] private float _maxHealth = 100f;

        private readonly SyncVar<float> _currentHealth = new SyncVar<float>();

        public float Current => _currentHealth.Value;
        public float Max => _maxHealth;

        /// <summary>
        /// Fires on the server only when the actor's health crosses to zero.
        /// The argument is the connection that landed the killing blow
        /// (may be null for environmental damage). Match-flow wiring lives
        /// inside this component; other listeners may also subscribe.
        /// </summary>
        public event Action<NetworkConnection> OnDeath;

        public override void OnStartServer()
        {
            _currentHealth.Value = _maxHealth;
            OnDeath += NotifyMatchState;
        }

        public override void OnStopServer()
        {
            OnDeath -= NotifyMatchState;
        }

        public void TakeDamage(float amount, NetworkConnection source)
        {
            if (!base.IsServerStarted) return;
            if (_currentHealth.Value <= 0f) return;
            if (amount <= 0f) return;

            float next = Mathf.Max(0f, _currentHealth.Value - amount);
            _currentHealth.Value = next;

            if (next <= 0f) OnDeath?.Invoke(source);
        }

        private void NotifyMatchState(NetworkConnection killer)
        {
            // Forward the *dead* player's connection (this Health's owner),
            // not the killer, since MatchState tracks deaths per-victim.
            MatchState.Server?.PlayerDied(base.Owner);
        }
    }
}
