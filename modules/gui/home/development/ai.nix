{
  lib,
  config,
  pkgs,
  ...
}:
{
  config = lib.mkMerge [
    (lib.mkIf config.home.gui.development.opencode.enable {
      home.packages = with pkgs; [
        opencode-desktop
      ];
    })
    (lib.mkIf config.home.gui.development.t3code.enable {
      home.packages = with pkgs; [
        llm-agents.t3code
        llm-agents.t3code.desktop
      ];
    })
  ];
}
