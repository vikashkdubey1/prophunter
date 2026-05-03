using PropHunt.Platform.Input;
using UnityEngine;

namespace PropHunt.UI.TouchControls
{
    /// <summary>
    /// Root of the touch-only UI overlay (two virtual joysticks + Fire /
    /// Jump / Transform / Taunt buttons). Activates only when the active
    /// input scheme is Touch — the canvas Component is disabled (and so
    /// it stops raycasting and rendering) on PC / gamepad sessions even
    /// when the GameObject lives in the scene.
    ///
    /// Implements <see cref="ITouchInputSource"/> so PlayerInput can read
    /// Move (left joystick) and Look (right joystick) via the router
    /// without taking a direct dependency on this UI namespace.
    /// </summary>
    [RequireComponent(typeof(Canvas))]
    public sealed class TouchControlsCanvas : MonoBehaviour, ITouchInputSource
    {
        [SerializeField] private InputSchemeRouter _router;

        [Header("Joysticks")]
        [SerializeField] private VirtualJoystick _moveJoystick;
        [SerializeField] private VirtualJoystick _lookJoystick;

        private Canvas _canvas;

        public Vector2 MoveStick => _moveJoystick != null ? _moveJoystick.Value : Vector2.zero;
        public Vector2 LookStick => _lookJoystick != null ? _lookJoystick.Value : Vector2.zero;

        private void Awake()
        {
            _canvas = GetComponent<Canvas>();
            if (_router == null) _router = FindObjectOfType<InputSchemeRouter>();
        }

        private void OnEnable()
        {
            if (_router != null)
            {
                _router.RegisterTouch(this);
                _router.OnSchemeChanged += OnSchemeChanged;
            }
            UpdateVisibility();
        }

        private void OnDisable()
        {
            if (_router != null)
            {
                _router.UnregisterTouch(this);
                _router.OnSchemeChanged -= OnSchemeChanged;
            }
        }

        private void OnSchemeChanged(InputSchemeRouter.Scheme _) => UpdateVisibility();

        private void UpdateVisibility()
        {
            bool show = _router != null && _router.IsTouchActive;
            if (_canvas != null) _canvas.enabled = show;
        }
    }
}
