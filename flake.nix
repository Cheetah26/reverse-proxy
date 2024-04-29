{
  description = "Uncomplicated reverse proxy";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-23.11";
    utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, utils }:
    utils.lib.eachDefaultSystem(system:
      let
        pkgs = import nixpkgs { inherit system; };
      in
        {
          packages = 
            rec {
              backend = pkgs.buildGoModule {
                name = "reverse-proxy";
                src = ./src;
                vendorHash = null;
              };
              frontend = pkgs.buildNpmPackage {
                name = "reverse-proxy";
                src = ./frontend;
                npmDepsHash = "sha256-fAIK1ts6itubyJnww55XLngzuEHVU2c8SBSgyj2Vtf8=";
                nodejs = pkgs.nodejs_20;
              };
              docker = pkgs.dockerTools.buildImage {
                name = "cheetah26/reverse-proxy";
                tag = "latest";
                copyToRoot = pkgs.buildEnv {
                  name = "default-config";
                  paths = [
                    ./src
                    "${frontend}/lib/node_modules/webui"
                  ];
                  pathsToLink = [ "/default" "/webui" ];
                };
                config = {
                  Cmd = [ "${pkgs.bash}/bin/bash" "/default/entrypoint.sh" ];
                  Env = [
                    "PATH=${backend}/bin:${pkgs.coreutils}/bin"
                    "CONFIG_LOCATION=/config/config.json"
                  ];
                  ExposedPorts = {
                    "8080" = {};
                    "8443" = {};
                  };
                };
              };
              default = docker;
            };
      }
    );
}
