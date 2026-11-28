# Loading and progress indicators

No single loading pattern fits every operation, trigger, or screen width. Choose the indicator and placement from expected wait time, whether progress can be measured, where the action started, and how much space surrounds it.

## Choose by duration and measurability

| Expected wait | Progress known | Component | Rule |
| --- | --- | --- | --- |
| Under 200 ms | Either | None | Do not show an indicator. Delay short triggers by 200 ms before revealing motion so fast responses never flicker. |
| 200 ms – 5 s | No | Loading indicator (`Loading`, `.md-loading`) | Default Material 3 Expressive indicator for short indeterminate waits. Replaces legacy indeterminate circular progress spinners. |
| Over 5 s | No | Indeterminate progress indicator (`.md-progress`) | Linear along a container edge, or circular centered inside an empty surface or media slot. |
| Over 200 ms | Yes (`0–100%` or `n / m`) | Determinate progress indicator | Fill linearly or circularly from real counts or bytes. If an indeterminate wait becomes measurable mid-flight, transition it cleanly to determinate. |

## Choose by trigger, scope, and viewport

| Scenario | Visual choice | Avoid |
| --- | --- | --- |
| Primary standalone submit button (200 ms – 5 s) | `LoadingButton` (`aria-busy="true"`), which waits 200 ms and morphs into a circle inside a fixed-width `.md-loading-button-slot` | Changing width without reserving `.md-loading-button-slot` space or firing immediately before 200 ms. |
| Secondary or text button in a multi-action row | Disable the control and run linear `Progress` on the card/dialog edge, or place a leading uncontained `Loading` without collapsing width | Morphing text buttons or collapsing one button in a tight row, which leaves awkward horizontal gaps. |
| Compact icon button (refresh, sync check) | Uncontained `Loading` (`aria-busy`) inside the same `IconButton` footprint | Flashing a full-width page progress bar for a localized icon refresh. |
| Single clicked row in a list or table | Trailing uncontained `Loading` on the clicked row | Placing loading indicators on every row in the list. |
| Menu item, keyboard shortcut, or closed file picker | Linear `Progress` flush along the bottom edge of the top bar or top edge of the affected pane | Leaving the UI silent while a background read or parse runs after the menu closes. |
| Multi-step or batch work (`pull`, large import/export) | Determinate linear `Progress` with a visible step caption (`Preparing variables: 200 / 1200`) | Hiding step progress exclusively in screen-reader-only text while sighted users see an unexplained line. |
| Empty surface on cold start, deep link, or view load | Centered `Loading` (short waits) or centered circular `Progress` (longer waits) inside the empty pane | Rendering empty-state onboarding cards before initial state arrives, then swapping them away. |
| Passive background activity (auto-save, external pairing poll) | Small uncontained `Loading` inline next to status copy; keep navigation enabled | Blocking unrelated views or disabling the whole application for passive polling. |
| Whole group or collection reload | One container-level `Progress` or `Loading` indicator representing the batch | Independent indicators pulsing inside every card or item in the group. |

### Viewport and density rules

- **Compact panes (below 600 px — mobile, side sheets, Figma plugin windows):** Linear `Progress` along the app-bar bottom edge stays inside the user's gaze and avoids layout crowding in narrow button bars. Use `LoadingButton` only on full-width or standalone primary commits; keep paired/compact row buttons fixed-width.
- **Wide desktop canvases (840 px and above):** A 4 dp top-bar progress hairline sits far from a dialog footer or bottom action button. Prefer local feedback on the triggered button, row, or dialog edge for targeted desktop actions, and reserve the workspace header bar for file loads, navigation opens, and shell-wide transitions.
- **Zero layout shift:** Reserve header and toolbar progress tracks (`block-size: 4px`) or wrap morphing buttons in `.md-loading-button-slot` so neighbors never jump when work starts or finishes.

## Contained vs. uncontained `Loading`

`Loading` supports two visual variants (`data-variant="uncontained"` and `data-variant="contained"`):

- **Uncontained (default):** Placed directly on flat surfaces or inside other components — inside `LoadingButton`, inside an `IconButton`, inline beside status text, trailing in a list row, or centered on a blank card.
- **Contained:** Wraps the morphing shape in a high-contrast surface container (`md-comp-loading-indicator-container-color`). Use when the indicator floats over variable or busy content, such as pull-to-refresh headers or overlays spanning tables and images.

## Linear vs. circular `Progress`

