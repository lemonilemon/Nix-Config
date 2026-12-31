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
  version = "0.9.11";

  src = fetchurl {
    url = "https://github.com/0c-biggo/0c-ime/releases/download/v${finalAttrs.version}/0c-ime-${finalAttrs.version}.tar.xz";
    sha256 = "5a22cf439e77f7db8e3fb5784bf21e9b1f2e766d5f499e3a7dfe82313345fd76";
  };

  vendorHash = "sha256-jID+XjLX+0O/WiPpcOvS9P53nmaPegb6wXAACsoy9KA=";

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
