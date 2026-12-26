{
  lib,
  buildGoModule,
  fetchurl,
  fcitx5,
  pkg-config,
  python3,
}:

buildGoModule (finalAttrs: {
  pname = "fcitx5-0c";
  version = "0.9.8-1";

  src = fetchurl {
    url = "https://github.com/0c-biggo/0c-ime/releases/download/v${finalAttrs.version}/0c-ime-${finalAttrs.version}.tar.xz";
    sha256 = "65a5dd5632d6e9b18c6b41c1b951c20d822ef7ca5b46c73877230abed5e447a4";
  };

  vendorHash = "sha256-5YgOPhb7izb9V+omeVimWZMn0XWX2DOkgrLrr6v/yKE=";

  nativeBuildInputs = [
    pkg-config
    python3
  ];

  buildInputs = [ fcitx5 ];

  makeFlags = [
    "PREFIX=${placeholder "out"}"
    "VERSION=${finalAttrs.version}"
    "IBUS=0"
    "SETTINGS=0" # Tauri settings app
  ];

  buildPhase = ''
    runHook preBuild
    make build "''${makeFlags[@]}"
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall
    make install "''${makeFlags[@]}"
    runHook postInstall
  '';

  doCheck = false;

  doInstallCheck = true;
  installCheckPhase = ''
    runHook preInstallCheck
    test -x $out/libexec/0c/0c-server
    test -x $out/libexec/0c/0c-neural
    test -f $out/share/0c/data/lm.bin
    test -f $out/share/fcitx5/inputmethod/zuin.conf
    grep -qx "Library=$out/lib/fcitx5/lib0c" $out/share/fcitx5/addon/0c.conf
    test -f $out/lib/fcitx5/lib0c.so
    runHook postInstallCheck
  '';

  __structuredAttrs = true;

  meta = {
    description = "Zhuyin input method for Fcitx5 with on-device Transformer reranking";
    homepage = "https://github.com/0c-biggo/0c-ime";
    license = lib.licenses.agpl3Only;
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    mainProgram = "0c-update";
  };
})