- **Linear:** Anchored to container edges — bottom edge of app bars, top edge of cards, dialogs, toolbars, or inline progress readouts. Fills from leading edge to trailing edge.
- **Circular:** Centered in blank views, thumbnails, or square containers where an edge track lacks a natural anchor. Animates clockwise from 12 o'clock.
- **Consistency:** Keep the same variant across parallel flows in the same product. If refresh uses uncontained `Loading` in an `IconButton` in one view, use the same pattern across sibling views.

## Prevent perceived stalls

Indicators fail when JavaScript blocks the main thread or locks out unrelated controls:

1. **Never stack indicators for one action:** Animate either the clicked control or its enclosing container edge, never both for the same operation.
2. **Paint before synchronous CPU work:** Turning on busy state and immediately running synchronous JSON/ZIP parsing, diffing, or bundling in the same task prevents the browser from painting the indicator until work ends. Yield an animation frame (`requestAnimationFrame`) before heavy work, or run parsing and diffing in a Web Worker.
3. **Chunk imperative loops:** Inside Figma plugins and long DOM/API batches, yield every batch (`setTimeout(0)`) and emit real step counts so long operations stay responsive and measurable.
4. **Scope busy state per trigger:** Store which row (`openingId`), icon (`refreshing`), or card action (`activeAction`) is running instead of reusing one coarse boolean that silently disables unrelated buttons.
5. **Preserve the 200 ms floor:** Use delayed reveal (200 ms, matching `buttons.js`) or cached responses when work normally finishes under a frame; never flash spinners on synchronous state changes.

## Accessibility and motion

- **Contrast:** Active indicator strokes/fills require at least **3:1** contrast against their immediate background. Contained loading indicators require 3:1 contrast between the active shape and its container fill; embedded button loaders require 3:1 against the button container color. Linear determinate tracks whose track fill falls below 3:1 contrast require the trailing 4 dp stop indicator and a clear starting dot at low non-zero values (such as 1%).
- **Roles and labels:** Always render `role="progressbar"` with an action-specific `aria-label` (for example `"Refreshing Figma"` or `"Opening repository"` instead of generic `"Loading"`). Determinate indicators must expose `aria-valuemin="0"`, `aria-valuemax="100"`, and live `aria-valuenow`. Pair active controls and sections with `aria-busy="true"`.
- **Single-pointer alternatives:** Never rely exclusively on pull-to-refresh or gesture triggers. Always provide an accessible button (such as an app-bar Refresh `IconButton`) alongside gesture refresh.
- **Reduced motion:** Honor `prefers-reduced-motion: reduce`. `loading.js` freezes continuous frame loops at a legible rest shape and keeps determinate progress accurate, while `buttons.js` skips spring width morphs while applying the busy state immediately.

## Forge primitives

Forge splits loading behavior cleanly between core components and React bindings:

- **Templates and markup:** `forge/components/ui/templates/loading.templ` (`Loading`, `LoadingIndicator`, `LoadingSurface`, `LoadingGraphic`) and `forge/components/ui/templates/buttons.templ` (`LoadingButton`).
- **Props model:** `forge/components/ui/internal/model/progress.go` sets `role="progressbar"`, `data-variant` (`linear`, `circular`, `contained`, `uncontained`), `data-control` (`indeterminate`, `determinate`), `data-shape` (`flat`, `wavy`), and ARIA value attributes.
- **Styles and runtime:** `forge/components/styles/loading.css` defines `.md-loading`, `.md-loading-button-slot`, and `.md-button-loading-disk` (scaled at `0.5`, 24 dp inside buttons); `forge/components/behaviors/loading.js` drives shape morphs from `loading-shapes.json`; `forge/components/behaviors/buttons.js` drives `.md-loading-button` timing and 200 ms delay on `aria-busy="true"`.
- **React (`@token-catalog/forge-react`):** `forge/react/index.tsx` exports `Progress` for `.md-progress-css`, and `dist/runtime.js` includes the `.md-loading-button` `MutationObserver` runtime.

## References

- [Material Design 3 — Loading indicator overview](https://m3.material.io/components/loading-indicator/overview)
- [Material Design 3 — Loading indicator guidelines](https://m3.material.io/components/loading-indicator/guidelines)
- [Material Design 3 — Loading indicator accessibility](https://m3.material.io/components/loading-indicator/accessibility)
- [Material Design 3 — Progress indicators overview](https://m3.material.io/components/progress-indicators/overview)
- [Material Design 3 — Progress indicators guidelines](https://m3.material.io/components/progress-indicators/guidelines)
- [Material Design 3 — Progress indicators accessibility](https://m3.material.io/components/progress-indicators/accessibility)
