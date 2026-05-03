using UnityEngine;

namespace PropHunt.Gameplay.PropTransform
{
    /// <summary>
    /// Authoring data for a single prop a player can transform into.
    /// Held in <see cref="PropRegistry"/> and looked up by integer
    /// <see cref="Id"/> at runtime.
    /// </summary>
    [CreateAssetMenu(fileName = "PropDefinition", menuName = "PropHunt/Prop Definition")]
    public sealed class PropDefinition : ScriptableObject
    {
        [SerializeField] private int _id;
        [SerializeField] private string _displayName = "Unnamed";
        [SerializeField] private Mesh _mesh;
        [SerializeField] private Material _material;
        [SerializeField] private Vector3 _scale = Vector3.one;
        [SerializeField] private float _healthMultiplier = 1.0f;

        public int Id => _id;
        public string DisplayName => _displayName;
        public Mesh Mesh => _mesh;
        public Material Material => _material;
        public Vector3 Scale => _scale;
        public float HealthMultiplier => _healthMultiplier;

        internal void SetTestData(int id, string displayName)
        {
            _id = id;
            _displayName = displayName;
        }
    }
}
