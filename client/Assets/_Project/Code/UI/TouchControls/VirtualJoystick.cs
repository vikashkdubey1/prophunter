using UnityEngine;
using UnityEngine.EventSystems;

namespace PropHunt.UI.TouchControls
{
    /// <summary>
    /// Floating UGUI virtual joystick. The base + knob graphics are hidden
    /// until the user touches anywhere inside <see cref="_zone"/>; on touch,
    /// the base snaps under the finger and drag distance (clamped to
    /// <see cref="_radius"/>) becomes a normalized <see cref="Value"/> in
    /// [-1, 1] per axis. Releasing the touch hides the graphics again.
    ///
    /// Drag-from-anywhere behaviour is what makes this comfortable on
    /// thumb-reach tablets — the user doesn't have to aim at a fixed circle.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class VirtualJoystick : MonoBehaviour, IPointerDownHandler, IDragHandler, IPointerUpHandler
    {
        [Tooltip("Touch zone — pointer-down anywhere inside this rect activates the joystick.")]
        [SerializeField] private RectTransform _zone;

        [Tooltip("Joystick base graphic. Snaps under the finger on touch.")]
        [SerializeField] private RectTransform _baseRect;

        [Tooltip("Joystick knob graphic. Tracks the finger within radius.")]
        [SerializeField] private RectTransform _knobRect;

        [Tooltip("Drag radius in zone-local pixels. Past this the knob clamps and the value saturates at 1.")]
        [SerializeField] private float _radius = 100f;

        private Vector2 _origin;
        private Vector2 _value;

        /// <summary>Normalised joystick value in [-1, 1] per axis. Zero when released.</summary>
        public Vector2 Value => _value;

        private void Awake()
        {
            HideHandles();
        }

        public void OnPointerDown(PointerEventData ev)
        {
            if (_zone == null) return;
            if (!RectTransformUtility.ScreenPointToLocalPointInRectangle(_zone, ev.position, ev.pressEventCamera, out Vector2 local))
                return;

            _origin = local;
            _value = Vector2.zero;
            ShowHandlesAt(local);
        }

        public void OnDrag(PointerEventData ev)
        {
            if (_zone == null) return;
            if (!RectTransformUtility.ScreenPointToLocalPointInRectangle(_zone, ev.position, ev.pressEventCamera, out Vector2 local))
                return;

            Vector2 delta = local - _origin;
            float magnitude = delta.magnitude;
            if (_radius > 0f && magnitude > _radius)
            {
                delta = delta * (_radius / magnitude);
            }

            if (_knobRect != null) _knobRect.anchoredPosition = _origin + delta;
            _value = _radius > 0f ? delta / _radius : Vector2.zero;
        }

        public void OnPointerUp(PointerEventData ev)
        {
            _value = Vector2.zero;
            HideHandles();
        }

        private void ShowHandlesAt(Vector2 local)
        {
            if (_baseRect != null)
            {
                _baseRect.gameObject.SetActive(true);
                _baseRect.anchoredPosition = local;
            }
            if (_knobRect != null)
            {
                _knobRect.gameObject.SetActive(true);
                _knobRect.anchoredPosition = local;
            }
        }

        private void HideHandles()
        {
            if (_baseRect != null) _baseRect.gameObject.SetActive(false);
            if (_knobRect != null) _knobRect.gameObject.SetActive(false);
        }
    }
}
