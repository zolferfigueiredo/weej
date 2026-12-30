---
name: WeeJ
description: A Windows 10 and 11 tray app for DIY knob boxes and MIDI mixers. Its window puts the user's own board in the middle, drawn large, and shares its structure with TheeJ on macOS.
colors:
  accent: "#0067c0"
  accent-text: "#ffffff"
  window-light: "#f9f8f6"
  window-dark: "#18181a"
  side-light: "#eceae5"
  side-dark: "#232326"
  plate-light: "#eae5da"
  plate-dark: "#2b2b2f"
  panel-light: "#ffffff"
  panel-dark: "#202023"
  tile-light: "#edeae4"
  tile-dark: "#2e2e33"
  ink-light: "#1e1c19"
  ink-dark: "#f6f2ea"
  ink-secondary-light: "#5b564d"
  ink-secondary-dark: "#b2afa9"
  lamp-light: "#e84a18"
  lamp-dark: "#ff6232"
  good-light: "#12702f"
  good-dark: "#43d06e"
  warning-light: "#804c00"
  warning-dark: "#ffbe45"
  danger-light: "#c42b1c"
  danger-dark: "#ff99a4"
typography:
  display:
    fontFamily: "Segoe UI Variable Display, Segoe UI, sans-serif"
    fontSize: "28px"
    fontWeight: 600
    lineHeight: "36px"
  title:
    fontFamily: "Segoe UI Variable Display, Segoe UI, sans-serif"
    fontSize: "20px"
    fontWeight: 600
    lineHeight: "28px"
  subtitle:
    fontFamily: "Segoe UI Variable Text, Segoe UI, sans-serif"
    fontSize: "16px"
    fontWeight: 600
    lineHeight: "22px"
  body:
    fontFamily: "Segoe UI Variable Text, Segoe UI, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: "20px"
  caption:
    fontFamily: "Segoe UI Variable Text, Segoe UI, sans-serif"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: "16px"
rounded:
  control: "4px"
  surface: "8px"
  key: "12px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-text}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 12px"
  button-secondary:
    backgroundColor: "{colors.tile-light}"
    textColor: "{colors.ink-light}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 12px"
  card:
    backgroundColor: "{colors.panel-light}"
    rounded: "{rounded.surface}"
---

# Design System: WeeJ

The colors and sizes live at the top of [app.css](../internal/ui/web/web/app.css); this page says what they are for.

## Overview

**The board is the interface.** The window opens on the user's own board, drawn large in the middle and moving as it moves. What the picked control does is set right below it, and only choices that fit that control are offered. There is no list of controls beside the drawing.

- The header has the boards, large, and the open board's pages: Controls, Lights and Settings. Lights shows only while a board that has lights is open, so never in General or About.
- The sidebar has the open board's profiles, with General and About at its foot. It goes thin and never away. Its button sits left of the boards, in the same spot in both widths.
- Changes save at once, with Undo and Redo. There is no Apply.
- Calibrating and arranging happen on the drawing itself, not in a dialog over it.
- WeeJ and TheeJ share this structure. What belongs to the system stays Windows': the title bar and its buttons, the menus, the fonts, the accent color, the key names and the contrast themes.

## Colors

Warm neutrals, a dark plate in dark mode and an ivory one in light. Each color has one name, given three times: light, dark and high contrast.

- **Window, Side, Plate, Panel, Tile**: the page, the header with the sidebar, the board's plate, the panel under it and what can be clicked on it, in that order of depth.
- **Ink**: what is open right now, a board, a profile or a page, stands on ink: the other theme turned inside out.
- **Accent**: Windows' own, sent live by the app. It marks what is on: the picked control, a ticked choice, a switch, and the one main button of a dialog.
- **Lamp**: the orange of an SMC-Mixer's lit buttons, on the drawing and in Lights, and nowhere else.
- **Good, Warning, Danger**: Connected; needs calibration, a port in use or a wrong turn while calibrating; and what removes something. Words say the same as the color each time.

The plate's color is `--plate` and the lights' is `--lamp`, one place each. In a contrast theme every name takes a system color (`Canvas`, `CanvasText`, `Highlight`), and borders take over from shades.

## Typography

Segoe UI Variable where Windows has it (Windows 11), else Segoe UI. Japanese, Chinese and Korean add Windows' own fonts for them. No other font is loaded.

- **Display** (28px): the first start's questions, the name in About and in Lights.
- **Title** (20px): a dialog, and the step while calibrating.
- **Subtitle** (16px): the picked control's name.
- **Body** (14px) and **Caption** (12px): everything else. Nothing is smaller than 12px.

Levels use tabular figures, so a number that changes doesn't move its neighbours.

## Layout

- The window opens at 1280 by 832, can be resized and maximized, and goes down to 720 by 480.
- The header is 68px high. The sidebar is 232px wide, 72px when thin. The plate takes the height the panel leaves it.
- Below 1000px the sidebar is always thin and a board's settings are one column. Below 800px the panel's left part gets narrower.
- When the header runs out of room it gives way in steps: first the words of Add board, then of Arrange, then of the pages, then shorter board names. Boards that still don't fit go into a menu after the last one.
- Drawings scale to the plate, knobs and faders with their names under them. Names take the lines they need, since German, Russian and Polish run long.
- The update screen is a window of its own, 480px wide, as high as its content.

## Elevation

Flat, with 1px borders. Only what floats has a shadow: a profile's card, a dialog, and what is being dragged. The caps of knobs, faders and buttons are shaded, since they stand for real ones.

## Shapes

4px for what can be clicked in a page (buttons, fields, tiles), 8px for surfaces (boards, profiles, cards, the plate, dialogs), 12px for a drawn button.

## Components

### Drawn board
- An SMC-Mixer is drawn as itself; a DIY or MIDI board as rows of knobs, faders and buttons where the user put them.
- A knob is a cap with its pointer, a ring that fills with the level, the icon of what it does, the level and its name. A muted one is grey and says Muted. One that calibration hasn't found yet is dimmed, with an exclamation mark.
- Moving a real control lights it up for a second and picks it.
- Dragging a knob or fader shows what moves beside the pointer and a dashed frame where it lands. Shift with an arrow key does the same. Escape puts it back.

### Panel
- Left: the control, its level and what it does. Right: what it could do, in groups with a search box. A ticked tile has the accent's border and a check.
- While calibrating or arranging, the panel holds the instruction and its buttons.

### Profile card
- Opens beside its profile, as wide as its content needs and always whole inside the window. Escape or a click elsewhere closes it, and the focus goes back to where it was.

### Dialogs
- For adding a board, choosing an app and removing something. Centered over the dimmed window. In a low window the content scrolls and the buttons stay in reach.
- The action comes first, then Cancel, as Windows orders them. Cancel has the focus when something is removed.

### Notices
- One line above the plate: not connected, off, its port in use, or controls that need calibration, with the button that helps.

### Focus
- One 2px frame in ink on whatever has the keyboard. A field shows it on its own border, in the accent. Never two.

## Do's and Don'ts

- **Do** take every text from the catalogs through `t(key, vars)`.
- **Do** escape every name, port, address and file text before it goes into the page.
- **Do** give a new color its light, dark and high contrast value.
- **Do** make everything a pointer can do work from the keyboard, with a name Narrator reads.
- **Don't** put an inline style in the HTML: the page's content security policy refuses it. Use `data-style`.
- **Don't** use the lamp's orange or the accent as decoration.
- **Don't** use em or en dashes in a text people read.
