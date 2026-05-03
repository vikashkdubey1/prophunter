using UnityEngine;

namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>
    /// Designer-tunable match constants. Assigned to the
    /// <c>MatchState</c> NetworkBehaviour in the Inspector.
    /// </summary>
    [CreateAssetMenu(fileName = "MatchConfig", menuName = "PropHunt/Match Config")]
    public sealed class MatchConfig : ScriptableObject
    {
        [SerializeField] private int _roundsPerMatch = 6;
        [SerializeField] private float _hidingSeconds = 30f;
        [SerializeField] private float _huntingSeconds = 300f;
        [SerializeField] private int _maxPlayers = 12;
        [SerializeField] private int _huntersPerMatch = 4;

        public int RoundsPerMatch => _roundsPerMatch;
        public float HidingSeconds => _hidingSeconds;
        public float HuntingSeconds => _huntingSeconds;
        public int MaxPlayers => _maxPlayers;
        public int HuntersPerMatch => _huntersPerMatch;
    }
}
