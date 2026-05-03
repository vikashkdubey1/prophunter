using UnityEngine;

namespace PropHunt.Gameplay.Combat
{
    /// <summary>
    /// Authoring data for a hitscan weapon. Holds tuning constants so they
    /// can be balanced by designers without recompiling.
    /// </summary>
    [CreateAssetMenu(fileName = "WeaponConfig", menuName = "PropHunt/Weapon Config")]
    public sealed class WeaponConfig : ScriptableObject
    {
        [SerializeField] private float _damage = 25f;

        [Tooltip("Shots per second.")]
        [SerializeField] private float _fireRate = 5f;

        [SerializeField] private float _range = 50f;

        [Tooltip("Self-damage when the shot hits something on the Prop layer that is NOT damageable (i.e. wasted on scenery).")]
        [SerializeField] private int _friendlyFireDamageOnProp = 2;

        [Tooltip("Self-damage when the shot hits nothing at all.")]
        [SerializeField] private int _selfDamageOnMissedShot = 5;

        public float Damage => _damage;
        public float FireRate => _fireRate;
        public float Range => _range;
        public int FriendlyFireDamageOnProp => _friendlyFireDamageOnProp;
        public int SelfDamageOnMissedShot => _selfDamageOnMissedShot;
    }
}
