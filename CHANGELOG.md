# Changelog

## 1.0.2 - 2026-12-03

- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.0.1 - 2026-12-01

Restyle. Audio analysis and the beat model are unchanged.

- Removed the glow, the translucent spike and highlight strokes, the drop shadow under Bean and the fading sparks. Everything is solid and hard-edged. Sparks now shrink instead of fading.
- Colors are now Ember (default), Moss, Crimson, Sand, Gold, Mono and Sakura. The old Neon, Toxic and Ice colors are gone. A saved old color name falls back to Ember.
- Dark background is warm charcoal. Light background is cream. The green screen option is unchanged on purpose, it is a chroma key.
- Bean's eyes and mouth are warm dark brown instead of purple-black.
- README images redrawn with an exact-color GIF palette. The old real-window screenshot is removed because it showed the old look.
- `--palette` with an unknown name prints a warning and uses Ember.

## 1.0.0 - 2026-11-30

First release.

- Dances to whatever your PC is playing, read from the default output device with WASAPI loopback. No microphone.
- Five looks: Aura, Bars, Halo, Void and Bean. Seven color themes: Neon, Toxic, Crimson, Ice, Gold, Mono and Sakura.
- Beat reactions: bounce, glow flash, sparks. A bigger burst on a drop.
- Combo counter that fills with the beat, with a flash every 16 beats.
- Record mode: portrait 9:16 window, dark, green or transparent background, no tray icon, optional caption (`--caption`).
- Double-click for a boop. Drag anywhere to move it. Right-click for the menu.
- Remembers look, colors, size and position.
- Pure Go, no cgo, no network, no audio is stored.
