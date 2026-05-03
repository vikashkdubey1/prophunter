using UnityEngine;

namespace PropHunt.Gameplay.PropTransform
{
    /// <summary>
    /// Tag component placed on world-prop GameObjects so the raycast in
    /// <see cref="PropTransformController"/> can map a hit collider to a
    /// <see cref="PropDefinition.Id"/> for the server RPC.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class PropTarget : MonoBehaviour
    {
        [SerializeField] private int _propId;
        public int PropId => _propId;
    }
}
