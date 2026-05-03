using FishNet.Connection;

namespace PropHunt.Gameplay.Combat
{
    /// <summary>
    /// Anything that can take damage from a server-validated combat hit.
    /// All implementers are expected to be server-authoritative — clients
    /// must not invoke <see cref="TakeDamage"/> directly.
    /// </summary>
    public interface IDamageable
    {
        void TakeDamage(float amount, NetworkConnection source);
    }
}
