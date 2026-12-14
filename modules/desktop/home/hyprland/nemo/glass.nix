{ lib }:
let
  palette = import ../theme/palette.nix;
  rgba =
    hex: alpha:
    let
      byte = i: toString (lib.fromHexString (lib.substring i 2 (lib.removePrefix "#" hex)));
    in
    "rgba(${byte 0}, ${byte 2}, ${byte 4}, ${alpha})";
  # = the glass-island mixin in packages/eww-bar/config/eww.scss
  island =
    accent:
    lib.concatStringsSep "\n  " [
      "background-color: ${rgba palette.crust "0.6"};"
      "background-image: none;"
      "border: 1px solid ${rgba accent "0.35"};"
      "border-radius: 9px;"
      "box-shadow: 0 0 10px ${rgba accent "0.14"}, 0 6px 18px rgba(7, 8, 17, 0.32);"
    ];
  mono = ''"JetBrainsMono Nerd Font Propo", monospace'';
  wash = rgba palette.blue "0.2";
  control = rgba palette.surface0 "0.8";
  # under the 0.6 islands ≈ 0.88 opaque, = the browser and Obsidian opacity rules
  window = rgba palette.crust "0.7";
in
''
  .nemo-window,
  .nemo-window.background {
    background-color: ${window};
    background-image: none;
    font-family: ${mono};
    font-size: 10pt;
    color: ${palette.text};
  }

  .nemo-window menubar {
    background-color: transparent;
    background-image: none;
    border: none;
    box-shadow: none;
    padding: 0 4px;
  }

  .nemo-window menubar > menuitem {
    color: ${palette.subtext0};
    padding: 4px 9px;
  }

  .nemo-window menubar > menuitem:hover {
    color: ${palette.text};
    background-color: ${control};
    border-radius: 6px;
    box-shadow: none;
  }

  .nemo-window .primary-toolbar {
    ${island palette.blue}
    margin: 0 8px 8px 8px;
    padding: 3px 4px;
  }

  .nemo-window .primary-toolbar button {
    color: ${palette.subtext0};
    background-color: transparent;
    background-image: none;
    border: none;
    border-radius: 8px;
    box-shadow: none;
    text-shadow: none;
    -gtk-icon-shadow: none;
  }

  .nemo-window .primary-toolbar button:hover {
    color: ${palette.text};
    background-color: ${control};
  }

  .nemo-window .primary-toolbar button:checked {
    color: ${palette.blue};
    background-color: ${wash};
  }

  .nemo-window .primary-toolbar button:disabled {
    color: ${rgba palette.subtext0 "0.4"};
  }

  .nemo-window .path-bar button {
    color: ${palette.text};
    background-color: ${control};
    border-radius: 8px;
    margin: 0 2px;
    padding: 2px 10px;
  }

  .nemo-window .path-bar button:checked {
    color: ${palette.blue};
    background-color: ${wash};
  }

  .nemo-window entry {
    color: ${palette.text};
    background-color: ${control};
    background-image: none;
    border: 1px solid transparent;
    border-radius: 8px;
    box-shadow: none;
  }

  .nemo-window entry:focus {
    border-color: ${rgba palette.blue "0.6"};
  }

  .nemo-window entry selection,
  .nemo-window .nemo-window-pane widget.entry:selected {
    color: ${palette.crust};
    background-color: ${palette.blue};
  }

  .nemo-window paned > separator {
    background-color: transparent;
    background-image: none;
    min-width: 8px;
    min-height: 8px;
  }

  .nemo-window .sidebar {
    ${island palette.lavender}
    margin: 0 0 8px 8px;
    padding: 6px 0;
  }

  .nemo-window .nemo-places-sidebar,
  .nemo-window .nemo-places-sidebar viewport {
    background-color: transparent;
    border: none;
  }

  .nemo-window > grid > paned > box:not(.sidebar) {
    margin: 0 8px 8px 0;
  }

  .nemo-window .nemo-window-pane {
    ${island palette.overlay1}
  }

  .nemo-window .nemo-window-pane notebook,
  .nemo-window .nemo-window-pane notebook > stack,
  .nemo-window .nemo-window-pane notebook > header {
    background-color: transparent;
    background-image: none;
    border: none;
    box-shadow: none;
  }

  .nemo-window .view {
    font-family: initial;
    font-size: initial;
  }

  .nemo-window .places-treeview {
    font-family: ${mono};
    font-size: 10pt;
    -NemoPlacesTreeView-disk-full-bg-color: ${rgba palette.text "0.12"};
    -NemoPlacesTreeView-disk-full-fg-color: ${palette.blue};
  }

  .nemo-window .view,
  .nemo-window .nemo-inactive-pane .view:not(:selected) {
    color: ${palette.text};
    background-color: transparent;
    background-image: none;
  }

  .nemo-window .view:selected,
  .nemo-window .view selection {
    color: ${palette.blue};
    background-color: ${wash};
    background-image: none;
  }

  .nemo-window .view rubberband,
  .nemo-window .rubberband {
    background-color: ${rgba palette.blue "0.15"};
    border: 1px solid ${rgba palette.blue "0.6"};
  }

  .nemo-window treeview.view header button {
    color: ${palette.subtext0};
    background-color: transparent;
    background-image: none;
    border: none;
    border-bottom: 1px solid ${rgba palette.text "0.08"};
    box-shadow: none;
  }

  .nemo-window .floating-bar {
    color: ${palette.text};
    background-color: ${rgba palette.crust "0.85"};
    border: 1px solid ${rgba palette.overlay1 "0.35"};
    border-radius: 8px;
  }

  .nemo-window > grid > separator {
    background-color: transparent;
    min-height: 0;
  }

  .nemo-window > grid > * > box.toolbar,
  .nemo-window statusbar {
    color: ${palette.subtext0};
    background-color: transparent;
    background-image: none;
    border: none;
    box-shadow: none;
  }

  .nemo-window > grid > * > box.toolbar button {
    color: ${palette.subtext0};
    background-color: transparent;
    background-image: none;
    border: none;
    border-radius: 6px;
    box-shadow: none;
  }

  .nemo-window > grid > * > box.toolbar button:checked {
    color: ${palette.text};
    background-color: ${control};
  }

  .nemo-window > grid > * > box.toolbar scale trough {
    background-color: ${rgba palette.text "0.12"};
    border: none;
    min-height: 3px;
  }

  .nemo-window > grid > * > box.toolbar scale highlight {
    background-color: ${palette.blue};
    border: none;
  }

  .nemo-window > grid > * > box.toolbar scale slider {
    background-color: ${palette.text};
    background-image: none;
    border: none;
    box-shadow: none;
    min-width: 10px;
    min-height: 10px;
    margin: -4px;
  }
''
