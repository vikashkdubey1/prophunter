namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>Lifecycle phases the match progresses through.</summary>
    public enum MatchPhase
    {
        Lobby = 0,
        Hiding = 1,
        Hunting = 2,
        RoundEnd = 3,
        MatchEnd = 4,
    }

    /// <summary>Per-player role within the current round.</summary>
    public enum MatchRole
    {
        None = 0,
        Hunter = 1,
        Prop = 2,
    }
}
