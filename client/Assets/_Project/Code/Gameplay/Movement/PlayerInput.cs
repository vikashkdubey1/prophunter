// TODO: Requires the Unity Input System package ("com.unity.inputsystem").
// If it isn't installed, the UnityEngine.InputSystem types below will fail to
// resolve — install via Window → Package Manager → Unity Registry → Input System.

using UnityEngine;
using UnityEngine.InputSystem;

namespace PropHunt.Gameplay.Movement
{
    /// <summary>
    /// Local-player input collector. Reads bindings from a serialized
    /// <see cref="InputActionAsset"/> at frame rate and exposes an
    /// immutable per-tick snapshot via <see cref="Consume"/>. Edge inputs
    /// (e.g. jump press) are latched between ticks so a press that happens
    /// mid-tick still reaches the prediction loop.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class PlayerInput : MonoBehaviour
    {
        [Tooltip("InputActionAsset containing 'Move' (Vector2), 'Jump' (Button), 'Sprint' (Button).")]
        [SerializeField] private InputActionAsset _actions;

        private InputAction _moveAction;
        private InputAction _jumpAction;
        private InputAction _sprintAction;

        private readonly object _lock = new object();
        private Vector2 _move;
        private bool _jumpQueued;
        private bool _sprint;

        /// <summary>Immutable per-tick view of the current input.</summary>
        public readonly struct Snapshot
        {
            public readonly Vector2 Move;
            public readonly bool Jump;
            public readonly bool Sprint;

            public Snapshot(Vector2 move, bool jump, bool sprint)
            {
                Move = move;
                Jump = jump;
                Sprint = sprint;
            }
        }

        private void Awake()
        {
            if (_actions == null)
            {
                Debug.LogError("[PlayerInput] InputActionAsset not assigned.", this);
                return;
            }
            _moveAction = _actions.FindAction("Move", throwIfNotFound: true);
            _jumpAction = _actions.FindAction("Jump", throwIfNotFound: true);
            _sprintAction = _actions.FindAction("Sprint", throwIfNotFound: true);
        }

        private void OnEnable()
        {
            _moveAction?.Enable();
            _jumpAction?.Enable();
            _sprintAction?.Enable();
        }

        private void OnDisable()
        {
            _moveAction?.Disable();
            _jumpAction?.Disable();
            _sprintAction?.Disable();
        }

        // Frame-rate sampling. Tick rate is typically lower than frame rate,
        // so jump (an edge) is latched until consumed; analogue axes are
        // last-write-wins.
        private void Update()
        {
            Vector2 move = _moveAction != null ? _moveAction.ReadValue<Vector2>() : Vector2.zero;
            bool jumpPressed = _jumpAction != null && _jumpAction.WasPressedThisFrame();
            bool sprint = _sprintAction != null && _sprintAction.IsPressed();

            lock (_lock)
            {
                _move = move;
                _sprint = sprint;
                if (jumpPressed) _jumpQueued = true;
            }
        }

        /// <summary>
        /// Returns the current snapshot and clears latched edges.
        /// Safe to call from any thread; allocates nothing.
        /// </summary>
        public Snapshot Consume()
        {
            lock (_lock)
            {
                Snapshot s = new Snapshot(_move, _jumpQueued, _sprint);
                _jumpQueued = false;
                return s;
            }
        }
    }
}
