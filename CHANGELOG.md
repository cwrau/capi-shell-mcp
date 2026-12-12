# Changelog

## [3.2.0](https://github.com/cwrau/capi-shell-mcp/compare/v3.1.0...v3.2.0) (2026-12-12)


### Features

* allow wait and rollout status/history in read-only kubectl ([b7a11c3](https://github.com/cwrau/capi-shell-mcp/commit/b7a11c35067cd7ae3145f54867b23bc16fb6adbb))
* check the read-only kubectl allowlist against kubectl's command tree ([3a6c4f6](https://github.com/cwrau/capi-shell-mcp/commit/3a6c4f62b705703a0b2c024bdeacb9feb713d7c3))


### Bug Fixes

* **deps:** update module github.com/google/jsonschema-go to v0.4.4 ([#57](https://github.com/cwrau/capi-shell-mcp/issues/57)) ([949f1a8](https://github.com/cwrau/capi-shell-mcp/commit/949f1a81b286e2fbdab76f4559c127ce661796ec))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.1 ([#54](https://github.com/cwrau/capi-shell-mcp/issues/54)) ([0cb829b](https://github.com/cwrau/capi-shell-mcp/commit/0cb829bf4f859ab6d2f929ec06cf20f416f6bf54))

## [3.1.0](https://github.com/cwrau/capi-shell-mcp/compare/v3.0.2...v3.1.0) (2026-12-02)


### Features

* give the monitoring tools the read-only fan-out rules ([1ab20ae](https://github.com/cwrau/capi-shell-mcp/commit/1ab20aefe852ce71ebf97d87df852ab39ef9789a))


### Bug Fixes

* **deps:** update kubernetes monorepo to v0.37.3 ([#51](https://github.com/cwrau/capi-shell-mcp/issues/51)) ([b3a27c6](https://github.com/cwrau/capi-shell-mcp/commit/b3a27c6ce82c7734fac8a19fac607320a2e4bc16))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.0 ([#52](https://github.com/cwrau/capi-shell-mcp/issues/52)) ([1bfe694](https://github.com/cwrau/capi-shell-mcp/commit/1bfe694e5e8620f4db2115e6b09608d057c08de9))
* read the proxy's socket table path atomically ([8470839](https://github.com/cwrau/capi-shell-mcp/commit/847083955e4daacdde00d8a52feb6cb8c5f28946))
* stop the toolsets probing every cluster when the daemon starts ([01d0839](https://github.com/cwrau/capi-shell-mcp/commit/01d0839559d8301c816424f7d95723d2d068d279))
* wait for the API server to answer through a new tunnel ([b09af60](https://github.com/cwrau/capi-shell-mcp/commit/b09af60c632b561a29bd090ba1a797b3403f611b))

## [3.0.2](https://github.com/cwrau/capi-shell-mcp/compare/v3.0.1...v3.0.2) (2026-11-25)


### Bug Fixes

* build and reset monitoring configs under one lock ([f7f4023](https://github.com/cwrau/capi-shell-mcp/commit/f7f4023e36d9d12ea7ff84ea89a4931392e3f307))

## [3.0.1](https://github.com/cwrau/capi-shell-mcp/compare/v3.0.0...v3.0.1) (2026-11-25)


### Bug Fixes

* harden admin-routed read tools and the monitoring tools ([0ea413c](https://github.com/cwrau/capi-shell-mcp/commit/0ea413c9bac6e315dff1823001ebdeff77124a79))
* match the whole connection to find who calls the monitoring proxy ([e75ac79](https://github.com/cwrau/capi-shell-mcp/commit/e75ac79fe273f1d81496b36d717248dbc8401bd9))

## [3.0.0](https://github.com/cwrau/capi-shell-mcp/compare/v2.1.0...v3.0.0) (2026-11-25)


### ⚠ BREAKING CHANGES

* return jq output as a JSON value in result instead of text in stdout
* impersonate the read-only ServiceAccount instead of minting tokens
* kubectl-only exec_in_cluster_readonly with a generated, configurable read-only role

### Features

* add a read-only loopback proxy to the monitoring services of a cluster ([59049c8](https://github.com/cwrau/capi-shell-mcp/commit/59049c8de0a44cb79c397d90235c44157da2a60c))
* add ignore_errors to the exec tools ([6f2363a](https://github.com/cwrau/capi-shell-mcp/commit/6f2363aae371b3a22a0d55ff2caf197570b08d1b))
* impersonate the read-only ServiceAccount instead of minting tokens ([c370e9d](https://github.com/cwrau/capi-shell-mcp/commit/c370e9d1e2a4a132e2c8f10a1fa3192cb768cbbc))
* kubectl-only exec_in_cluster_readonly with a generated, configurable read-only role ([e8f89b5](https://github.com/cwrau/capi-shell-mcp/commit/e8f89b573cd0a3a319bfe1e3734c87853dfb7bd0))
* reload config on SIGHUP and wire it through the systemd units ([441b8b5](https://github.com/cwrau/capi-shell-mcp/commit/441b8b5efd7859fd1afef644054b088282a909ab))
* return jq output as a JSON value in result instead of text in stdout ([b9446a7](https://github.com/cwrau/capi-shell-mcp/commit/b9446a76bcc65e727f8ac35e36bb1f249460a970))
* run read-only tools that need withheld subresources with admin credentials ([a13506c](https://github.com/cwrau/capi-shell-mcp/commit/a13506c4b207969346942c2ed0b29f8605d99845))
* serve the metrics, alerts, logs and traces tools per cluster ([02f1301](https://github.com/cwrau/capi-shell-mcp/commit/02f1301c555b1b3a18046ffcf466899e598c8d82))


### Bug Fixes

* **deps:** update kubernetes monorepo to v0.37.2 ([#40](https://github.com/cwrau/capi-shell-mcp/issues/40)) ([950d93b](https://github.com/cwrau/capi-shell-mcp/commit/950d93b0abbe6ad5d3e1c14b070bfca624df9556))
* **deps:** update module github.com/containers/kubernetes-mcp-server to v0.0.69 ([#38](https://github.com/cwrau/capi-shell-mcp/issues/38)) ([553e41c](https://github.com/cwrau/capi-shell-mcp/commit/553e41c5048f0de831e755c9641cb37c96c87608))
* **deps:** update module github.com/containers/kubernetes-mcp-server to v0.1.1 ([#41](https://github.com/cwrau/capi-shell-mcp/issues/41)) ([230fa7f](https://github.com/cwrau/capi-shell-mcp/commit/230fa7f6ac3f6f582c29d007c5ae98636bd1a6c6))
* **deps:** update module github.com/containers/kubernetes-mcp-server to v0.1.2 ([#42](https://github.com/cwrau/capi-shell-mcp/issues/42)) ([e210a41](https://github.com/cwrau/capi-shell-mcp/commit/e210a415ab8bd6cf92581ea68899da5f12b4dd15))
* **deps:** update module github.com/containers/kubernetes-mcp-server to v0.1.3 ([#45](https://github.com/cwrau/capi-shell-mcp/issues/45)) ([396898d](https://github.com/cwrau/capi-shell-mcp/commit/396898d0814846e9b69a281747c41d67233fda10))
* **deps:** update module github.com/itchyny/gojq to v0.12.20 ([#43](https://github.com/cwrau/capi-shell-mcp/issues/43)) ([03d5a0f](https://github.com/cwrau/capi-shell-mcp/commit/03d5a0f39e86f726e69df578d91f8d05f1a2ceb2))
* **deps:** update module golang.org/x/sync to v0.25.0 ([#44](https://github.com/cwrau/capi-shell-mcp/issues/44)) ([84f440f](https://github.com/cwrau/capi-shell-mcp/commit/84f440fe933d484e0e6e5151b967e91a0816b123))
* keep nothing fetched under the old config across a reload ([0d8b914](https://github.com/cwrau/capi-shell-mcp/commit/0d8b914b8c8610e2bc80ad4e129613468cd0a634))

## [2.1.0](https://github.com/cwrau/capi-shell-mcp/compare/v2.0.0...v2.1.0) (2026-10-23)


### Features

* bundle systemd unit files into release tarballs ([75570c7](https://github.com/cwrau/capi-shell-mcp/commit/75570c716761cdde697e8276935238c26d363fe7))
* include LICENSE in release tarballs ([47c03b2](https://github.com/cwrau/capi-shell-mcp/commit/47c03b2e90d2515b4e89625f59852b40246bb7c9))


### Bug Fixes

* **deps:** update kubernetes monorepo to v0.37.1 ([#33](https://github.com/cwrau/capi-shell-mcp/issues/33)) ([0c496da](https://github.com/cwrau/capi-shell-mcp/commit/0c496da885b31133dc8d727013d73784ab5963aa))
* **deps:** update module github.com/containers/kubernetes-mcp-server to v0.0.68 ([#37](https://github.com/cwrau/capi-shell-mcp/issues/37)) ([44008fa](https://github.com/cwrau/capi-shell-mcp/commit/44008fa11ed55869129b0b0b81ad000392bd50ef))
* **deps:** update module golang.org/x/sync to v0.24.0 ([#36](https://github.com/cwrau/capi-shell-mcp/issues/36)) ([8c0d189](https://github.com/cwrau/capi-shell-mcp/commit/8c0d189ce47adc553a7b65aff93b18527f1b49e8))
* strip debug symbols from release binaries ([a86a3d9](https://github.com/cwrau/capi-shell-mcp/commit/a86a3d95ad3d3d4b1e4b96baeb6f2e881468b288))

## [2.0.0](https://github.com/cwrau/capi-shell-mcp/compare/v1.0.0...v2.0.0) (2026-09-25)


### ⚠ BREAKING CHANGES

* rewrite in Go, embedding kubernetes-mcp-server's tools
* rename capo-shell-mcp to capi-shell-mcp

### Features

* add read-only functions ([c732445](https://github.com/cwrau/capi-shell-mcp/commit/c73244561c2179025833c4c41ec1045752987754))
* attach npm pack tarball to GitHub releases ([08af99b](https://github.com/cwrau/capi-shell-mcp/commit/08af99b374556e4d601ef6f09a7e30bee492790f))
* bundle runtime deps into the release tarball ([c03f77b](https://github.com/cwrau/capi-shell-mcp/commit/c03f77be0395869849acc84168430378bc2238f6))
* enable renovate ([786ecbb](https://github.com/cwrau/capi-shell-mcp/commit/786ecbb19d3d99613ca44c0d0733996b0ecd1e9b))
* initial commit ([f731ee2](https://github.com/cwrau/capi-shell-mcp/commit/f731ee2492a8c75ff19ea48ea47bddcc603cd2af))
* read sshuttle host from plugins.api-endpoint-proxy.sshuttle.host, matching the real capi-shell CLI ([c9f3a9c](https://github.com/cwrau/capi-shell-mcp/commit/c9f3a9c4d2568b1e56f69ddc3104910f60e0338c))
* reconcile existing systemd-managed proxies on daemon startup ([716b5da](https://github.com/cwrau/capi-shell-mcp/commit/716b5da80690ffd9c77b8d9f51cb38bc5da77195))
* rename capo-shell-mcp to capi-shell-mcp ([dfe8bb7](https://github.com/cwrau/capi-shell-mcp/commit/dfe8bb7a056fce40681bbaba5f6ccd39253027c3))
* replace stdio transport with a persistent HTTP daemon ([1073fb5](https://github.com/cwrau/capi-shell-mcp/commit/1073fb5a997333f8e1e7d2074dfdae022f6c7eed))
* rewrite in Go, embedding kubernetes-mcp-server's tools ([608bd78](https://github.com/cwrau/capi-shell-mcp/commit/608bd78176f4d7e92db82e7fb8df05ba86c94f99))
* setup release-please and CI ([4c2e13b](https://github.com/cwrau/capi-shell-mcp/commit/4c2e13b81484425c5e6bfac449359187ccac0cdd))
* spawn proxies via systemd-run when running under systemd ([691e3d0](https://github.com/cwrau/capi-shell-mcp/commit/691e3d05099e0140266d763097f31e3450a13337))
* update node version ([2087933](https://github.com/cwrau/capi-shell-mcp/commit/2087933fb283f9a886d92f6513520a4b731628b4))
* use native api calls ([333f471](https://github.com/cwrau/capi-shell-mcp/commit/333f4711876b2a44bdaec7a37b278d645e8d66bc))


### Bug Fixes

* add NotifyAccess=all so systemd-notify from a child process is accepted ([1458351](https://github.com/cwrau/capi-shell-mcp/commit/1458351086b2d9944c180f32d685764c4971a330))
* adjust branch ([0156aff](https://github.com/cwrau/capi-shell-mcp/commit/0156aff1480f2c6e0c162546024e73c83208f580))
* bump @kubernetes/client-node to v2 and vitest to v5 ([10315e6](https://github.com/cwrau/capi-shell-mcp/commit/10315e65a0c992bf549d1ab56386109f3da20bdf))
* correct reconciliation TTL parsing and fire-and-forget teardown ([1df2a92](https://github.com/cwrau/capi-shell-mcp/commit/1df2a92471685a5b15c6904c56401a27a1415dc8))
* dedup concurrent ensureProxy calls for the same key ([e604fb9](https://github.com/cwrau/capi-shell-mcp/commit/e604fb9a3f56394b6f5c028b3bca89381229fb6e))
* exclude tests and dts/map output from published package ([24c6705](https://github.com/cwrau/capi-shell-mcp/commit/24c67050b361a758de2b6c7e10ea22b86a908a3a))
* harden daemon startup/shutdown and document host-header constraint ([98870ac](https://github.com/cwrau/capi-shell-mcp/commit/98870acd8d236d10963cdccc37e5718b264628a2))
* make dist/index.js self-executing via shebang, matching the bin field ([d07d811](https://github.com/cwrau/capi-shell-mcp/commit/d07d811d5b65924c4adf6032d8ede915b0a8ce79))
* management_clusters config as name-to-config map ([b35fcf4](https://github.com/cwrau/capi-shell-mcp/commit/b35fcf45e3a1c9705f06f74bf21481c01bca9b9c))
* override @hono/node-server to patch path-traversal advisory ([0451294](https://github.com/cwrau/capi-shell-mcp/commit/0451294722743b26e04d885d711893d83c32063d))
* pin npm@11.13.0 via packageManager and sync lockfile ([7764868](https://github.com/cwrau/capi-shell-mcp/commit/7764868bbd422a0732e7ae6eb4052a7e7005d3b0))
* strip all bare-* prebuilds, not just non-Linux ones ([5c546b6](https://github.com/cwrau/capi-shell-mcp/commit/5c546b6ea4cff2309fdc7bb6350c10f6f34a522b))
* sync lockfile and bump CI action versions ([6091e7c](https://github.com/cwrau/capi-shell-mcp/commit/6091e7c69578ccc932a4f2b26c2c1d5df639be02))
* update dependencies to clear npm audit vulnerabilities ([a687188](https://github.com/cwrau/capi-shell-mcp/commit/a68718831760a817cf70c4990039da06c8c5a77a))

## [1.0.0](https://github.com/cwrau/capi-shell-mcp/compare/capi-shell-mcp-v0.4.0...capi-shell-mcp-v1.0.0) (2026-09-22)


### ⚠ BREAKING CHANGES

* rename capo-shell-mcp to capi-shell-mcp

### Features

* add read-only functions ([c732445](https://github.com/cwrau/capi-shell-mcp/commit/c73244561c2179025833c4c41ec1045752987754))
* enable renovate ([786ecbb](https://github.com/cwrau/capi-shell-mcp/commit/786ecbb19d3d99613ca44c0d0733996b0ecd1e9b))
* initial commit ([f731ee2](https://github.com/cwrau/capi-shell-mcp/commit/f731ee2492a8c75ff19ea48ea47bddcc603cd2af))
* read sshuttle host from plugins.api-endpoint-proxy.sshuttle.host, matching the real capi-shell CLI ([c9f3a9c](https://github.com/cwrau/capi-shell-mcp/commit/c9f3a9c4d2568b1e56f69ddc3104910f60e0338c))
* reconcile existing systemd-managed proxies on daemon startup ([716b5da](https://github.com/cwrau/capi-shell-mcp/commit/716b5da80690ffd9c77b8d9f51cb38bc5da77195))
* rename capo-shell-mcp to capi-shell-mcp ([dfe8bb7](https://github.com/cwrau/capi-shell-mcp/commit/dfe8bb7a056fce40681bbaba5f6ccd39253027c3))
* replace stdio transport with a persistent HTTP daemon ([1073fb5](https://github.com/cwrau/capi-shell-mcp/commit/1073fb5a997333f8e1e7d2074dfdae022f6c7eed))
* setup release-please and CI ([4c2e13b](https://github.com/cwrau/capi-shell-mcp/commit/4c2e13b81484425c5e6bfac449359187ccac0cdd))
* spawn proxies via systemd-run when running under systemd ([691e3d0](https://github.com/cwrau/capi-shell-mcp/commit/691e3d05099e0140266d763097f31e3450a13337))
* update node version ([2087933](https://github.com/cwrau/capi-shell-mcp/commit/2087933fb283f9a886d92f6513520a4b731628b4))
* use native api calls ([333f471](https://github.com/cwrau/capi-shell-mcp/commit/333f4711876b2a44bdaec7a37b278d645e8d66bc))


### Bug Fixes

* add NotifyAccess=all so systemd-notify from a child process is accepted ([1458351](https://github.com/cwrau/capi-shell-mcp/commit/1458351086b2d9944c180f32d685764c4971a330))
* adjust branch ([0156aff](https://github.com/cwrau/capi-shell-mcp/commit/0156aff1480f2c6e0c162546024e73c83208f580))
* bump @kubernetes/client-node to v2 and vitest to v5 ([10315e6](https://github.com/cwrau/capi-shell-mcp/commit/10315e65a0c992bf549d1ab56386109f3da20bdf))
* correct reconciliation TTL parsing and fire-and-forget teardown ([1df2a92](https://github.com/cwrau/capi-shell-mcp/commit/1df2a92471685a5b15c6904c56401a27a1415dc8))
* dedup concurrent ensureProxy calls for the same key ([e604fb9](https://github.com/cwrau/capi-shell-mcp/commit/e604fb9a3f56394b6f5c028b3bca89381229fb6e))
* exclude tests and dts/map output from published package ([24c6705](https://github.com/cwrau/capi-shell-mcp/commit/24c67050b361a758de2b6c7e10ea22b86a908a3a))
* harden daemon startup/shutdown and document host-header constraint ([98870ac](https://github.com/cwrau/capi-shell-mcp/commit/98870acd8d236d10963cdccc37e5718b264628a2))
* make dist/index.js self-executing via shebang, matching the bin field ([d07d811](https://github.com/cwrau/capi-shell-mcp/commit/d07d811d5b65924c4adf6032d8ede915b0a8ce79))
* management_clusters config as name-to-config map ([b35fcf4](https://github.com/cwrau/capi-shell-mcp/commit/b35fcf45e3a1c9705f06f74bf21481c01bca9b9c))
* override @hono/node-server to patch path-traversal advisory ([0451294](https://github.com/cwrau/capi-shell-mcp/commit/0451294722743b26e04d885d711893d83c32063d))
* pin npm@11.13.0 via packageManager and sync lockfile ([7764868](https://github.com/cwrau/capi-shell-mcp/commit/7764868bbd422a0732e7ae6eb4052a7e7005d3b0))
* sync lockfile and bump CI action versions ([6091e7c](https://github.com/cwrau/capi-shell-mcp/commit/6091e7c69578ccc932a4f2b26c2c1d5df639be02))
* update dependencies to clear npm audit vulnerabilities ([a687188](https://github.com/cwrau/capi-shell-mcp/commit/a68718831760a817cf70c4990039da06c8c5a77a))

## [0.4.0](https://github.com/cwrau/capo-shell-mcp/compare/capo-shell-mcp-v0.3.0...capo-shell-mcp-v0.4.0) (2026-07-23)


### Features

* use native api calls ([333f471](https://github.com/cwrau/capo-shell-mcp/commit/333f4711876b2a44bdaec7a37b278d645e8d66bc))


### Bug Fixes

* override @hono/node-server to patch path-traversal advisory ([0451294](https://github.com/cwrau/capo-shell-mcp/commit/0451294722743b26e04d885d711893d83c32063d))

## [0.3.0](https://github.com/cwrau/capo-shell-mcp/compare/capo-shell-mcp-v0.2.0...capo-shell-mcp-v0.3.0) (2026-07-01)


### Features

* add read-only functions ([c732445](https://github.com/cwrau/capo-shell-mcp/commit/c73244561c2179025833c4c41ec1045752987754))

## [0.2.0](https://github.com/cwrau/capo-shell-mcp/compare/capo-shell-mcp-v0.1.0...capo-shell-mcp-v0.2.0) (2026-06-23)


### Features

* enable renovate ([786ecbb](https://github.com/cwrau/capo-shell-mcp/commit/786ecbb19d3d99613ca44c0d0733996b0ecd1e9b))
* initial commit ([f731ee2](https://github.com/cwrau/capo-shell-mcp/commit/f731ee2492a8c75ff19ea48ea47bddcc603cd2af))
* setup release-please and CI ([4c2e13b](https://github.com/cwrau/capo-shell-mcp/commit/4c2e13b81484425c5e6bfac449359187ccac0cdd))
* update node version ([2087933](https://github.com/cwrau/capo-shell-mcp/commit/2087933fb283f9a886d92f6513520a4b731628b4))


### Bug Fixes

* adjust branch ([0156aff](https://github.com/cwrau/capo-shell-mcp/commit/0156aff1480f2c6e0c162546024e73c83208f580))
* pin npm@11.13.0 via packageManager and sync lockfile ([7764868](https://github.com/cwrau/capo-shell-mcp/commit/7764868bbd422a0732e7ae6eb4052a7e7005d3b0))
* sync lockfile and bump CI action versions ([6091e7c](https://github.com/cwrau/capo-shell-mcp/commit/6091e7c69578ccc932a4f2b26c2c1d5df639be02))
