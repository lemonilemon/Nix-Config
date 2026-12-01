{
  lib,
  config,
  pkgs,
  ...
}:
let
  cfg = config.home.desktop.hyprland.eww;
in
{
  imports = [ ../../../../../packages/eww-bar/module.nix ];

  config = lib.mkIf cfg.enable {
    programs.eww-bar = {
      enable = true;
      colors = import ../theme/palette.nix;
      laptopControls.enable = cfg.laptopControls.enable;
      battery.enable = cfg.battery.enable;
      wifi.enable = cfg.wifi.enable;
      inherit (cfg) modules;
      defaultHidden = cfg.defaultHiddenModules;
      ai.ccusage.package = pkgs.llm-agents.ccusage;
      ai.claude.package = lib.mkIf config.programs.claude-code.enable config.programs.claude-code.finalPackage;
      ai.codex.package = lib.mkIf config.programs.codex.enable config.programs.codex.package;
      ai.antigravity.package = lib.mkIf config.home.cli.programs.enable pkgs.llm-agents.antigravity-cli;
      ai.claude.usageSnapshot = lib.mkIf config.home.cli.programs.enable config.home.cli.programs.claudeHud.usageSnapshot;
    };
  };
}
