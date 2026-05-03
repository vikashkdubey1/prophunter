using System;
using UnityEngine;
using UnityEngine.InputSystem;

namespace PropHunt.Platform.Input
{
    /// <summary>
    /// Lightweight contract a touch UI implements so the rest of the
    /// codebase can read the active touch joystick values without taking
    /// a hard dependency on the UI namespace.
    /// </summary>
    public interface ITouchInputSource
    {
        Vector2 MoveStick { get; }
        Vector2 LookStick { get; }
    }

    /// <summary>
    /// Tracks which input scheme is currently active and broadcasts changes
    /// when devices are added or removed. Other systems subscribe to
    /// <see cref="OnSchemeChanged"/> (e.g. <c>TouchControlsCanvas</c> shows
    /// itself only when the active scheme is Touch).
    ///
    /// Detection priority on each device-change event:
    ///   1. Touch — if a Touchscreen is present (covers iPad/Android tablets).
    ///   2. Gamepad — if any Gamepad is present and Touchscreen is not.
    ///   3. KeyboardMouse — fallback.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class InputSchemeRouter : MonoBehaviour
    {
        public enum Scheme { KeyboardMouse, Gamepad, Touch }

        public Scheme Active { get; private set; } = Scheme.KeyboardMouse;
        public bool IsTouchActive => Active == Scheme.Touch;

        /// <summary>The currently registered touch input source, or null.</summary>
        public ITouchInputSource Touch { get; private set; }

        public event Action<Scheme> OnSchemeChanged;

        private void Start()
        {
            DetectFromCurrentDevices(force: true);
            InputSystem.onDeviceChange += OnDeviceChange;
        }

        private void OnDestroy()
        {
            InputSystem.onDeviceChange -= OnDeviceChange;
        }

        public void RegisterTouch(ITouchInputSource source) => Touch = source;
        public void UnregisterTouch(ITouchInputSource source)
        {
            if (Touch == source) Touch = null;
        }

        private void OnDeviceChange(InputDevice device, InputDeviceChange change)
        {
            switch (change)
            {
                case InputDeviceChange.Added:
                case InputDeviceChange.Removed:
                case InputDeviceChange.Reconnected:
                case InputDeviceChange.Disconnected:
                    DetectFromCurrentDevices(force: false);
                    break;
            }
        }

        private void DetectFromCurrentDevices(bool force)
        {
            Scheme next;
            if (Touchscreen.current != null) next = Scheme.Touch;
            else if (Gamepad.current != null) next = Scheme.Gamepad;
            else next = Scheme.KeyboardMouse;

            if (force || next != Active)
            {
                Active = next;
                OnSchemeChanged?.Invoke(Active);
            }
        }
    }
}
