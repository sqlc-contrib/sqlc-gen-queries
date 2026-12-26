# Changelog

## [0.5.2](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.5.1...v0.5.2) (2026-12-26)


### Bug Fixes

* align CI/hygiene and resolve P0 bugs ([#114](https://github.com/sqlc-contrib/sqlc-gen-queries/issues/114)) ([e5dba9f](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/e5dba9ffb652a2ac849e902731c23a7134acabfd))

## [0.5.1](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.5.0...v0.5.1) (2026-12-16)


### Bug Fixes

* **ci:** read APP_CLIENT_ID from vars instead of secrets ([00f447f](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/00f447f802837634341e56d98dba1e4c27b3dcaf))

## [0.5.0](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.4.0...v0.5.0) (2026-11-07)


### Features

* **ci:** push the Nix build to Cachix, and merge with the App token ([#97](https://github.com/sqlc-contrib/sqlc-gen-queries/issues/97)) ([e409818](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/e4098183d590e9be07a4c27b3c946843faa5d8d7))

## [0.4.0](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.3.1...v0.4.0) (2026-10-27)


### Features

* leave a generated column out of the writes, marked by its comment ([1aa8e14](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/1aa8e147919e4aa82f58fe92b8b6310bf4ac53ae))

## [0.3.1](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.3.0...v0.3.1) (2026-10-09)


### Bug Fixes

* **template:** cast the update_mask argument to text[] ([#85](https://github.com/sqlc-contrib/sqlc-gen-queries/issues/85)) ([599606c](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/599606c8ae1fbf195e42531f4d6463607dc1fdb0))

## [0.3.0](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.2.4...v0.3.0) (2026-06-08)


### Features

* restructure queries config into include/exclude lists ([697f49e](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/697f49e0633251879bcdc65b48f122a5cd6430d1))

## [0.2.4](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.2.3...v0.2.4) (2026-06-08)


### Bug Fixes

* **flake:** refresh vendorHash after gomod bumps ([96299d5](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/96299d5f10acaba8bb3bc077896e035b6b1053ac))

## [0.2.3](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.2.2...v0.2.3) (2026-05-05)


### Bug Fixes

* **flake:** refresh vendorHash after gomod bump ([1c9bf3c](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/1c9bf3cac8f76ad7e8eb6fb1e038084e7d1d46a7))
* **github:** correct action versions in update.yml ([2fdbdaa](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/2fdbdaa1e4a91682ee62e8edc9e05f8eed1a5c8a))

## [0.2.2](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.2.1...v0.2.2) (2026-04-24)


### Bug Fixes

* clarify list query comment markers and add stability notes ([17dc9c9](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/17dc9c9c43e8a98c81ef6cd2a267c1e1e4abc2bc))

## [0.2.1](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.2.0...v0.2.1) (2026-04-24)


### Bug Fixes

* rename limit/offset narg args to take/skip ([bc21237](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/bc21237e6c52a0a0aa32e6d6b6d2951d85c1b11a))

## [0.2.0](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.1.0...v0.2.0) (2026-04-24)


### Features

* rewrite list queries with comment-marker placeholders ([4026f85](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/4026f85eeb08cca7775a337c07dda8e8fca033a7))

## [0.1.0](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.0.5...v0.1.0) (2026-04-16)


### Features

* distinguish foreign key indexes from other non-unique indexes ([00775d5](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/00775d5b34b4f35b1bc808275c5355c1bba4c9a8))

## [0.0.5](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.0.4...v0.0.5) (2026-04-16)


### Bug Fixes

* update nix vendorHash for changed go dependencies ([0efbf12](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/0efbf12a74820d3c20a908f4e92dc592fa894a31))

## [0.0.4](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.0.3...v0.0.4) (2026-04-16)


### Features

* make list queries included by default ([d7104a8](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/d7104a83bb53103e608692c2d0a5e624e1faa0f6))


### Bug Fixes

* use full git history in build job for octocov to push coverage files ([4a64ffe](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/4a64ffef8cecc6a6605aed0e08234ae805da7711))

## [0.0.3](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.0.2...v0.0.3) (2026-03-17)


### Bug Fixes

* squeeze consecutive blank lines in generated output ([be78ef4](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/be78ef41d726deae69ba92711ccf90259296cdc5))

## [0.0.2](https://github.com/sqlc-contrib/sqlc-gen-queries/compare/v0.0.1...v0.0.2) (2026-03-13)


### Features

* add SQL query template generation with CRUD operations ([de0b1d8](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/de0b1d869938fa191459a5355803fed5705bddbb))
* **config:** support multiple config file locations ([4328412](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/4328412d4cf2aed6c86adf30f407dc40687cee20))
* implement CLI application with config and catalog loading ([12e573f](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/12e573ffbbcac0a884f121987d7aefba411c965f))
* **inflect:** add singular and plural forms for "quota" ([3259507](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/325950769af180ec3797cfa6be630f6a479812fa))
* rework config to use queries allowlist instead of skip_queries blocklist ([0b29e6a](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/0b29e6a9955bdb3813e54fa8006ec8996ccc07e9))
* **sqlc:** add GetNonPrimaryKeyColumns method to filter primary keys from updates ([fdb05fd](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/fdb05fd43da0ea587252f89a5d0f7234137ed4c5))
* **sqlc:** add skip_queries configuration for selective query generation ([8879fd7](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/8879fd758cce67a669e8e56b45d0210569f30908))


### Bug Fixes

* **ci:** add report.path so octocov tracks generated files for push ([13968fe](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/13968fe79f1c58f316209cf60dad3fb5d0ca97e4))
* **ci:** reorganize octocov output into .github/octocov/ directory ([929ce65](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/929ce65c0692cb9765bb1eb1f6098311acc7e07f))
* **ci:** restore octocov badge config and lower coverage threshold to 80% ([c041571](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/c041571a9bd524604399fa8641b37a441707d35c))
* **template:** add blank line separators between generated query blocks ([feb407b](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/feb407b1dba9ea4e626e0b6d631f926d1cc79c76))
* **test:** add missing config_test_exclude.yaml fixture ([#17](https://github.com/sqlc-contrib/sqlc-gen-queries/issues/17)) ([2579c1e](https://github.com/sqlc-contrib/sqlc-gen-queries/commit/2579c1e89c30f6b9d345287949fbda22795eb4bf))
