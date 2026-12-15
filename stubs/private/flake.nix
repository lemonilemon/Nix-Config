{
  description = "Empty stand-in for the private input, for builds that cannot fetch it";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = _: {
    homeManagerModules.default = { };
  };
}
