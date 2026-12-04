# Changelog

All notable changes to the Minecraft Multi-Server System will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.0.0](https://github.com/d0whc3r/minecraft-servers/compare/v1.1.0...v2.0.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* per-server SERVER_PORT is gone; game ports are never published and there is no direct IP:port access anymore. RCON_PORT (unique, managed range 26565-26664) is now the only per-server port and is bound to 127.0.0.1.

### Features

* add 14 versioned Minecraft modpack profiles ([e43ca60](https://github.com/d0whc3r/minecraft-servers/commit/e43ca6014a01163e65d4230d00aea5c3674f2700))
* add 6 modpacks, verify versions, fix RCON port collision ([12c5221](https://github.com/d0whc3r/minecraft-servers/commit/12c5221e27cf4f64f277722fca26e84cbf063e06))
* Add backup and restore scripts for Minecraft server management ([eb20549](https://github.com/d0whc3r/minecraft-servers/commit/eb205496afd7cc0bc496b503d38a09d3db3c5d1f))
* add BATS test suite and related workflows for Minecraft server testing ([127ac57](https://github.com/d0whc3r/minecraft-servers/commit/127ac578ca62833bbd4975853fec1bdde0333b1e))
* add changed-modpacks script to determine modpacks for testing and update workflow to utilize it ([a9ceff2](https://github.com/d0whc3r/minecraft-servers/commit/a9ceff2475e0b07dfd371b56832df6c37c487657))
* add configuration and documentation for All The Mods 10 modpack ([6af7a69](https://github.com/d0whc3r/minecraft-servers/commit/6af7a69cfaa5dc860b4a00e06d2a0f561d69d799))
* Add configuration and documentation for My Hero Adventure modpack ([106e5d6](https://github.com/d0whc3r/minecraft-servers/commit/106e5d6e8567aa8c36cf7902f6952d043b209be7))
* Add configuration and documentation for new modpacks: Amazing FPS Booster, Solo Leveling - Reawakening, and Unofficial Dragon Block C ([a2e5191](https://github.com/d0whc3r/minecraft-servers/commit/a2e5191e9681e9659067e0b2ace54b7aec65ea35))
* Add configuration and documentation for Solo Leveling - Level Up modpack ([4d2d625](https://github.com/d0whc3r/minecraft-servers/commit/4d2d6256a7785be1950dc6d2b946ac31e16b6f13))
* Add configuration and documentation for Solo Leveling - Shadows modpack ([27db27d](https://github.com/d0whc3r/minecraft-servers/commit/27db27de34ff8e93e3c605826b9f8f396b4f9008))
* add configuration loading and chunking strategy for BATS test jobs ([70cfb46](https://github.com/d0whc3r/minecraft-servers/commit/70cfb4684a6c3dd974c29b8ad72e99b715cc7414))
* add CONTRIBUTING.md and LICENSE files for community guidelines and legal protection ([6a38f40](https://github.com/d0whc3r/minecraft-servers/commit/6a38f400a617eb9b394ed90c230b1e4c4b873c35))
* add generate-summary script for BATS test results and update workflow to use it ([4acbd8a](https://github.com/d0whc3r/minecraft-servers/commit/4acbd8a8ef87b2e8a1aac9d6479dc96e0f1cbd37))
* add GitHub Actions workflow for auto-publishing wiki and update documentation links ([ae668b4](https://github.com/d0whc3r/minecraft-servers/commit/ae668b4719b5d562c2d6c0753bf029c26170678a))
* add guide for adding new modpack configurations ([fcf73a0](https://github.com/d0whc3r/minecraft-servers/commit/fcf73a096df9d531d73be94ba52c437d9e690772))
* add Husky for pre-commit and pre-push hooks to enforce code quality ([20aaca4](https://github.com/d0whc3r/minecraft-servers/commit/20aaca475d6b046b5df249ae9db5551c692794c1))
* add initial configuration and documentation for Menagerie modpack ([a66f8b5](https://github.com/d0whc3r/minecraft-servers/commit/a66f8b55a2db84c2051fe11b8b388fb7f2a41a01))
* Add multi-configuration Minecraft server system documentation ([fa9e8c8](https://github.com/d0whc3r/minecraft-servers/commit/fa9e8c89ce2b1fd9f503deb8c85b829e1b02c3c8))
* Add operational doctrine and communication guidelines for AI coding agents ([592c813](https://github.com/d0whc3r/minecraft-servers/commit/592c813fa5dd9229aac3abfafd01bc2940781519))
* Add prune functionality to server management scripts and update configuration files ([4bf9aec](https://github.com/d0whc3r/minecraft-servers/commit/4bf9aecb9c0f49c57a7a2bddcf331825bdd02e89))
* add RCON support for all modpacks and update documentation ([66a7d4c](https://github.com/d0whc3r/minecraft-servers/commit/66a7d4c5596d89c04c111629c7d0892b32b1b35b))
* Add scripts for stopping Minecraft servers and validating configurations ([be16d4d](https://github.com/d0whc3r/minecraft-servers/commit/be16d4de683bcd8a84f8093ac1bdba1b9d64027e))
* add support for pinned modpack versions in configuration and update add-modpack script ([f2e857b](https://github.com/d0whc3r/minecraft-servers/commit/f2e857b4220237603c6687ca52212de116a31ece))
* Add tasks and phases for multi-configuration Minecraft server system ([0b579c8](https://github.com/d0whc3r/minecraft-servers/commit/0b579c891c755ff58ec79cc870e32e2875274e00))
* **cli:** embed and version the server profile catalog ([16e9b3c](https://github.com/d0whc3r/minecraft-servers/commit/16e9b3c7d20c440aabdc6e2dd7b794ae80dbe4d9))
* **cli:** run Minecraft servers from a standalone executable ([f692760](https://github.com/d0whc3r/minecraft-servers/commit/f6927602e0660657f498322c31f8a4df6374f734))
* create .env file for Docker Compose with required configuration for CI testing ([bd7bf4d](https://github.com/d0whc3r/minecraft-servers/commit/bd7bf4dcd8bc49e788bbc57e4ee9086830055948))
* enhance add-modpack script with --cf-file-id option and improve logging functions ([5d69afc](https://github.com/d0whc3r/minecraft-servers/commit/5d69afcb1d314dabe70a71ab92e4c751a11f6bbf))
* enhance BATS test suite with environment variable injection and improve documentation ([a9b1cd0](https://github.com/d0whc3r/minecraft-servers/commit/a9b1cd0984be81911e757259fe8e09680035e7fa))
* enhance caching strategy for BATS tests with Docker images and server data ([72be04f](https://github.com/d0whc3r/minecraft-servers/commit/72be04f9cbae43e691c096da847c20375e8499a9))
* enhance CI/CD pipeline with validation workflows and update documentation ([d86c677](https://github.com/d0whc3r/minecraft-servers/commit/d86c67790bd8259299dd26d3d0118881d772219d))
* enhance modpack configuration validation for AUTO_CURSEFORGE type ([7203918](https://github.com/d0whc3r/minecraft-servers/commit/720391823437ff9384278a3f5bee14db50f6f49e))
* Enhance server configuration management with new environment variables and port conflict validation ([935c5c2](https://github.com/d0whc3r/minecraft-servers/commit/935c5c2526a45b76778f5147d238ea6c802c811b))
* Enhance server configurations and diagnostics for modpacks, including memory adjustments and client-only warnings ([88d5adc](https://github.com/d0whc3r/minecraft-servers/commit/88d5adcec024e43f1d01fa8b223bedd845034002))
* Enhance server management scripts with new functions and improve stop-server options ([6af8e2d](https://github.com/d0whc3r/minecraft-servers/commit/6af8e2d58896b7bd5469995b684b7771ed5e84e9))
* enhance test matrix generation with chunking and JSON validation ([5ea3db2](https://github.com/d0whc3r/minecraft-servers/commit/5ea3db253112e906b320c2820693fc175a0b05b5))
* Implement multi-configuration setup for Minecraft servers with templates and scripts ([fdbca66](https://github.com/d0whc3r/minecraft-servers/commit/fdbca6655e8052b9f0a68d81bb5e66c87db9b818))
* improve .env file creation with environment variable checks and simplified formatting ([b7b144c](https://github.com/d0whc3r/minecraft-servers/commit/b7b144cdf40a10614df34358ad9877898688102d))
* improve web ([dc2398e](https://github.com/d0whc3r/minecraft-servers/commit/dc2398ea47418f42d5d2ce4418f5d66c0418edac))
* k8s configurations ([886de19](https://github.com/d0whc3r/minecraft-servers/commit/886de193e5b9664f58fc11b9963147981f74b7ce))
* Mark vanilla server deployment and world persistence tests as complete ([710e248](https://github.com/d0whc3r/minecraft-servers/commit/710e248c2b4f323d14aee8138c02b048d86e9464))
* **mcservers:** add panel subcommand to deploy self-hosted web panel in Docker ([d51c97d](https://github.com/d0whc3r/minecraft-servers/commit/d51c97dbbe66b9d6a094dbee51e437bf25a077e6))
* **mcservers:** integrate TUI, management HTTP API, and static GitHub Pages panel ([140ee7f](https://github.com/d0whc3r/minecraft-servers/commit/140ee7f62b46cb174c94e8c41b5ba56f48864327))
* multi improvements ([2dda36f](https://github.com/d0whc3r/minecraft-servers/commit/2dda36f4aeb31617a968b78af45fbf5f35b0be55))
* new modpacks ([9da40df](https://github.com/d0whc3r/minecraft-servers/commit/9da40dfb87a66dcbc648d0884c84f05b59d5c91f))
* optimize Docker image handling by pre-downloading required images and analyzing Java versions for modpacks ([854b92f](https://github.com/d0whc3r/minecraft-servers/commit/854b92f2259e80b57a8c5d3b7310ac76c481c6f8))
* refactor .env file creation using heredoc for improved readability and handle CF_API_KEY separately ([b7b67b1](https://github.com/d0whc3r/minecraft-servers/commit/b7b67b130775c56fb830ac033860fe5d33432b80))
* refactor BATS workflow to use modular scripts for configuration loading and test matrix generation ([ea45dd0](https://github.com/d0whc3r/minecraft-servers/commit/ea45dd01e4937299c957910ab7281290ffcb0bd9))
* Refactor script execution tests for clarity and improve setup process ([f36357b](https://github.com/d0whc3r/minecraft-servers/commit/f36357b1cffae890252f5a5b4c406f1d28518319))
* Remove obsolete server configuration files and update prune operation descriptions ([b905626](https://github.com/d0whc3r/minecraft-servers/commit/b905626e2297eff81077f2c4524b6b1f46be0790))
* remove redundant BATS installation step and update test execution command to use pnpm ([d69ceca](https://github.com/d0whc3r/minecraft-servers/commit/d69cecac8600211323f0f64eb767eb2d1d1d8d41))
* simplify .prettierignore by consolidating server file exclusions and adding missing entries ([e243f0a](https://github.com/d0whc3r/minecraft-servers/commit/e243f0a10076a3fdb381ce671f1582c9d11cb688))
* single entry point via mc-router, 7 new modpacks, TUI dashboard and web panel ([#28](https://github.com/d0whc3r/minecraft-servers/issues/28)) ([e953a00](https://github.com/d0whc3r/minecraft-servers/commit/e953a005608f02984156dae03ce6af445eab0021))
* **site:** make the Minecraft catalog discoverable ([de74371](https://github.com/d0whc3r/minecraft-servers/commit/de74371886517d55d5814691c59e7f96afc8f336))
* streamline BATS installation and enhance caching in workflows ([e56cb1c](https://github.com/d0whc3r/minecraft-servers/commit/e56cb1c024be2abc7db8fb67c7d1274e65aa65e7))
* update code quality validation to use linting and adjust documentation accordingly ([cebffd6](https://github.com/d0whc3r/minecraft-servers/commit/cebffd660a99e91ae2dce70518f17e76865be463))
* update Docker version to 28.5.2 and enhance configuration management in workflows ([15951ad](https://github.com/d0whc3r/minecraft-servers/commit/15951ad518177277d7347ac63917d329a17579cf))
* Update health check script to warn about low disk space only if the server container is running ([4df3a78](https://github.com/d0whc3r/minecraft-servers/commit/4df3a7880e009705a41107de35ba2314a371a8e2))
* update job timeouts in BATS workflow and adjust Java version for modpacks ([e39ba36](https://github.com/d0whc3r/minecraft-servers/commit/e39ba3627d5f76ee453d810366cc92aba2f1efed))
* Update Minecraft version requirements for modpacks and enhance documentation ([b6f6f0d](https://github.com/d0whc3r/minecraft-servers/commit/b6f6f0d6b04e2fc7712c3ee1048e734afbaec8e6))
* update pre-push hook to use quick test script and enhance README with package.json scripts documentation ([b1fa651](https://github.com/d0whc3r/minecraft-servers/commit/b1fa651ec73e285e64b73c87606447ec35ea3226))
* Update README and docker-compose for improved modpack support and configuration ([7dd3f47](https://github.com/d0whc3r/minecraft-servers/commit/7dd3f479670ea39e80ced086b5c04eb258d82a4e))
* update scripts and documentation to use 'docker compose' instead of 'docker-compose' ([52b7e85](https://github.com/d0whc3r/minecraft-servers/commit/52b7e855f0041a43b8165c62c0784fe5ecca76e5))
* update server ports for various modpacks to avoid conflicts ([3d20665](https://github.com/d0whc3r/minecraft-servers/commit/3d206651cb9f8bcefcc3f7cad398dcaac4f87fd8))
* **web,site:** redesign admin panel, add GitHub Pages site, and update skills ([3620f64](https://github.com/d0whc3r/minecraft-servers/commit/3620f64fe13c9636bf3462946cc4bcc2c458b8cb))


### Bug Fixes

* add new mods ([2da1b53](https://github.com/d0whc3r/minecraft-servers/commit/2da1b53adc67f3940c3cad506c777353dca659b2))
* adjust server port configurations for various modpacks to avoid conflicts ([6a38f40](https://github.com/d0whc3r/minecraft-servers/commit/6a38f400a617eb9b394ed90c230b1e4c4b873c35))
* back up container-owned data, stop lock leak, upgrade cobbleverse ([d8ce7af](https://github.com/d0whc3r/minecraft-servers/commit/d8ce7af97a0346812463d89c0f2a9432062329ae))
* charts update ([f8c2e0b](https://github.com/d0whc3r/minecraft-servers/commit/f8c2e0bb05e3c21655b16e159067eb419924980e))
* charts update ([9effcd9](https://github.com/d0whc3r/minecraft-servers/commit/9effcd9669baccc44f25f77f1498119b9b6e3882))
* **ci:** bump mc-router chart version and guard chart version bumps ([0982f30](https://github.com/d0whc3r/minecraft-servers/commit/0982f308ca94685466a9a752305555c1ba2025ef))
* **ci:** handle draft release tags and tighten workflow timeouts ([159d62b](https://github.com/d0whc3r/minecraft-servers/commit/159d62bb66ab0419183b74421109f5cf667bf59a))
* **deps:** clear every reported advisory in the web panel ([19ab52a](https://github.com/d0whc3r/minecraft-servers/commit/19ab52abb7ca61ffe56d2d8654f2927f8509d017))
* **deps:** update module charm.land/lipgloss/v2 to v2.1.1 ([f4d9df9](https://github.com/d0whc3r/minecraft-servers/commit/f4d9df9affa0400aa852726913d73ad3260d2072))
* improve mods ([30f7a34](https://github.com/d0whc3r/minecraft-servers/commit/30f7a34da5af510442738d4d527d67f9ca0e5704))
* improve testing ([2d24a0f](https://github.com/d0whc3r/minecraft-servers/commit/2d24a0fdf67eaa36a0646bd942f35464bf3cd877))
* improve web components ([80372cd](https://github.com/d0whc3r/minecraft-servers/commit/80372cd75b734396a561d73ef504ccbb36838d28))
* improves ([08e0073](https://github.com/d0whc3r/minecraft-servers/commit/08e00736cfaf045fce14be6521504580cbe3582a))
* java images fix ([47c19fe](https://github.com/d0whc3r/minecraft-servers/commit/47c19fea27d861a82adc94cc4d6fbbe49bf0b62d))
* k8s ([03d5fc1](https://github.com/d0whc3r/minecraft-servers/commit/03d5fc1cf70bd1dc5be84c3f7d8cf1b2c8dd5a58))
* k8s optimizations ([27f8306](https://github.com/d0whc3r/minecraft-servers/commit/27f8306d326340cd5f1c663bc630dc7570697bdd))
* k8s updates ([5b053af](https://github.com/d0whc3r/minecraft-servers/commit/5b053afb896070af64029a54ccd2fc164bb15b36))
* latest version ([ee677b1](https://github.com/d0whc3r/minecraft-servers/commit/ee677b1bb95d76e7eac3212b80d82c2eebcedd10))
* new mods ([d6189f0](https://github.com/d0whc3r/minecraft-servers/commit/d6189f0d05ca068436bb34a0b3374ff9557bbee0))
* remove unused test scripts from package.json ([7e16183](https://github.com/d0whc3r/minecraft-servers/commit/7e16183fa76ed751bb3eca07a8a8c8fdd716ccaf))
* restrict BATS test triggers to master branch only ([c2079ba](https://github.com/d0whc3r/minecraft-servers/commit/c2079ba5332967d1067287556f2fa85b0c5857bb))
* **scripts:** add portable mkdir lock fallback when flock is unavailable ([70f777c](https://github.com/d0whc3r/minecraft-servers/commit/70f777c16d7a048645323011796fbdc7639af174))
* **scripts:** avoid grep -q pipefail race in shell scripts ([416d89d](https://github.com/d0whc3r/minecraft-servers/commit/416d89d8ab83ca58d74e5d0e5b282e0d73a5a508))
* skill ([808a2dc](https://github.com/d0whc3r/minecraft-servers/commit/808a2dc997a798cc8c14508292dbe508749af483))
* skills ([59a1a4c](https://github.com/d0whc3r/minecraft-servers/commit/59a1a4c9fbb8aafad1a299e64b9d29d603e2e4ae))
* synchronize modpack metadata across web catalogs ([2a4353b](https://github.com/d0whc3r/minecraft-servers/commit/2a4353bf08701664520a2854ca2921d917226d0a))
* update BATS test execution to remove verbose output and clarify comments ([7acced4](https://github.com/d0whc3r/minecraft-servers/commit/7acced484b23fca2f80cd879e180cca2e97b04f2))
* update image ([63ef034](https://github.com/d0whc3r/minecraft-servers/commit/63ef0348d4bb35ab5fec287c16f299428fc48895))
* update Node.js version to 22 and remove pnpm version input from setup action ([6dacf2e](https://github.com/d0whc3r/minecraft-servers/commit/6dacf2e5211d9ee7815794216316440d379f257c))
* Update server name in vanilla configuration and enhance script execution timeout handling ([5f5b6aa](https://github.com/d0whc3r/minecraft-servers/commit/5f5b6aa39f0f4ed74d681a5ca2ae678c7b61f659))
* update test cases for script syntax validation and enhance pre-push test details ([2226816](https://github.com/d0whc3r/minecraft-servers/commit/2226816b6cc3b9b5500adc27b5c295b8ed80d44a))
* web updates ([d11a9c2](https://github.com/d0whc3r/minecraft-servers/commit/d11a9c29b42ac0d4b3ea6af963e8ca745b79a48f))
* working ([9699569](https://github.com/d0whc3r/minecraft-servers/commit/9699569595610ba8723989acfc3ecf513ab45a2f))

## [1.1.0](https://github.com/d0whc3r/minecraft-servers/compare/v1.0.0...v1.1.0) (2026-12-04)


### Features

* **mcservers:** add panel subcommand to deploy self-hosted web panel in Docker ([d51c97d](https://github.com/d0whc3r/minecraft-servers/commit/d51c97dbbe66b9d6a094dbee51e437bf25a077e6))
* **mcservers:** integrate TUI, management HTTP API, and static GitHub Pages panel ([140ee7f](https://github.com/d0whc3r/minecraft-servers/commit/140ee7f62b46cb174c94e8c41b5ba56f48864327))


### Bug Fixes

* **ci:** handle draft release tags and tighten workflow timeouts ([159d62b](https://github.com/d0whc3r/minecraft-servers/commit/159d62bb66ab0419183b74421109f5cf667bf59a))

## 1.0.0 (2026-12-03)


### ⚠ BREAKING CHANGES

* per-server SERVER_PORT is gone; game ports are never published and there is no direct IP:port access anymore. RCON_PORT (unique, managed range 26565-26664) is now the only per-server port and is bound to 127.0.0.1.

### Features

* add 14 versioned Minecraft modpack profiles ([e43ca60](https://github.com/d0whc3r/minecraft-servers/commit/e43ca6014a01163e65d4230d00aea5c3674f2700))
* add 6 modpacks, verify versions, fix RCON port collision ([12c5221](https://github.com/d0whc3r/minecraft-servers/commit/12c5221e27cf4f64f277722fca26e84cbf063e06))
* Add backup and restore scripts for Minecraft server management ([eb20549](https://github.com/d0whc3r/minecraft-servers/commit/eb205496afd7cc0bc496b503d38a09d3db3c5d1f))
* add BATS test suite and related workflows for Minecraft server testing ([127ac57](https://github.com/d0whc3r/minecraft-servers/commit/127ac578ca62833bbd4975853fec1bdde0333b1e))
* add changed-modpacks script to determine modpacks for testing and update workflow to utilize it ([a9ceff2](https://github.com/d0whc3r/minecraft-servers/commit/a9ceff2475e0b07dfd371b56832df6c37c487657))
* add configuration and documentation for All The Mods 10 modpack ([6af7a69](https://github.com/d0whc3r/minecraft-servers/commit/6af7a69cfaa5dc860b4a00e06d2a0f561d69d799))
* Add configuration and documentation for My Hero Adventure modpack ([106e5d6](https://github.com/d0whc3r/minecraft-servers/commit/106e5d6e8567aa8c36cf7902f6952d043b209be7))
* Add configuration and documentation for new modpacks: Amazing FPS Booster, Solo Leveling - Reawakening, and Unofficial Dragon Block C ([a2e5191](https://github.com/d0whc3r/minecraft-servers/commit/a2e5191e9681e9659067e0b2ace54b7aec65ea35))
* Add configuration and documentation for Solo Leveling - Level Up modpack ([4d2d625](https://github.com/d0whc3r/minecraft-servers/commit/4d2d6256a7785be1950dc6d2b946ac31e16b6f13))
* Add configuration and documentation for Solo Leveling - Shadows modpack ([27db27d](https://github.com/d0whc3r/minecraft-servers/commit/27db27de34ff8e93e3c605826b9f8f396b4f9008))
* add configuration loading and chunking strategy for BATS test jobs ([70cfb46](https://github.com/d0whc3r/minecraft-servers/commit/70cfb4684a6c3dd974c29b8ad72e99b715cc7414))
* add CONTRIBUTING.md and LICENSE files for community guidelines and legal protection ([6a38f40](https://github.com/d0whc3r/minecraft-servers/commit/6a38f400a617eb9b394ed90c230b1e4c4b873c35))
* add generate-summary script for BATS test results and update workflow to use it ([4acbd8a](https://github.com/d0whc3r/minecraft-servers/commit/4acbd8a8ef87b2e8a1aac9d6479dc96e0f1cbd37))
* add GitHub Actions workflow for auto-publishing wiki and update documentation links ([ae668b4](https://github.com/d0whc3r/minecraft-servers/commit/ae668b4719b5d562c2d6c0753bf029c26170678a))
* add guide for adding new modpack configurations ([fcf73a0](https://github.com/d0whc3r/minecraft-servers/commit/fcf73a096df9d531d73be94ba52c437d9e690772))
* add Husky for pre-commit and pre-push hooks to enforce code quality ([20aaca4](https://github.com/d0whc3r/minecraft-servers/commit/20aaca475d6b046b5df249ae9db5551c692794c1))
* add initial configuration and documentation for Menagerie modpack ([a66f8b5](https://github.com/d0whc3r/minecraft-servers/commit/a66f8b55a2db84c2051fe11b8b388fb7f2a41a01))
* Add multi-configuration Minecraft server system documentation ([fa9e8c8](https://github.com/d0whc3r/minecraft-servers/commit/fa9e8c89ce2b1fd9f503deb8c85b829e1b02c3c8))
* Add operational doctrine and communication guidelines for AI coding agents ([592c813](https://github.com/d0whc3r/minecraft-servers/commit/592c813fa5dd9229aac3abfafd01bc2940781519))
* Add prune functionality to server management scripts and update configuration files ([4bf9aec](https://github.com/d0whc3r/minecraft-servers/commit/4bf9aecb9c0f49c57a7a2bddcf331825bdd02e89))
* add RCON support for all modpacks and update documentation ([66a7d4c](https://github.com/d0whc3r/minecraft-servers/commit/66a7d4c5596d89c04c111629c7d0892b32b1b35b))
* Add scripts for stopping Minecraft servers and validating configurations ([be16d4d](https://github.com/d0whc3r/minecraft-servers/commit/be16d4de683bcd8a84f8093ac1bdba1b9d64027e))
* add support for pinned modpack versions in configuration and update add-modpack script ([f2e857b](https://github.com/d0whc3r/minecraft-servers/commit/f2e857b4220237603c6687ca52212de116a31ece))
* Add tasks and phases for multi-configuration Minecraft server system ([0b579c8](https://github.com/d0whc3r/minecraft-servers/commit/0b579c891c755ff58ec79cc870e32e2875274e00))
* **cli:** embed and version the server profile catalog ([16e9b3c](https://github.com/d0whc3r/minecraft-servers/commit/16e9b3c7d20c440aabdc6e2dd7b794ae80dbe4d9))
* **cli:** run Minecraft servers from a standalone executable ([f692760](https://github.com/d0whc3r/minecraft-servers/commit/f6927602e0660657f498322c31f8a4df6374f734))
* create .env file for Docker Compose with required configuration for CI testing ([bd7bf4d](https://github.com/d0whc3r/minecraft-servers/commit/bd7bf4dcd8bc49e788bbc57e4ee9086830055948))
* enhance add-modpack script with --cf-file-id option and improve logging functions ([5d69afc](https://github.com/d0whc3r/minecraft-servers/commit/5d69afcb1d314dabe70a71ab92e4c751a11f6bbf))
* enhance BATS test suite with environment variable injection and improve documentation ([a9b1cd0](https://github.com/d0whc3r/minecraft-servers/commit/a9b1cd0984be81911e757259fe8e09680035e7fa))
* enhance caching strategy for BATS tests with Docker images and server data ([72be04f](https://github.com/d0whc3r/minecraft-servers/commit/72be04f9cbae43e691c096da847c20375e8499a9))
* enhance CI/CD pipeline with validation workflows and update documentation ([d86c677](https://github.com/d0whc3r/minecraft-servers/commit/d86c67790bd8259299dd26d3d0118881d772219d))
* enhance modpack configuration validation for AUTO_CURSEFORGE type ([7203918](https://github.com/d0whc3r/minecraft-servers/commit/720391823437ff9384278a3f5bee14db50f6f49e))
* Enhance server configuration management with new environment variables and port conflict validation ([935c5c2](https://github.com/d0whc3r/minecraft-servers/commit/935c5c2526a45b76778f5147d238ea6c802c811b))
* Enhance server configurations and diagnostics for modpacks, including memory adjustments and client-only warnings ([88d5adc](https://github.com/d0whc3r/minecraft-servers/commit/88d5adcec024e43f1d01fa8b223bedd845034002))
* Enhance server management scripts with new functions and improve stop-server options ([6af8e2d](https://github.com/d0whc3r/minecraft-servers/commit/6af8e2d58896b7bd5469995b684b7771ed5e84e9))
* enhance test matrix generation with chunking and JSON validation ([5ea3db2](https://github.com/d0whc3r/minecraft-servers/commit/5ea3db253112e906b320c2820693fc175a0b05b5))
* Implement multi-configuration setup for Minecraft servers with templates and scripts ([fdbca66](https://github.com/d0whc3r/minecraft-servers/commit/fdbca6655e8052b9f0a68d81bb5e66c87db9b818))
* improve .env file creation with environment variable checks and simplified formatting ([b7b144c](https://github.com/d0whc3r/minecraft-servers/commit/b7b144cdf40a10614df34358ad9877898688102d))
* improve web ([dc2398e](https://github.com/d0whc3r/minecraft-servers/commit/dc2398ea47418f42d5d2ce4418f5d66c0418edac))
* k8s configurations ([886de19](https://github.com/d0whc3r/minecraft-servers/commit/886de193e5b9664f58fc11b9963147981f74b7ce))
* Mark vanilla server deployment and world persistence tests as complete ([710e248](https://github.com/d0whc3r/minecraft-servers/commit/710e248c2b4f323d14aee8138c02b048d86e9464))
* multi improvements ([2dda36f](https://github.com/d0whc3r/minecraft-servers/commit/2dda36f4aeb31617a968b78af45fbf5f35b0be55))
* new modpacks ([9da40df](https://github.com/d0whc3r/minecraft-servers/commit/9da40dfb87a66dcbc648d0884c84f05b59d5c91f))
* optimize Docker image handling by pre-downloading required images and analyzing Java versions for modpacks ([854b92f](https://github.com/d0whc3r/minecraft-servers/commit/854b92f2259e80b57a8c5d3b7310ac76c481c6f8))
* refactor .env file creation using heredoc for improved readability and handle CF_API_KEY separately ([b7b67b1](https://github.com/d0whc3r/minecraft-servers/commit/b7b67b130775c56fb830ac033860fe5d33432b80))
* refactor BATS workflow to use modular scripts for configuration loading and test matrix generation ([ea45dd0](https://github.com/d0whc3r/minecraft-servers/commit/ea45dd01e4937299c957910ab7281290ffcb0bd9))
* Refactor script execution tests for clarity and improve setup process ([f36357b](https://github.com/d0whc3r/minecraft-servers/commit/f36357b1cffae890252f5a5b4c406f1d28518319))
* Remove obsolete server configuration files and update prune operation descriptions ([b905626](https://github.com/d0whc3r/minecraft-servers/commit/b905626e2297eff81077f2c4524b6b1f46be0790))
* remove redundant BATS installation step and update test execution command to use pnpm ([d69ceca](https://github.com/d0whc3r/minecraft-servers/commit/d69cecac8600211323f0f64eb767eb2d1d1d8d41))
* simplify .prettierignore by consolidating server file exclusions and adding missing entries ([e243f0a](https://github.com/d0whc3r/minecraft-servers/commit/e243f0a10076a3fdb381ce671f1582c9d11cb688))
* single entry point via mc-router, 7 new modpacks, TUI dashboard and web panel ([#28](https://github.com/d0whc3r/minecraft-servers/issues/28)) ([e953a00](https://github.com/d0whc3r/minecraft-servers/commit/e953a005608f02984156dae03ce6af445eab0021))
* **site:** make the Minecraft catalog discoverable ([de74371](https://github.com/d0whc3r/minecraft-servers/commit/de74371886517d55d5814691c59e7f96afc8f336))
* streamline BATS installation and enhance caching in workflows ([e56cb1c](https://github.com/d0whc3r/minecraft-servers/commit/e56cb1c024be2abc7db8fb67c7d1274e65aa65e7))
* update code quality validation to use linting and adjust documentation accordingly ([cebffd6](https://github.com/d0whc3r/minecraft-servers/commit/cebffd660a99e91ae2dce70518f17e76865be463))
* update Docker version to 28.5.2 and enhance configuration management in workflows ([15951ad](https://github.com/d0whc3r/minecraft-servers/commit/15951ad518177277d7347ac63917d329a17579cf))
* Update health check script to warn about low disk space only if the server container is running ([4df3a78](https://github.com/d0whc3r/minecraft-servers/commit/4df3a7880e009705a41107de35ba2314a371a8e2))
* update job timeouts in BATS workflow and adjust Java version for modpacks ([e39ba36](https://github.com/d0whc3r/minecraft-servers/commit/e39ba3627d5f76ee453d810366cc92aba2f1efed))
* Update Minecraft version requirements for modpacks and enhance documentation ([b6f6f0d](https://github.com/d0whc3r/minecraft-servers/commit/b6f6f0d6b04e2fc7712c3ee1048e734afbaec8e6))
* update pre-push hook to use quick test script and enhance README with package.json scripts documentation ([b1fa651](https://github.com/d0whc3r/minecraft-servers/commit/b1fa651ec73e285e64b73c87606447ec35ea3226))
* Update README and docker-compose for improved modpack support and configuration ([7dd3f47](https://github.com/d0whc3r/minecraft-servers/commit/7dd3f479670ea39e80ced086b5c04eb258d82a4e))
* update scripts and documentation to use 'docker compose' instead of 'docker-compose' ([52b7e85](https://github.com/d0whc3r/minecraft-servers/commit/52b7e855f0041a43b8165c62c0784fe5ecca76e5))
* update server ports for various modpacks to avoid conflicts ([3d20665](https://github.com/d0whc3r/minecraft-servers/commit/3d206651cb9f8bcefcc3f7cad398dcaac4f87fd8))
* **web,site:** redesign admin panel, add GitHub Pages site, and update skills ([3620f64](https://github.com/d0whc3r/minecraft-servers/commit/3620f64fe13c9636bf3462946cc4bcc2c458b8cb))


### Bug Fixes

* add new mods ([2da1b53](https://github.com/d0whc3r/minecraft-servers/commit/2da1b53adc67f3940c3cad506c777353dca659b2))
* adjust server port configurations for various modpacks to avoid conflicts ([6a38f40](https://github.com/d0whc3r/minecraft-servers/commit/6a38f400a617eb9b394ed90c230b1e4c4b873c35))
* back up container-owned data, stop lock leak, upgrade cobbleverse ([d8ce7af](https://github.com/d0whc3r/minecraft-servers/commit/d8ce7af97a0346812463d89c0f2a9432062329ae))
* charts update ([f8c2e0b](https://github.com/d0whc3r/minecraft-servers/commit/f8c2e0bb05e3c21655b16e159067eb419924980e))
* charts update ([9effcd9](https://github.com/d0whc3r/minecraft-servers/commit/9effcd9669baccc44f25f77f1498119b9b6e3882))
* **ci:** bump mc-router chart version and guard chart version bumps ([0982f30](https://github.com/d0whc3r/minecraft-servers/commit/0982f308ca94685466a9a752305555c1ba2025ef))
* **deps:** clear every reported advisory in the web panel ([19ab52a](https://github.com/d0whc3r/minecraft-servers/commit/19ab52abb7ca61ffe56d2d8654f2927f8509d017))
* **deps:** update module charm.land/lipgloss/v2 to v2.1.1 ([f4d9df9](https://github.com/d0whc3r/minecraft-servers/commit/f4d9df9affa0400aa852726913d73ad3260d2072))
* improve mods ([30f7a34](https://github.com/d0whc3r/minecraft-servers/commit/30f7a34da5af510442738d4d527d67f9ca0e5704))
* improve testing ([2d24a0f](https://github.com/d0whc3r/minecraft-servers/commit/2d24a0fdf67eaa36a0646bd942f35464bf3cd877))
* improve web components ([80372cd](https://github.com/d0whc3r/minecraft-servers/commit/80372cd75b734396a561d73ef504ccbb36838d28))
* improves ([08e0073](https://github.com/d0whc3r/minecraft-servers/commit/08e00736cfaf045fce14be6521504580cbe3582a))
* java images fix ([47c19fe](https://github.com/d0whc3r/minecraft-servers/commit/47c19fea27d861a82adc94cc4d6fbbe49bf0b62d))
* k8s ([03d5fc1](https://github.com/d0whc3r/minecraft-servers/commit/03d5fc1cf70bd1dc5be84c3f7d8cf1b2c8dd5a58))
* k8s optimizations ([27f8306](https://github.com/d0whc3r/minecraft-servers/commit/27f8306d326340cd5f1c663bc630dc7570697bdd))
* k8s updates ([5b053af](https://github.com/d0whc3r/minecraft-servers/commit/5b053afb896070af64029a54ccd2fc164bb15b36))
* latest version ([ee677b1](https://github.com/d0whc3r/minecraft-servers/commit/ee677b1bb95d76e7eac3212b80d82c2eebcedd10))
* new mods ([d6189f0](https://github.com/d0whc3r/minecraft-servers/commit/d6189f0d05ca068436bb34a0b3374ff9557bbee0))
* remove unused test scripts from package.json ([7e16183](https://github.com/d0whc3r/minecraft-servers/commit/7e16183fa76ed751bb3eca07a8a8c8fdd716ccaf))
* restrict BATS test triggers to master branch only ([c2079ba](https://github.com/d0whc3r/minecraft-servers/commit/c2079ba5332967d1067287556f2fa85b0c5857bb))
* **scripts:** add portable mkdir lock fallback when flock is unavailable ([70f777c](https://github.com/d0whc3r/minecraft-servers/commit/70f777c16d7a048645323011796fbdc7639af174))
* **scripts:** avoid grep -q pipefail race in shell scripts ([416d89d](https://github.com/d0whc3r/minecraft-servers/commit/416d89d8ab83ca58d74e5d0e5b282e0d73a5a508))
* skill ([808a2dc](https://github.com/d0whc3r/minecraft-servers/commit/808a2dc997a798cc8c14508292dbe508749af483))
* skills ([59a1a4c](https://github.com/d0whc3r/minecraft-servers/commit/59a1a4c9fbb8aafad1a299e64b9d29d603e2e4ae))
* synchronize modpack metadata across web catalogs ([2a4353b](https://github.com/d0whc3r/minecraft-servers/commit/2a4353bf08701664520a2854ca2921d917226d0a))
* update BATS test execution to remove verbose output and clarify comments ([7acced4](https://github.com/d0whc3r/minecraft-servers/commit/7acced484b23fca2f80cd879e180cca2e97b04f2))
* update image ([63ef034](https://github.com/d0whc3r/minecraft-servers/commit/63ef0348d4bb35ab5fec287c16f299428fc48895))
* update Node.js version to 22 and remove pnpm version input from setup action ([6dacf2e](https://github.com/d0whc3r/minecraft-servers/commit/6dacf2e5211d9ee7815794216316440d379f257c))
* Update server name in vanilla configuration and enhance script execution timeout handling ([5f5b6aa](https://github.com/d0whc3r/minecraft-servers/commit/5f5b6aa39f0f4ed74d681a5ca2ae678c7b61f659))
* update test cases for script syntax validation and enhance pre-push test details ([2226816](https://github.com/d0whc3r/minecraft-servers/commit/2226816b6cc3b9b5500adc27b5c295b8ed80d44a))
* web updates ([d11a9c2](https://github.com/d0whc3r/minecraft-servers/commit/d11a9c29b42ac0d4b3ea6af963e8ca745b79a48f))
* working ([9699569](https://github.com/d0whc3r/minecraft-servers/commit/9699569595610ba8723989acfc3ecf513ab45a2f))

## [Unreleased]

### Fixed

- `restore.sh` integrity check never passed when run from the repo root: the
  sha256 checksum stores a bare filename, so verification now runs from the
  backup's own directory
- `auto-restart.sh` aborted on its first restart (`((count++))` returning 1
  under `set -e`); the monitor now survives full check cycles
- `health-check.sh --json` emitted the JSON array markers to stderr, producing
  unusable output; the whole array now lands on stdout (`jq`-ready)
- `list-servers.sh --format=json` built JSON by string interpolation (no
  escaping); objects are now assembled with `jq`
- The Go TUI broke on podman and older Docker CLIs: `docker ps --format`
  used the `{{.Label "key"}}` function; it now reads `{{.Labels}}` and parses
  the `mc-router.host` entry itself
- All management scripts work from any working directory (paths derive from
  the script location instead of `$PWD`)
- `add-modpack.sh --rcon-port` rejected free ports by consulting the global
  conflict checker; it now checks only the requested port, and port
  auto-assignment is serialized against concurrent runs
- `stop-server.sh` failed on a live server: `docker_compose_down` did not load
  the per-server env file, so Compose aborted with
  `required variable SERVER_CONFIG_FILE is missing a value`
- `backup.sh` and `restore.sh` failed when the data directory belongs to the
  container user (mode 600 files): tar and chown now run inside a throwaway
  container, and restore swaps the directory only after a clean extraction
- Server operation locks leaked into `conmon`: `start-server.sh`,
  `restart-server.sh`, `backup.sh` and `restore.sh` passed the flock
  descriptor (FD 9) to the container supervisor, which held it for the
  lifetime of the server and blocked the next backup, restore, or start.
  Container-spawning commands now close FD 9

### Security

- Web panel dependencies: `astro` 7.4.4 → 7.4.13 and `@astrojs/node`
  11.1.9 → 11.1.14, plus workspace overrides that pin `sharp` to 0.35.5 and
  `source-map-js` to 1.2.2. `pnpm audit` now reports no known vulnerabilities
- Per-server operation locks (`flock`): backup, restore, start, stop and
  restart serialize per server so a backup can no longer archive a mid-write
  world or race a restore
- `validate-config.sh` rejects the default `RCON_PASSWORD=minecraft` (opt out
  for throwaway environments with `MC_ALLOW_DEFAULT_RCON_PASSWORD=1`)
- `k8s-bootstrap.sh` no longer prints the generated RCON password to stdout
  and reads `CF_API_KEY` with hidden input
- `k8s-bootstrap.sh` / `k8s-install.sh` TCP probes pass host/port as shell
  positional args instead of interpolating them into `bash -c`
- Panel sessions are revocable: tokens carry the auth record's
  `tokenVersion`, bumped whenever credentials change; the generated
  first-boot password is now 128-bit
- Panel container mounts the Docker socket read-only and runs with
  `no-new-privileges`; `docker-compose.yml` re-enables
  `restart: unless-stopped` and adds a per-server `mem_limit` derived from
  the JVM heap (`DOCKER_MEM_LIMIT` to override)

### Changed

- `cobbleverse` updated to COBBLEVERSE 1.8.1 (`MODRINTH_VERSION=3H4vNHWe`).
  The athena/fusion force-include and the c2me exclusion still apply to the
  new manifest
- CI: pnpm store cache enabled, new Go job (gofmt/vet/test), shellcheck and
  actionlint gates in `code-quality.yml`
- `minecraft-server` Helm chart: memory requests/limits derived from
  `env.MEMORY` when `resources` is empty, `automountServiceAccountToken:
  false`, backup sidecar receives only RCON credentials (chart 0.2.0)
- `pnpm test` runs the fast bats suite; `pnpm run test:full` launches the
  full server-startup E2E suite
- `engines.node` raised to `>=20.6.0` (the start script uses
  `node --env-file-if-exists`)

### Added

- `superheroes-rpg` profile for SuperHeroes RPG `1.21.1-10.8.0` (NeoForge
  21.1.268, Minecraft 1.21.1, Java 21, 10G). The author blocks distribution,
  so the profile installs from a manual `CF_MODPACK_ZIP`
- `docs/ADDING_SERVER_ENV.md` documents the step-by-step procedure to add a new server environment, with the `add-server-env` skill and agent for AI-assisted runs
- Initial release of Minecraft Multi-Server System
- Support for 14+ pre-configured modpacks
- Automated backup system with integrity verification
- Health monitoring and auto-restart capabilities
- Template-based Docker Compose orchestration
- Comprehensive management scripts
- GitHub Actions CI/CD pipeline with parallel testing
- Extensive documentation and guides
- 6 new top-downloaded servers: `better-mc-bmc4`, `prominence-2`, `pixelmon`,
  `deceasedcraft`, `cursed-walking` and `all-the-mods-10-sky`
- 7 new trending servers (2026 community picks): `stoneblock4` (FTB StoneBlock 4),
  `dawncraft`, `better-mc-bmc5`, `all-the-mods-11`, `homestead`,
  `zombie-invade-100-days` and `cobblemon`
- New `add-modpack.sh` templates (`bmc4`, `pixelmon`, `atm10sky`, `deceasedcraft`,
  `cursed-walking`) with Modrinth template support
- **mc-router single entry point**: all servers sit behind `itzg/mc-router`
  (`docker-compose.router.yml`, managed by `./scripts/router.sh`); players connect
  once to `MC_ROUTER_PORT` (25565) and routes are chosen by hostname
  (`<server>.<MC_ROUTER_DOMAIN>`, auto-discovered from container labels).
  [nip.io](https://nip.io) (`MC_ROUTER_DOMAIN=<lan-ip>.nip.io`) is the recommended
  no-domain setup for LAN/remote play — zero DNS or hosts-file configuration;
  `router.sh start/status` prints the exact nip.io domain to use
- Router deployment aligned with the upstream `itzg/mc-router` README: host
  timezone (`TZ`) passed for local log timestamps, `router.sh routes` sends the
  documented `Accept: application/json` header, socket-group docs use
  `stat -c '%g' /var/run/docker.sock`, and `docs/ROUTER.md` now documents the
  built-in scanner rate-limit, the full REST API, and unused-but-available
  features (multi-hostname labels, webhooks, metrics, Docker auto-scaling)
- Router settings in `.env` (`MC_ROUTER_DOMAIN`, `MC_ROUTER_PORT`,
  `MC_ROUTER_API_PORT`, `MC_ROUTER_DOCKER_GID` — see `.env.example` and
  `docs/ROUTER.md`)
- **Terminal UI**: `./scripts/tui.sh` (or `pnpm tui`) builds and launches `mc-tui`,
  a Go/Bubble Tea dashboard to start, stop, restart, back up, filter servers,
  follow container logs and open an RCON console — reusing the management
  scripts; headless output available via `bin/mc-tui --dump table|json`.
  Source lives in `apps/tui` as a pnpm workspace package (`@minecraft-servers/tui`)
- **pnpm workspace**: root `pnpm-workspace.yaml` now groups `apps/*` (the TUI)
  and `web` (the Astro management panel) into a single workspace

### Changed

- **CI pipeline split by cost**: the fast BATS suite (`tests/bats/config-validation.bats`,
  no server startup) now runs on every push/PR in `bats-tests.yml`; the heavy
  end-to-end startup test (`tests/bats/server-startup.bats`, `US1-TC007`) moved
  to a manual `e2e-tests.yml` workflow. All workflow shell logic was extracted
  from the YAML into `scripts/ci/` (`load-config.sh`, `generate-test-matrix.sh`,
  `pull-minecraft-images.sh`, `generate-summary.sh`, `create-test-env.sh`,
  `filter-modpacks.sh`) so the pipeline logic is versioned and testable like
  any other script
- `pnpm run test:quick` and `make test-sh` run the full fast suite
  (`config-validation.bats`) instead of a name filter over the old monolithic file
- **Web panel tables on TanStack Table v9**: `DataTable` now declares features,
  row models and filter-fn registries up front (`tableFeatures`/`useTable`) and
  exports a `DataTableColumn` type; Dashboard and AdminApp adopt it
- Root `package.json` trimmed: dead `docker:*`, `ci`, `test:verbose`,
  `dev:setup`, `backup:all` and redundant `web:*`/`tui:build` filters removed
  (use the workspace filter or `scripts/tui.sh` directly); engines now require
  pnpm >= 10
- **Router-only architecture**: all game traffic goes through mc-router, always.
  The per-server `SERVER_PORT` variable is gone from every config — servers have
  no game port at all, and `RCON_PORT` (unique, managed range 26565-26664,
  loopback-only) is the only per-server port left. `add-modpack.sh` auto-assigns
  `RCON_PORT` directly (`--rcon-port=` replaces `--port=`)
- mc-router is mandatory infrastructure: `MC_ROUTER_ENABLED` and
  `MC_ROUTER_PUBLISH_PORTS` (hybrid mode) were removed along with
  `docker-compose.published-ports.yml`; there is no direct `IP:port` access
- [nip.io](https://nip.io) (`MC_ROUTER_DOMAIN=<lan-ip>.nip.io`) is the recommended
  setup without an own domain: zero DNS or hosts-file configuration for LAN/remote
  players; `router.sh start/status` prints the exact domain to use
- Legacy dead settings removed from `.env.example` (`BASE_PORT`, `NETWORK_NAME`,
  `COMPOSE_PROJECT_NAME` — none were read by the scripts)
- RCON ports are bound to `127.0.0.1` — host-local admin only, not exposed to the network
- `list-servers.sh` shows the route hostname as the connection address and includes
  `route` in JSON output (the `port` field is gone); `add-modpack.sh` prints the
  new server's route
- Verified every server against live CurseForge/Modrinth/Paper/Mojang APIs (2026-09-06)
- `my-hero-adventure`: corrected MC version 1.12.2 → 1.16.5 (the pack's only
  release, MHA-1.0.0, targets 1.16.5)
- `unofficial-dragon-block-c`: corrected MC version 1.12.2 → 1.7.10 (Dragon
  Block C is a 1.7.10 mod; latest pack 4.1.25)
- `solo-leveling-reawakening`: MC 1.20.1 → 1.21.1 (SLR 1.7.7 moved to
  NeoForge 1.21.1)
- `slimes-adventure`: MC 1.19.2 (Forge) → 1.21.1 (Fabric); modpack 1.13.x
  dropped Forge
- `vanilla`: Paper 1.20.4 → 26.2 (latest stable Mojang/Paper release)
- Modpack files without an explicit pin (`CF_FILE_ID` / `MODRINTH_MODPACK_VERSION`)
  auto-download the latest release on start; verified pins for
  `plants-vs-zombies` (3.2.0) and `deceasedcraft` (5.10.17) point at the
  current latest

### Deprecated

- N/A

### Removed

- `SERVER_PORT` from every server config — game traffic has no per-server port
- `MC_ROUTER_ENABLED`, `MC_ROUTER_PUBLISH_PORTS` and
  `docker-compose.published-ports.yml` — the router always runs and game ports
  are never published
- CI `prepare-images` job and Docker-image/server-data caches — the image cache
  was never shared between jobs of the same run, and cached world data risked
  stale-state false positives; E2E runners now pull the tags they need
  (`scripts/ci/pull-minecraft-images.sh`) and always start from clean data
- Dead keys in `.github/workflows/config` (`CHUNK_STRATEGY`, `CACHE_*`,
  `ARTIFACT_RETENTION_DAYS`, `ENABLE_DEBUG_LOGS`, `VERBOSE_TEST_OUTPUT` — none
  were read by any workflow)

### Fixed

- `start-server.sh` now exports `RCON_PORT` to Docker Compose so each server binds
  its own RCON port (`SERVER_PORT + 1000`) instead of every server colliding on 25575
- `add-modpack.sh` writes a valid `SERVER_NAME` (server slug, not the display name)
  and includes `RCON_PORT` in generated configs

### Security

- N/A

## [1.0.0] - 2025-11-10

### Added

- Complete Docker-based multi-server system
- Pre-configured modpacks from CurseForge and Modrinth
- Automated backup and restore functionality
- Health monitoring with auto-restart
- Comprehensive validation and troubleshooting tools
- GitHub Actions CI/CD with parallel testing
- Full documentation suite
- MIT License
- Contributing guidelines and code of conduct

### Technical Details

- Template-based orchestration supporting unlimited servers
- Isolated server configurations and data
- BATS testing framework integration
- pnpm dependency management
- Docker Compose v2 compatibility
- Bash 4.0+ script compatibility

---

## Types of Changes

- `Added` for new features
- `Changed` for changes in existing functionality
- `Deprecated` for soon-to-be removed features
- `Removed` for now removed features
- `Fixed` for any bug fixes
- `Security` in case of vulnerabilities

## Version Format

This project uses [Semantic Versioning](https://semver.org/):

- **MAJOR.MINOR.PATCH** (e.g., 1.2.3)
- **MAJOR**: Breaking changes
- **MINOR**: New features, backward compatible
- **PATCH**: Bug fixes, backward compatible
