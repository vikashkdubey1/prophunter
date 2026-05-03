namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>
    /// Match-wide role / phase / score state. Phase 3 ships only a stub used
    /// for server-side gating in PropTransform and Combat; the real state
    /// machine lands in Phase 4 (rounds, role assignment, scoring).
    /// </summary>
    public static class MatchState
    {
        public static class Server
        {
            // TODO(Phase 4): look up the player's actual team role from the
            // match state instead of unconditionally returning true.
            public static bool IsProp(int clientId) => true;
        }
    }
}
