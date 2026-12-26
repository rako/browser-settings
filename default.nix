{ pkgs ? import <nixpkgs> {} }:
pkgs.buildGoModule {
  pname = "browser-settings";
  version = "0.1.0";
  src = builtins.path {
    path = ./.;
    name = "browser-settings-src";
    filter = path: type: type == "regular" &&
      (baseNameOf path == "go.mod" || pkgs.lib.hasSuffix ".go" path);
  };
  vendorHash = null;
  nativeBuildInputs = [ pkgs.makeWrapper ];
  postInstall = pkgs.lib.optionalString pkgs.stdenv.isLinux ''
    wrapProgram "$out/bin/browser-settings" --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.procps ]}
  '';
  meta.mainProgram = "browser-settings";
}
