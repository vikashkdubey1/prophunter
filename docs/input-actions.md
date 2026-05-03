# Input Actions

Claude can't author Unity `.inputactions` assets. This file is the spec —
follow it once in the editor and commit the resulting asset.

## Where it lives

`client/Assets/_Project/Settings/InputActions.inputactions`

## Action Map: `Player`

| Action      | Type   | Control type | Notes                                         |
| ----------- | ------ | ------------ | --------------------------------------------- |
| `Move`      | Value  | Vector2      | WASD composite (KBM) / Left Stick (Gamepad)   |
| `Look`      | Value  | Vector2      | Mouse Delta (KBM) / Right Stick (Gamepad)     |
| `Jump`      | Button | —            | Space / South Button / On-Screen button (Touch) |
| `Sprint`    | Button | —            | Left Shift / Left Stick Press                 |
| `Fire`      | Button | —            | Mouse Left / Right Trigger / Touch button     |
| `Transform` | Button | —            | E / West Button / Touch button                |
| `Taunt`     | Button | —            | T / North Button / Touch button               |

## Control Schemes

Three schemes; bindings live under each so the Input System can pick the
right set per device.

### `KeyboardMouse` — required device groups: `Keyboard&Mouse`

- `Move` — 2D Vector composite: W=up, S=down, A=left, D=right.
- `Look` — `<Mouse>/delta` with sensitivity 0.1.
- `Jump` — `<Keyboard>/space`.
- `Sprint` — `<Keyboard>/leftShift`.
- `Fire` — `<Mouse>/leftButton`.
- `Transform` — `<Keyboard>/e`.
- `Taunt` — `<Keyboard>/t`.

### `Gamepad` — required device groups: `Gamepad`

- `Move` — `<Gamepad>/leftStick`.
- `Look` — `<Gamepad>/rightStick`.
- `Jump` — `<Gamepad>/buttonSouth` (A on Xbox, X on PlayStation).
- `Sprint` — `<Gamepad>/leftStickPress`.
- `Fire` — `<Gamepad>/rightTrigger`.
- `Transform` — `<Gamepad>/buttonWest` (X on Xbox, Square on PS).
- `Taunt` — `<Gamepad>/buttonNorth` (Y on Xbox, Triangle on PS).

### `Touch` — required device groups: `Touch`

Move and Look come from the **custom** `VirtualJoystick` components on
the `TouchControlsCanvas`; PlayerInput reads them via
`InputSchemeRouter.Touch` when the active scheme is `Touch`. Don't add
bindings for them here.

For the buttons, attach Unity's stock **OnScreenButton** component to the
corresponding UGUI button GameObjects on the canvas, and set its
**Control Path** to:

- Jump button → `<Keyboard>/space`
- Fire button → `<Mouse>/leftButton`
- Transform button → `<Keyboard>/e`
- Taunt button → `<Keyboard>/t`

This routes touch presses through the same `InputAction`s the keyboard
scheme uses, so PlayerInput / HitscanWeapon / PropTransformController
need no touch-specific code paths for buttons.

## Wiring it to PlayerInput

`Assets/_Project/Code/Gameplay/Movement/PlayerInput.cs` exposes:

- **Actions** — drag the `InputActions.inputactions` asset here.
- **Router** — drag the scene's `InputSchemeRouter` GameObject here
  (optional, but required for touch Move to work).

It calls `FindAction("Move" / "Jump" / "Sprint")` at Awake — those names
must match exactly.

## Verifying

Open **Window → Analysis → Input Debugger** while playing. Each device
you press should make the corresponding action's value light up in the
inspector.
