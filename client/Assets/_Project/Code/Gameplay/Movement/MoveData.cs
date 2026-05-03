using FishNet.Object.Prediction;
using UnityEngine;

namespace PropHunt.Gameplay.Movement
{
    /// <summary>
    /// Per-tick input snapshot fed into the prediction loop.
    /// Produced by the owner each tick and replayed identically on the
    /// server (authoritative simulation) and the owner (local prediction).
    /// </summary>
    public struct MoveData : IReplicateData
    {
        public Vector2 Move;
        public bool Jump;
        public bool Sprint;

        private uint _tick;

        public void Dispose() { }
        public uint GetTick() => _tick;
        public void SetTick(uint value) => _tick = value;
    }
}
