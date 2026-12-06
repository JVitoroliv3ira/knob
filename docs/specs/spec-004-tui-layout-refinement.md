# SPEC-004 — TUI Layout Refinement

## Overview

Refine the existing terminal user interface introduced in SPEC-003 by establishing a standardized layout, consistent visual identity, and reusable UI components.

The interface should remain lightweight, minimal, and keyboard-first while providing a cohesive visual foundation for future features.

## Technical Requirements

- Use Bubble Tea for UI composition, state management, and interaction handling.
- Use Lip Gloss for styling, alignment, spacing, sizing, and layout composition.
- Establish a standardized and reusable layout structure.
- Centralize shared styles and layout definitions.
- Avoid duplicated styling and layout logic.
- Keep UI components independent of audio backend logic.

## Layout Structure

The application layout should be organized into three main regions:

- Header
- Main content
- Footer

These regions should establish a consistent layout structure that can be reused by future application views.

### Header

- Display the application name, `Knob`, as a distinctive text-based wordmark.
- Give the wordmark stronger visual prominence through bold weight, accent color, and surrounding spacing. Terminal font size is controlled by the terminal and is not changed by the application.
- Anchor the wordmark at the viewport's top-left edge, independent of the centered content panel; preserve its existing visual style and spacing.
- Do not use ASCII art or external image assets.
- The header contains the wordmark; the backend label is presented in the footer.

### Main Content

- Center the main content horizontally within the available terminal space.
- Constrain the content width to maintain readability on larger terminals.
- Keep the tab bar and device listing within the same content region.
- Maintain consistent alignment between tabs, device names, volume bars, percentages, and status indicators.
- Improve visual separation between device items.
- Clearly distinguish the selected device and active tab.

### Footer

- Anchor the footer region to the bottom of the terminal viewport, independent of the amount of content displayed.
- Display keyboard shortcuts and navigation hints on the final line, using only shortcuts supported by the current implementation.
- Display the current backend label in a pink background badge with contrasting dark text. The badge must remain identifiable without color.
- When the badge and shortcuts do not fit on one line, put the badge on the line immediately above the shortcuts; keep the shortcuts on the final line.

## Visual Standardization

Establish reusable visual conventions for:

- Color palette.
- Text emphasis.
- Spacing and padding.
- Content alignment.
- Component dimensions.
- Active and inactive states.
- Selected and unselected items.
- Status indicators.
- Keyboard shortcut presentation.

Shared visual definitions should be centralized and reusable across UI components.

## Responsiveness

- Adapt the layout to the available terminal dimensions.
- Recalculate component dimensions and positioning when the terminal is resized.
- Preserve consistent alignment and visual hierarchy across different terminal sizes.
- Handle long device names without breaking the layout.
- Require at least **32 columns and 10 rows** to display the standard or compact layout. At exactly 32 columns × 10 rows, a non-empty list must show the header, both tabs, the selected device, the complete `50% (example)` and `Unmuted (example)` labels, the backend badge, and the shortcuts without overflow. The compact layout may omit the volume bar and extra spacing and truncate long device names.
- If the terminal has fewer than 32 columns or fewer than 10 rows, show `Terminal too small` instead of the device list and communicate the required minimum when the available width permits. `q` and `Ctrl+C` must still quit. When both dimensions return to the supported range, restore the previous active tab and device selection without running device discovery again.

## Design Principles

- Minimalism.
- Keyboard-first interaction.
- Vim-inspired navigation.
- Consistent visual hierarchy.
- Component reusability.
- Separation of concerns.
- Intentional use of whitespace.

## Constraints

- Preserve the existing functionality introduced in SPEC-003.
- Do not introduce modal navigation.
- Do not introduce new audio management capabilities.
- Do not introduce unnecessary dependencies.
- Follow the project's established testing requirements.

## Acceptance Criteria

- The interface uses Bubble Tea and Lip Gloss for layout composition and presentation.
- The application has a standardized and reusable layout structure.
- Shared styles are centralized.
- The Knob wordmark is visually distinctive without using ASCII art.
- The `Knob` wordmark is anchored at the viewport's top-left edge while the main content remains horizontally centered.
- The footer remains anchored to the bottom of the terminal.
- Visual components follow consistent styling, spacing, and alignment conventions.
- The layout responds gracefully to terminal resizing. At 32 columns × 10 rows, a non-empty list shows both tabs, the selected device, both complete example labels, the backend badge, and shortcuts without overflow. At 31 columns × 10 rows or 32 columns × 9 rows, the size warning replaces the list and both quit keys still work. Resizing back to 32 columns × 10 rows restores the previous tab and selection without another discovery request.
- Existing functionality remains operational.
- New layout behavior is covered by automated tests.

## Out of Scope

- Volume adjustment.
- Mute and unmute operations.
- Default device selection.
- Custom theme configuration.
- New navigation commands.
- Application-level audio management.
