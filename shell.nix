let
  rev = "4fe25e12eb9f4c744966dd3de5a05246cf098601";

  nixpkgs = builtins.fetchTarball {
    url = "https://github.com/NixOS/nixpkgs/archive/${rev}.tar.gz";
    sha256 = "sha256-WrSODdZFVIs/Hh2NzC0bY+ROByi0bATg8WfePX8dPj8=";
  };

  pkgs = import nixpkgs { };
in

pkgs.mkShellNoCC {
  packages = with pkgs; [
    # shell.nix
    nixfmt

    # Makefile
    mbake
    gnumake

    # *.md
    prettier

    # *.go
    go
    gopls
  ];
}
