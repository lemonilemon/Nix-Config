{
  ...
}:
{
  home.desktop.hyprland.eww.enable = true;
  home.desktop.hyprland.awww.enable = true;
  home.desktop.hyprland.wlogout.hibernate.enable = false;

  home.cli.programs.atuin.threads.enable = true;
  home.cli.nvim.leetcode.enable = true;

  home.gui.development.t3code.enable = true;

  nixos.desktop.gnome.enable = false;

  nixos.general.printing.enable = true;
  nixos.general.tailscale.enable = true;
  nixos.general.power.upower.criticalPowerAction = "PowerOff";

  nixos.desktop.bootloader = "limine";

  # This panel is 1920x1200 (AU Optronics 0x339F, eDP-1); the option defaults
  # to the desktop's 1920x1080.
  nixos.desktop.bootloaderResolution = "1920x1200";

  # Verified 2026-08-27: with Limine leading BootOrder, the firmware still
  # demoted it during boot and loaded the cached NixOS-boot path.
  nixos.desktop.bootloaderFirmwareIgnoresNvram = true;
}
