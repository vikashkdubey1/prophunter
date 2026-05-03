using UnityEngine;

namespace PropHunt.UI.TouchControls
{
    /// <summary>
    /// Pins a RectTransform to <see cref="Screen.safeArea"/> so HUD/touch
    /// overlays don't end up under iPad notches, Android cutouts, or
    /// gesture bars. Cheap: only re-applies when the safe area or screen
    /// dimensions actually change (e.g. on rotation), not every frame.
    /// </summary>
    [DisallowMultipleComponent]
    [RequireComponent(typeof(RectTransform))]
    public sealed class SafeAreaFitter : MonoBehaviour
    {
        private RectTransform _rect;
        private Rect _lastSafe;
        private Vector2Int _lastScreen;

        private void Awake()
        {
            _rect = GetComponent<RectTransform>();
            Apply();
        }

        private void Update()
        {
            // Per the spec, check every frame — but only mutate the
            // RectTransform when something actually changed.
            if (Screen.safeArea != _lastSafe
                || Screen.width != _lastScreen.x
                || Screen.height != _lastScreen.y)
            {
                Apply();
            }
        }

        private void Apply()
        {
            if (Screen.width == 0 || Screen.height == 0) return; // not yet realised

            Rect safe = Screen.safeArea;
            Vector2 anchorMin = safe.position;
            Vector2 anchorMax = safe.position + safe.size;
            anchorMin.x /= Screen.width;
            anchorMin.y /= Screen.height;
            anchorMax.x /= Screen.width;
            anchorMax.y /= Screen.height;

            _rect.anchorMin = anchorMin;
            _rect.anchorMax = anchorMax;

            _lastSafe = safe;
            _lastScreen = new Vector2Int(Screen.width, Screen.height);
        }
    }
}
