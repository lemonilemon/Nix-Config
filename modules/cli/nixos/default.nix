{
  lib,
  config,
  ...
}:
{
  config = lib.mkIf config.home.cli.shells.zsh.enable {
    programs.zsh.enableGlobalCompInit = false;
  };
}
