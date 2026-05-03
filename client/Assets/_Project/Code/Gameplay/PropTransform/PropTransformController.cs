using FishNet.Connection;
using FishNet.Object;
using PropHunt.Gameplay.MatchFlow;
using UnityEngine;
using UnityEngine.InputSystem;

namespace PropHunt.Gameplay.PropTransform
{
    /// <summary>
    /// Lets a player transform their visual into a prop. The owner detects a
    /// candidate target client-side (E + forward raycast) and asks the server
    /// to commit; the server independently validates registry membership,
    /// role, distance, and per-player cooldown before broadcasting the
    /// visual change to all observers as a buffered RPC, so late-joiners
    /// see the transformed mesh too.
    /// </summary>
    [RequireComponent(typeof(MeshFilter))]
    [RequireComponent(typeof(MeshRenderer))]
    public sealed class PropTransformController : NetworkBehaviour
    {
        [Header("Targeting")]
        [SerializeField] private float _maxRange = 4f;
        [SerializeField] private string _propLayerName = "Prop";

        [Header("Server validation")]
        [Tooltip("Tolerance added to MaxRange when the server compares its own player position to the client-reported hit point.")]
        [SerializeField] private float _serverDistanceSlack = 1.5f;
        [SerializeField] private float _cooldownSeconds = 2f;

        private MeshFilter _meshFilter;
        private MeshRenderer _meshRenderer;
        private int _propLayerMask;
        private float _serverNextAllowedTime;

        private void Awake()
        {
            _meshFilter = GetComponent<MeshFilter>();
            _meshRenderer = GetComponent<MeshRenderer>();
            int layer = LayerMask.NameToLayer(_propLayerName);
            _propLayerMask = layer < 0 ? 0 : (1 << layer);
        }

        private void Update()
        {
            if (!base.IsOwner) return;
            if (Keyboard.current == null) return;
            if (!Keyboard.current.eKey.wasPressedThisFrame) return;

            if (_propLayerMask == 0) return;
            if (!Physics.Raycast(transform.position, transform.forward, out RaycastHit hit, _maxRange, _propLayerMask, QueryTriggerInteraction.Ignore)) return;

            PropTarget target = hit.collider.GetComponent<PropTarget>();
            if (target == null) target = hit.collider.GetComponentInParent<PropTarget>();
            if (target == null) return;

            CmdTryTransform(target.PropId, hit.point);
        }

        // Server-side gate. The client supplies what it claims it hit; the
        // server independently checks the prop is real, the requesting
        // player is allowed to transform, distance is plausible, and the
        // per-player cooldown has elapsed before broadcasting the change.
        [ServerRpc]
        private void CmdTryTransform(int targetId, Vector3 hitPoint, NetworkConnection conn = null)
        {
            if (Time.time < _serverNextAllowedTime) return;
            if (!PropRegistry.TryGet(targetId, out PropDefinition def)) return;

            int clientId = conn != null ? conn.ClientId : -1;
            if (!MatchState.Server.IsProp(clientId)) return;

            float dist = Vector3.Distance(transform.position, hitPoint);
            if (dist > _maxRange + _serverDistanceSlack) return;

            // TODO(Phase 10): server-side raycast for line-of-sight verification.

            _serverNextAllowedTime = Time.time + _cooldownSeconds;

            // meshId and materialId both resolve through PropRegistry to the
            // same PropDefinition today; kept as separate parameters so a
            // future iteration can decouple mesh/material variants per def
            // without changing the wire format.
            RpcApplyTransform(def.Id, def.Id, def.Scale);
        }

        // BufferLast = true: the most recent transformation is replayed to
        // late-joining observers so their copy of the player matches.
        [ObserversRpc(BufferLast = true)]
        private void RpcApplyTransform(int meshId, int materialId, Vector3 scale)
        {
            if (PropRegistry.TryGet(meshId, out PropDefinition meshDef))
            {
                _meshFilter.sharedMesh = meshDef.Mesh;
            }
            if (PropRegistry.TryGet(materialId, out PropDefinition matDef))
            {
                _meshRenderer.sharedMaterial = matDef.Material;
            }
            transform.localScale = scale;
        }
    }
}
