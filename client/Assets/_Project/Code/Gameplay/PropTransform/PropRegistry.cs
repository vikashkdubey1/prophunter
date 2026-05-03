using System.Collections.Generic;
using UnityEngine;

namespace PropHunt.Gameplay.PropTransform
{
    /// <summary>
    /// Authoritative catalogue of every <see cref="PropDefinition"/>.
    /// Loaded once at runtime from a Resources asset and indexed by id in
    /// a lazy dictionary cache for O(1) <see cref="TryGet"/> lookups.
    ///
    /// The asset must live at:
    ///   client/Assets/_Project/Resources/Registries/PropRegistry.asset
    /// (the path passed to <see cref="Resources.Load{T}(string)"/> is
    /// relative to a Resources folder and carries no extension.)
    /// </summary>
    [CreateAssetMenu(fileName = "PropRegistry", menuName = "PropHunt/Prop Registry")]
    public sealed class PropRegistry : ScriptableObject
    {
        public const string ResourcePath = "Registries/PropRegistry";

        [SerializeField] private List<PropDefinition> _props = new List<PropDefinition>();

        private static PropRegistry _instance;
        private static Dictionary<int, PropDefinition> _cache;

        /// <summary>
        /// Returns true if a prop with <paramref name="id"/> is registered.
        /// Designed for server-side gating in
        /// <see cref="PropTransformController"/>; the client also uses it to
        /// resolve mesh/material when applying the broadcast transformation.
        /// </summary>
        public static bool TryGet(int id, out PropDefinition def)
        {
            if (_cache == null) EnsureLoaded();
            if (_cache == null)
            {
                def = null;
                return false;
            }
            return _cache.TryGetValue(id, out def);
        }

        private static void EnsureLoaded()
        {
            if (_instance == null)
            {
                _instance = Resources.Load<PropRegistry>(ResourcePath);
                if (_instance == null)
                {
                    Debug.LogError($"[PropRegistry] Could not load asset at Resources/{ResourcePath}.asset");
                    return;
                }
            }
            BuildCache();
        }

        private static void BuildCache()
        {
            _cache = new Dictionary<int, PropDefinition>(_instance._props.Count);
            for (int i = 0; i < _instance._props.Count; i++)
            {
                PropDefinition p = _instance._props[i];
                if (p == null) continue;
                _cache[p.Id] = p;
            }
        }

        internal void AddForTests(PropDefinition def) => _props.Add(def);

        internal static void SetActiveForTests(PropRegistry registry)
        {
            _instance = registry;
            if (registry != null) BuildCache();
            else _cache = null;
        }
    }
}
