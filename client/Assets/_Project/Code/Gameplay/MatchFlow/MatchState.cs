using System.Collections.Generic;
using FishNet.Connection;
using FishNet.Object;
using FishNet.Object.Synchronizing;
using UnityEngine;

namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>
    /// Server-owned NetworkBehaviour that drives the round/phase state
    /// machine, role assignment, and end-of-round detection.
    ///
    /// Replicated state (current phase, round number, phase deadline) is
    /// exposed to all clients via SyncVars. Mutating methods are server-only
    /// and gated on <see cref="NetworkBehaviour.IsServerStarted"/>.
    ///
    /// Static <see cref="Server"/> accessor is the entry point for gameplay
    /// code (e.g. <c>PropTransformController</c>, <c>Health</c>) that needs
    /// to gate behaviour on a player's role; null until the singleton spawns
    /// on the server, so callers must null-check.
    /// </summary>
    public sealed class MatchState : NetworkBehaviour
    {
        [SerializeField] private MatchConfig _config;
        [Tooltip("Stable identifier for this match; used to seed deterministic role assignment.")]
        [SerializeField] private string _matchId = "";
        [Tooltip("Seconds spent on the post-round summary before the next round starts.")]
        [SerializeField] private float _roundEndSeconds = 5f;

        private readonly SyncVar<MatchPhase> _phase = new SyncVar<MatchPhase>();
        private readonly SyncVar<int> _roundNumber = new SyncVar<int>();
        private readonly SyncVar<uint> _phaseEndsAtTick = new SyncVar<uint>();

        public MatchPhase Phase => _phase.Value;
        public int RoundNumber => _roundNumber.Value;
        public uint PhaseEndsAtTick => _phaseEndsAtTick.Value;

        private readonly Dictionary<int, MatchRole> _roles = new Dictionary<int, MatchRole>();
        private readonly HashSet<int> _aliveProps = new HashSet<int>();
        private readonly PhaseTimer _timer = new PhaseTimer();
        private MatchRole _lastWinner = MatchRole.None;

        public static ServerApi Server { get; private set; }
        private static MatchState _activeInstance;

        public override void OnStartServer()
        {
            if (_activeInstance != null && _activeInstance != this)
            {
                Debug.LogError("[MatchState] Multiple MatchState instances active on server — only one is supported.", this);
                return;
            }
            _activeInstance = this;
            Server = new ServerApi(this);

            _phase.Value = MatchPhase.Lobby;
            _roundNumber.Value = 0;
            _phaseEndsAtTick.Value = 0;

            base.TimeManager.OnTick += OnServerTick;
        }

        public override void OnStopServer()
        {
            if (base.TimeManager != null) base.TimeManager.OnTick -= OnServerTick;
            if (_activeInstance == this)
            {
                _activeInstance = null;
                Server = null;
            }
        }

        private void OnServerTick()
        {
            _timer.OnTick(base.TimeManager.LocalTick);
        }

        // === Server methods ===

        public void StartMatch()
        {
            if (!base.IsServerStarted) return;
            if (_config == null)
            {
                Debug.LogError("[MatchState] MatchConfig not assigned.", this);
                return;
            }
            _roundNumber.Value = 1;
            _lastWinner = MatchRole.None;

            AssignRoles();
            EnterPhase(MatchPhase.Hiding, _config.HidingSeconds);
        }

        public void AdvancePhase()
        {
            if (!base.IsServerStarted || _config == null) return;
            switch (_phase.Value)
            {
                case MatchPhase.Lobby:
                    StartMatch();
                    break;
                case MatchPhase.Hiding:
                    EnterPhase(MatchPhase.Hunting, _config.HuntingSeconds);
                    break;
                case MatchPhase.Hunting:
                    // Time ran out with props still alive — props win.
                    EndRound(MatchRole.Prop);
                    break;
                case MatchPhase.RoundEnd:
                    if (_roundNumber.Value >= _config.RoundsPerMatch)
                    {
                        EnterPhase(MatchPhase.MatchEnd, 0f);
                    }
                    else
                    {
                        _roundNumber.Value++;
                        AssignRoles();
                        EnterPhase(MatchPhase.Hiding, _config.HidingSeconds);
                    }
                    break;
                case MatchPhase.MatchEnd:
                    // Terminal — no-op.
                    break;
            }
        }

        public void EndRound(MatchRole winner)
        {
            if (!base.IsServerStarted) return;
            _lastWinner = winner;
            EnterPhase(MatchPhase.RoundEnd, _roundEndSeconds);
        }

        public void AssignRoles()
        {
            if (!base.IsServerStarted || _config == null) return;

            _roles.Clear();
            _aliveProps.Clear();

            IReadOnlyList<NetworkConnection> connections = CollectConnections();
            List<int> ids = new List<int>(connections.Count);
            for (int i = 0; i < connections.Count; i++) ids.Add(connections[i].ClientId);

            Dictionary<int, MatchRole> assignment = RoleAssigner.Assign(ids, _config.HuntersPerMatch, HashSeed());
            foreach (KeyValuePair<int, MatchRole> kv in assignment)
            {
                _roles[kv.Key] = kv.Value;
                if (kv.Value == MatchRole.Prop) _aliveProps.Add(kv.Key);
            }
        }

        public void PlayerDied(NetworkConnection conn)
        {
            if (!base.IsServerStarted || conn == null) return;
            if (!_aliveProps.Remove(conn.ClientId)) return;
            if (_aliveProps.Count == 0)
            {
                EndRound(MatchRole.Hunter);
            }
        }

        // === Helpers ===

        private void EnterPhase(MatchPhase next, float seconds)
        {
            _phase.Value = next;
            uint nowTick = base.TimeManager.LocalTick;
            uint durationTicks = seconds <= 0f ? 0u : SecondsToTicks(seconds);
            _phaseEndsAtTick.Value = nowTick + durationTicks;

            if (durationTicks > 0)
            {
                _timer.Start(nowTick, durationTicks, AdvancePhase);
            }
            else
            {
                _timer.Stop();
            }
        }

        private uint SecondsToTicks(float seconds)
        {
            double tickDelta = base.TimeManager.TickDelta;
            if (tickDelta <= 0d) return 0u;
            return (uint)Mathf.Max(1, Mathf.RoundToInt(seconds / (float)tickDelta));
        }

        private IReadOnlyList<NetworkConnection> CollectConnections()
        {
            List<NetworkConnection> list = new List<NetworkConnection>();
            if (base.NetworkManager != null && base.NetworkManager.ServerManager != null)
            {
                foreach (KeyValuePair<int, NetworkConnection> kv in base.NetworkManager.ServerManager.Clients)
                {
                    list.Add(kv.Value);
                }
            }
            return list;
        }

        // Stable across .NET runtime versions (string.GetHashCode is randomized
        // in modern .NET) — combines matchId with current round so subsequent
        // rounds reshuffle roles deterministically.
        private int HashSeed()
        {
            unchecked
            {
                int hash = 23;
                if (!string.IsNullOrEmpty(_matchId))
                {
                    for (int i = 0; i < _matchId.Length; i++) hash = hash * 31 + _matchId[i];
                }
                hash = hash * 31 + _roundNumber.Value;
                return hash;
            }
        }

        // === Static API for gameplay gates ===

        public sealed class ServerApi
        {
            private readonly MatchState _state;
            internal ServerApi(MatchState state) => _state = state;

            public bool IsProp(NetworkConnection conn)
            {
                if (conn == null) return false;
                return _state._roles.TryGetValue(conn.ClientId, out MatchRole role) && role == MatchRole.Prop;
            }

            public bool IsHunter(NetworkConnection conn)
            {
                if (conn == null) return false;
                return _state._roles.TryGetValue(conn.ClientId, out MatchRole role) && role == MatchRole.Hunter;
            }

            public void PlayerDied(NetworkConnection conn) => _state.PlayerDied(conn);
        }
    }
}
