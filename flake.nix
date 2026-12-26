{
  description = "Portable browser settings";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.05";
  outputs = { self, nixpkgs }:
    let
      eachSystem = nixpkgs.lib.genAttrs [
        "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"
      ];
    in {
      packages = eachSystem (system: {
        default = import ./default.nix { pkgs = nixpkgs.legacyPackages.${system}; };
      });
      checks = eachSystem (system: { migration = self.packages.${system}.default; });
    };
}
