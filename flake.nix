{
  description = "bjornstack development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-darwin" ];
      forEachSystem = nixpkgs.lib.genAttrs systems;
    in
    {
      devShells = forEachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          # Update on purpose: the newest stable minor nixpkgs has.
          python = pkgs.python315;
          go = pkgs.go_1_27;
        in
        {
          default = pkgs.mkShell {
            packages = [
              python go pkgs.uv pkgs.jq
              # The scripts use GNU flags (stat -c, date -d); macOS gets them here.
              pkgs.coreutils pkgs.gnused pkgs.gawk pkgs.gnugrep pkgs.findutils
              pkgs.gnutar pkgs.diffutils pkgs.bash pkgs.util-linux pkgs.getconf
            ];
            # script/bootstrap re-runs itself through nix develop until it sees
            # this; without it, bootstrap never stops.
            FLAKE_DEV_SHELL = "bjornstack";
            UV_PYTHON = "${python}/bin/python3";
            UV_PYTHON_DOWNLOADS = "never";
          };
        });
    };
}
