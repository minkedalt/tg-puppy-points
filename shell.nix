let
  rev = "d9479961b0aad699cf4ab2f6b5b4d8751dabeaea";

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

    # *.{md,yaml}
    prettier

    # *.go
    go
    gopls
    delve

    # *.sql
    sqlc
    goose
    sqlite
    pgformatter
  ];

  shellHook = ''
    export EXECIGNORE=/usr/bin/go

    export GOROOT="${pkgs.go}/share/go"

    export GOPATH="$PWD/.go"
    export PATH="$GOPATH/bin:$PATH"
  '';
}
