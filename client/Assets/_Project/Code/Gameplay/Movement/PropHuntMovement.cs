using FishNet.Object;
using FishNet.Object.Prediction;
using FishNet.Transporting;
using UnityEngine;

namespace PropHunt.Gameplay.Movement
{
    /// <summary>
    /// Server-authoritative, client-predicted player movement built on the
    /// FishNet (Prediction v2) tick loop.
    ///
    /// Flow each tick:
    ///   1. <see cref="OnTick"/> builds a <see cref="MoveData"/> from
    ///      <see cref="PlayerInput"/> on the owner (default elsewhere) and
    ///      calls <see cref="Move"/>.
    ///   2. FishNet runs <see cref="Move"/> as the deterministic simulation
    ///      step on both the owner (prediction) and the server
    ///      (authoritative). The same code path runs in both places.
    ///   3. <see cref="OnPostTick"/>, on the server only, snapshots the
    ///      authoritative state into a <see cref="ReconcileData"/> and calls
    ///      <see cref="Reconcile"/>. The owner uses that to rewind and replay
    ///      its queued inputs from the server's frame of reference whenever
    ///      its prediction diverges.
    /// </summary>
    [RequireComponent(typeof(Rigidbody))]
    public sealed class PropHuntMovement : NetworkBehaviour
    {
        [Header("Movement")]
        [SerializeField] private float _moveSpeed = 5f;
        [SerializeField] private float _jumpForce = 6f;
        [SerializeField] private float _sprintMultiplier = 1.6f;

        [Header("Ground check")]
        [SerializeField] private float _groundCheckDistance = 0.15f;
        [SerializeField] private LayerMask _groundMask = ~0;

        private Rigidbody _rb;
        private PlayerInput _input;
        private bool _grounded;

        private void Awake()
        {
            _rb = GetComponent<Rigidbody>();
            _input = GetComponent<PlayerInput>();
        }

        public override void OnStartNetwork()
        {
            base.TimeManager.OnTick += OnTick;
            base.TimeManager.OnPostTick += OnPostTick;
        }

        public override void OnStopNetwork()
        {
            if (base.TimeManager == null) return;
            base.TimeManager.OnTick -= OnTick;
            base.TimeManager.OnPostTick -= OnPostTick;
        }

        // Build input on the owner; pass default elsewhere. FishNet's
        // prediction subsystem replays queued data on the server and
        // remote clients via the [Replicate] method automatically.
        private void OnTick()
        {
            MoveData md = default;
            if (base.IsOwner && _input != null)
            {
                PlayerInput.Snapshot s = _input.Consume();
                md.Move = s.Move;
                md.Jump = s.Jump;
                md.Sprint = s.Sprint;
            }
            Move(md);
        }

        private void OnPostTick()
        {
            if (!base.IsServerStarted) return;
            ReconcileData rd = new ReconcileData
            {
                Position = transform.position,
                Rotation = transform.rotation,
                Velocity = _rb.velocity,
                Grounded = _grounded,
            };
            Reconcile(rd);
        }

        // Same code path runs on the owner (prediction) and the server
        // (authoritative simulation). MUST stay deterministic — only consume
        // TimeManager.TickDelta, never Time.deltaTime / Time.fixedDeltaTime.
        [Replicate]
        private void Move(MoveData md, ReplicateState state = ReplicateState.Invalid, Channel channel = Channel.Unreliable)
        {
            float delta = (float)base.TimeManager.TickDelta;

            _grounded = Physics.Raycast(
                transform.position,
                Vector3.down,
                _groundCheckDistance,
                _groundMask,
                QueryTriggerInteraction.Ignore);

            float speed = md.Sprint ? _moveSpeed * _sprintMultiplier : _moveSpeed;
            Vector3 wishDir = new Vector3(md.Move.x, 0f, md.Move.y);
            if (wishDir.sqrMagnitude > 1f) wishDir.Normalize();

            Vector3 v = _rb.velocity;
            v.x = wishDir.x * speed;
            v.z = wishDir.z * speed;

            if (md.Jump && _grounded) v.y = _jumpForce;

            // Tick-deterministic gravity for airborne motion. Avoids relying
            // on FixedUpdate's gravity step, which is frame-driven.
            if (!_grounded) v += Physics.gravity * delta;

            _rb.velocity = v;
        }

        [Reconcile]
        private void Reconcile(ReconcileData rd, Channel channel = Channel.Unreliable)
        {
            transform.position = rd.Position;
            transform.rotation = rd.Rotation;
            _rb.velocity = rd.Velocity;
            _grounded = rd.Grounded;
        }
    }
}
