{
  description = "Edit, reload, diff and rollback your dotfiles in a sandbox!";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
  };

  outputs = {nixpkgs, ...}: let
    systems = ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"];
    eachSystem = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
  in {
    devShells = eachSystem (pkgs: {
      default = let
        libgit2 = pkgs.callPackage ./nix/libgit2.nix {};
      in
        pkgs.mkShell {
          packages = with pkgs; [
            go # Tool chain.

            # Linters and formatters.
            golangci-lint # Format and lint Go code.
            rumdl # Format Markdown files.
            mdsf # Lint Markdown codeblocks.
            doctoc # Generate Markdown TOC.

            fuse-overlayfs

            # C dependencies.
            pkg-config
            libgit2

            just # Task runner.
          ];
        };
    });
  };
}
