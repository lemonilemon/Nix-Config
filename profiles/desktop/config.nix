{
  ...
}:
{
  home.desktop.hyprland.eww.enable = true;
  home.desktop.hyprland.awww.enable = true;
  home.desktop.hyprland.autoHdr.enable = false;

  home.cli.programs.atuin.threads.enable = true;
  home.cli.programs.awscli.enable = true;
  home.cli.nvim.leetcode.enable = true;

  nixos.desktop.gnome.enable = false;

  nixos.general.tailscale.enable = true;

  nixos.desktop.bootloader = "limine";
  # This board ignores NVRAM retargeting and boots its cached NixOS-boot path
  # (verified 2026-08-11), so the active loader has to be installed there.
  nixos.desktop.bootloaderFirmwareIgnoresNvram = true;
}
