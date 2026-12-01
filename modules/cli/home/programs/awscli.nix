{
  lib,
  config,
  ...
}:
{
  config = lib.mkIf (config.home.cli.programs.enable && config.home.cli.programs.awscli.enable) {
    programs.awscli.enable = true;
  };
}
