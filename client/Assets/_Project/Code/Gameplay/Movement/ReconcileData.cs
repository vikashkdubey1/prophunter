using FishNet.Object.Prediction;
using UnityEngine;

namespace PropHunt.Gameplay.Movement
{
    /// <summary>
    /// Authoritative state snapshot the server sends back each tick so the
    /// owning client can rewind and re-simulate from a known-good state when
    /// its prediction diverges.
    /// </summary>
    public struct ReconcileData : IReconcileData
    {
        public Vector3 Position;
        public Quaternion Rotation;
        public Vector3 Velocity;
        public bool Grounded;

        private uint _tick;

        public void Dispose() { }
        public uint GetTick() => _tick;
        public void SetTick(uint value) => _tick = value;
    }
}
