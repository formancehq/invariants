{
  description = "A Nix-flake-based Go 1.27.3 development environment";

  inputs = {
    nixpkgs.url = "https://flakehub.com/f/NixOS/nixpkgs/0.2511";
    # Published compiler and matching builder; other tools retain their pins.
    nixpkgs-go-stable = {
      url = "https://api.flakehub.com/f/pinned/NixOS/nixpkgs/0.2605.1019730%2Brev-9aa1957a97793db1ac0df0b9f6a9d1da286a24f9/01a22af5-e363-7c83-9e10-1b820ee2cf91/source.tar.gz";
      flake = false;
    };
    nixpkgs-unstable.url = "https://flakehub.com/f/NixOS/nixpkgs/0.1";
    go-tooling = {
      url = "github:NixOS/nixpkgs/8cec5ef1131078ea76689e84c362b0ed6a1fb6a1";
      flake = false;
    };
  };

  outputs = { nixpkgs, nixpkgs-go-stable, go-tooling, ... }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];

      forEachSupportedSystem = f:
        nixpkgs.lib.genAttrs supportedSystems (system:
          let
            pkgs = import nixpkgs {
              inherit system;
            };
          in
          f { inherit pkgs system; }
        );
    in
    {
      devShells = forEachSupportedSystem ({ pkgs, system }:
        let
          goPkgs = import nixpkgs-go-stable { inherit system; };
          go = goPkgs.go_1_27;
          buildGoModule = goPkgs.buildGo127Module;
          # Retain golangci-lint 2.15.0 with the matching upstream compiler.
          golangci-lint = goPkgs.callPackage "${go-tooling}/pkgs/by-name/go/golangci-lint/package.nix" {
            buildGo127Module = goPkgs.buildGo127Module;
          };
          mockgen = pkgs.mockgen.override { inherit buildGoModule; };
          stablePackages = with pkgs; [
            ginkgo
            gomarkdoc
            goperf
            gotools
            jq
            just
            yq-go
          ];
          goPackages = [ go mockgen golangci-lint ];
        in
        {
          default = pkgs.mkShell {
            packages = stablePackages ++ goPackages;

            env = {
              GOROOT = "${go}/share/go";
              GOTOOLCHAIN = "local";
            };
          };
        }
      );
    };
}
