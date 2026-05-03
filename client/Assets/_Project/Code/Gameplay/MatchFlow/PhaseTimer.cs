using System;

namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>
    /// Server-only tick-driven countdown. Owned by <see cref="MatchState"/>;
    /// not a MonoBehaviour. Pump it from the server tick loop and it fires
    /// the supplied callback once on the tick at or after the deadline.
    /// </summary>
    public sealed class PhaseTimer
    {
        private uint _endTick;
        private Action _onComplete;

        public bool IsRunning { get; private set; }
        public uint EndTick => _endTick;

        public void Start(uint currentTick, uint durationTicks, Action onComplete)
        {
            _endTick = currentTick + durationTicks;
            _onComplete = onComplete;
            IsRunning = true;
        }

        public void Stop()
        {
            IsRunning = false;
            _onComplete = null;
        }

        public void OnTick(uint currentTick)
        {
            if (!IsRunning) return;
            if (currentTick < _endTick) return;

            // Latch + clear before invoking so the callback may safely
            // re-Start() this timer for the next phase.
            Action cb = _onComplete;
            IsRunning = false;
            _onComplete = null;
            cb?.Invoke();
        }
    }
}
