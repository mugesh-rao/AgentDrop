# Third-party notices

AgentDrop is released under the [MIT License](LICENSE.md). It uses the open-source packages below, each under its own license.
The full license texts ship with each package in its source repository and in the Go, npm and Cargo caches used to build AgentDrop.

Generated from the dependency graph of this repository by `scripts/third_party_notices.py`. Regenerate it when dependencies change.

A few packages use the **MPL-2.0** (`cssparser`, `selectors`, `dtoa-short`, `option-ext` and related, plus `lightningcss`, which is only used while building). MPL-2.0 applies to those files only; their source is available from crates.io and npm.

## Go (daemon and relay)

| Package | Version | License |
| :--- | :--- | :--- |
| `connectrpc.com/connect` | v1.21.1 | Apache-2.0 |
| `github.com/danieljoos/wincred` | v1.2.3 | MIT |
| `github.com/dustin/go-humanize` | v1.1.0 | MIT |
| `github.com/godbus/dbus/v5` | v5.2.2 | BSD |
| `github.com/google/jsonschema-go` | v0.4.3 | MIT |
| `github.com/google/uuid` | v1.6.0 | BSD |
| `github.com/gorilla/websocket` | v1.5.3 | BSD |
| `github.com/jackc/pgpassfile` | v1.0.0 | MIT |
| `github.com/jackc/pgservicefile` | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| `github.com/jackc/pgx/v5` | v5.13.0 | MIT |
| `github.com/jackc/puddle/v2` | v2.2.3 | MIT |
| `github.com/jotfs/fastcdc-go` | v0.2.0 | Apache-2.0 |
| `github.com/klauspost/cpuid/v2` | v2.0.12 | MIT |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT |
| `github.com/mfridman/interpolate` | v0.2.0 | MIT |
| `github.com/modelcontextprotocol/go-sdk` | v1.8.0 | Apache-2.0 / MIT |
| `github.com/ncruces/go-strftime` | v1.1.0 | MIT |
| `github.com/oklog/ulid/v2` | v2.1.2 | Apache-2.0 |
| `github.com/pressly/goose/v3` | v3.30.2 | MIT |
| `github.com/reearth/ygo (vendored in internal/ydoc/ygo)` | v1.57.1 | MIT |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | BSD |
| `github.com/segmentio/asm` | v1.2.1 | MIT |
| `github.com/segmentio/encoding` | v0.5.4 | MIT |
| `github.com/yosida95/uritemplate/v3` | v3.0.2 | BSD |
| `github.com/yuin/goldmark` | v1.8.7 | MIT |
| `github.com/zalando/go-keyring` | v0.2.8 | MIT |
| `github.com/zeebo/blake3` | v0.2.4 | CC0-1.0 |
| `go.uber.org/multierr` | v1.11.0 | MIT |
| `golang.org/x/crypto` | v0.59.0 | BSD |
| `golang.org/x/oauth2` | v0.35.0 | BSD |
| `golang.org/x/sync` | v0.25.0 | BSD |
| `golang.org/x/sys` | v0.50.0 | BSD |
| `golang.org/x/text` | v0.44.0 | BSD |
| `golang.org/x/time` | v0.15.0 | BSD |
| `google.golang.org/protobuf` | v1.36.12 | BSD |
| `modernc.org/libc` | v1.80.2 | BSD |
| `modernc.org/mathutil` | v1.7.1 | BSD |
| `modernc.org/memory` | v1.12.1 | BSD-3-Clause |
| `modernc.org/sqlite` | v1.63.0 | BSD-3-Clause; bundles SQLite (public domain) and sqlite-vec (MIT) |

## JavaScript (desktop UI)

| Package | Version | License |
| :--- | :--- | :--- |
| `@bufbuild/protobuf` | 2.17.0 | (Apache-2.0 AND BSD-3-Clause) |
| `@connectrpc/connect` | 2.3.0 | Apache-2.0 |
| `@connectrpc/connect-web` | 2.3.0 | Apache-2.0 |
| `@hugeicons/core-free-icons` | 4.4.0 | MIT |
| `@hugeicons/react` | 1.1.10 | MIT |
| `@jridgewell/gen-mapping` | 0.3.13 | MIT |
| `@jridgewell/remapping` | 2.3.5 | MIT |
| `@jridgewell/resolve-uri` | 3.1.3 | MIT |
| `@jridgewell/sourcemap-codec` | 1.6.0 | MIT |
| `@jridgewell/trace-mapping` | 0.3.31 | MIT |
| `@oxc-project/types` | 0.160.0 | MIT |
| `@reduxjs/toolkit` | 2.15.0 | MIT |
| `@rolldown/binding-win32-x64-msvc` | 1.3.4 | MIT |
| `@rolldown/pluginutils` | 1.1.1 | MIT |
| `@standard-schema/spec` | 1.1.0 | MIT |
| `@standard-schema/utils` | 0.3.0 | MIT |
| `@tailwindcss/node` | 4.3.5 | MIT |
| `@tailwindcss/oxide` | 4.3.5 | MIT |
| `@tailwindcss/oxide-wasm32-wasi` | 4.3.5 | MIT |
| `@tailwindcss/oxide-win32-x64-msvc` | 4.3.5 | MIT |
| `@tailwindcss/vite` | 4.3.5 | MIT |
| `@tauri-apps/api` | 2.12.5 | Apache-2.0 OR MIT |
| `@types/d3-array` | 3.2.2 | MIT |
| `@types/d3-color` | 3.1.3 | MIT |
| `@types/d3-ease` | 3.0.2 | MIT |
| `@types/d3-interpolate` | 3.0.4 | MIT |
| `@types/d3-path` | 3.1.1 | MIT |
| `@types/d3-scale` | 4.0.9 | MIT |
| `@types/d3-shape` | 3.2.0 | MIT |
| `@types/d3-time` | 3.0.4 | MIT |
| `@types/d3-timer` | 3.0.2 | MIT |
| `@types/node` | 26.6.11 | MIT |
| `@types/react` | 19.3.3 | MIT |
| `@types/use-sync-external-store` | 0.0.6 | MIT |
| `clsx` | 2.1.1 | MIT |
| `cookie` | 1.1.1 | MIT |
| `csstype` | 3.2.4 | MIT |
| `d3-array` | 3.2.5 | ISC |
| `d3-color` | 3.1.1 | ISC |
| `d3-ease` | 3.0.2 | BSD-3-Clause |
| `d3-format` | 3.1.3 | ISC |
| `d3-interpolate` | 3.0.2 | ISC |
| `d3-path` | 3.1.1 | ISC |
| `d3-scale` | 4.0.3 | ISC |
| `d3-shape` | 3.2.1 | ISC |
| `d3-time` | 3.1.1 | ISC |
| `d3-time-format` | 4.1.1 | ISC |
| `d3-timer` | 3.0.2 | ISC |
| `decimal.js-light` | 2.5.1 | MIT |
| `detect-libc` | 2.1.2 | Apache-2.0 |
| `enhanced-resolve` | 5.27.0 | MIT |
| `es-toolkit` | 1.53.2 | MIT |
| `eventemitter3` | 5.0.4 | MIT |
| `fdir` | 6.5.0 | MIT |
| `graceful-fs` | 4.2.12 | BlueOak-1.0.0 |
| `immer` | 11.2.13 | MIT |
| `internmap` | 2.0.3 | ISC |
| `jiti` | 2.7.0 | MIT |
| `lightningcss` | 1.33.0 | MPL-2.0 |
| `lightningcss-win32-x64-msvc` | 1.33.0 | MPL-2.0 |
| `magic-string` | 1.4.5 | MIT |
| `nanoid` | 3.3.20 | MIT |
| `napi-windows-process-start-time` | 0.1.0 | MIT |
| `picocolors` | 1.1.1 | ISC |
| `picomatch` | 4.0.7 | MIT |
| `postcss` | 8.5.33 | MIT |
| `react` | 19.3.1 | MIT |
| `react-dom` | 19.3.1 | MIT |
| `react-is` | 19.3.1 | MIT |
| `react-redux` | 9.3.1 | MIT |
| `react-router` | 7.18.7 | MIT |
| `react-router-dom` | 7.18.7 | MIT |
| `recharts` | 3.11.1 | MIT |
| `redux` | 5.0.1 | MIT |
| `redux-thunk` | 3.1.0 | MIT |
| `reselect` | 5.2.0 | MIT |
| `rolldown` | 1.3.4 | MIT |
| `scheduler` | 0.28.0 | MIT |
| `set-cookie-parser` | 2.7.3 | MIT |
| `source-map-js` | 1.2.4 | BSD-3-Clause |
| `tailwindcss` | 4.3.5 | MIT |
| `tapable` | 2.3.4 | MIT |
| `tiny-invariant` | 1.3.3 | MIT |
| `tinyglobby` | 0.2.17 | MIT |
| `undici-types` | 8.9.0 | MIT |
| `use-sync-external-store` | 1.7.0 | MIT |
| `victory-vendor` | 37.4.1 | MIT AND ISC AND BSD-3-Clause |
| `vite` | 8.4.0 | MIT |
| `zustand` | 5.1.0 | MIT |

## Rust (desktop shell, Windows target)

| Package | Version | License |
| :--- | :--- | :--- |
| `adler2` | 2.0.1 | 0BSD OR MIT OR Apache-2.0 |
| `aho-corasick` | 1.1.5 | Unlicense OR MIT |
| `alloc-no-stdlib` | 3.0.0 | BSD-3-Clause |
| `alloc-stdlib` | 0.3.0 | BSD-3-Clause |
| `anyhow` | 1.0.105 | MIT OR Apache-2.0 |
| `autocfg` | 1.5.1 | Apache-2.0 OR MIT |
| `base64` | 0.23.1 | MIT OR Apache-2.0 |
| `bit-set` | 0.8.0 | Apache-2.0 OR MIT |
| `bit-vec` | 0.8.0 | Apache-2.0 OR MIT |
| `bitflags` | 2.13.2 | MIT OR Apache-2.0 |
| `block-buffer` | 0.12.1 | MIT OR Apache-2.0 |
| `brotli` | 9.1.3 | BSD-3-Clause AND MIT |
| `brotli-decompressor` | 6.4.0 | BSD-3-Clause/MIT |
| `bs58` | 0.5.1 | MIT/Apache-2.0 |
| `byteorder` | 1.5.0 | Unlicense OR MIT |
| `bytes` | 1.12.2 | MIT |
| `camino` | 1.2.6 | MIT OR Apache-2.0 |
| `cargo-platform` | 0.1.9 | MIT OR Apache-2.0 |
| `cargo_metadata` | 0.19.2 | MIT |
| `cargo_toml` | 1.0.1 | Apache-2.0 OR MIT |
| `cc` | 1.12.0 | MIT OR Apache-2.0 |
| `cfb` | 0.14.0 | MIT |
| `cfg-if` | 1.0.5 | MIT OR Apache-2.0 |
| `chrono` | 0.4.45 | MIT OR Apache-2.0 |
| `const-oid` | 0.10.3 | Apache-2.0 OR MIT |
| `cookie` | 0.18.3 | MIT OR Apache-2.0 |
| `cpufeatures` | 0.3.1 | MIT OR Apache-2.0 |
| `crc32fast` | 1.5.6 | MIT OR Apache-2.0 |
| `crossbeam-channel` | 0.5.17 | MIT OR Apache-2.0 |
| `crossbeam-utils` | 0.8.23 | MIT OR Apache-2.0 |
| `crypto-common` | 0.2.2 | MIT OR Apache-2.0 |
| `cssparser` | 0.37.0 | MPL-2.0 |
| `cssparser-macros` | 0.7.1 | MPL-2.0 |
| `ctor` | 1.0.14 | Apache-2.0 OR MIT |
| `darling` | 0.24.1 | MIT |
| `darling_core` | 0.24.1 | MIT |
| `darling_macro` | 0.24.1 | MIT |
| `deranged` | 0.5.9 | MIT OR Apache-2.0 |
| `derive_more` | 2.1.1 | MIT |
| `derive_more-impl` | 2.1.1 | MIT |
| `digest` | 0.11.3 | MIT OR Apache-2.0 |
| `dirs` | 7.0.0 | MIT OR Apache-2.0 |
| `dirs-sys` | 0.5.0 | MIT OR Apache-2.0 |
| `displaydoc` | 0.2.7 | MIT OR Apache-2.0 |
| `dom_query` | 0.28.0 | MIT |
| `dpi` | 0.1.2 | Apache-2.0 AND MIT |
| `dtoa` | 1.0.11 | MIT OR Apache-2.0 |
| `dtoa-short` | 0.3.5 | MPL-2.0 |
| `dunce` | 1.0.5 | CC0-1.0 OR MIT-0 OR Apache-2.0 |
| `dyn-clone` | 1.0.20 | MIT OR Apache-2.0 |
| `embed-resource` | 3.0.12 | MIT |
| `equivalent` | 1.0.3 | Apache-2.0 OR MIT |
| `erased-serde` | 0.4.11 | MIT OR Apache-2.0 |
| `fastrand` | 2.5.0 | Apache-2.0 OR MIT |
| `fdeflate` | 0.3.7 | MIT OR Apache-2.0 |
| `find-msvc-tools` | 0.1.16 | MIT OR Apache-2.0 |
| `flate2` | 1.1.11 | MIT OR Apache-2.0 |
| `fnv` | 1.0.7 | Apache-2.0 / MIT |
| `foldhash` | 0.2.0 | Zlib |
| `form_urlencoded` | 1.2.3 | MIT OR Apache-2.0 |
| `getrandom` | 0.2.17 | MIT OR Apache-2.0 |
| `getrandom` | 0.3.4 | MIT OR Apache-2.0 |
| `getrandom` | 0.4.3 | MIT OR Apache-2.0 |
| `glob` | 0.3.4 | MIT OR Apache-2.0 |
| `hashbrown` | 0.12.3 | MIT OR Apache-2.0 |
| `hashbrown` | 0.17.2 | MIT OR Apache-2.0 |
| `heck` | 0.5.0 | MIT OR Apache-2.0 |
| `hex` | 0.4.3 | MIT OR Apache-2.0 |
| `html5ever` | 0.39.0 | MIT OR Apache-2.0 |
| `http` | 1.5.0 | MIT OR Apache-2.0 |
| `hybrid-array` | 0.4.15 | MIT OR Apache-2.0 |
| `ico` | 0.6.0 | MIT |
| `icu_collections` | 2.4.0 | Unicode-3.0 |
| `icu_locale_core` | 2.4.0 | Unicode-3.0 |
| `icu_normalizer` | 2.4.0 | Unicode-3.0 |
| `icu_normalizer_data` | 2.4.0 | Unicode-3.0 |
| `icu_properties` | 2.4.0 | Unicode-3.0 |
| `icu_properties_data` | 2.4.0 | Unicode-3.0 |
| `icu_provider` | 2.4.0 | Unicode-3.0 |
| `ident_case` | 1.0.1 | MIT/Apache-2.0 |
| `idna` | 1.1.0 | MIT OR Apache-2.0 |
| `idna_adapter` | 1.2.2 | Apache-2.0 OR MIT |
| `indexmap` | 1.9.3 | Apache-2.0 OR MIT |
| `indexmap` | 2.14.2 | Apache-2.0 OR MIT |
| `infer` | 0.22.0 | MIT |
| `itoa` | 1.0.19 | MIT OR Apache-2.0 |
| `jiff` | 0.2.46 | Unlicense OR MIT |
| `jiff` | 1.0.3 | Unlicense OR MIT |
| `jiff-core` | 0.1.8 | Unlicense OR MIT |
| `jiff-core` | 1.0.2 | Unlicense OR MIT |
| `jiff-tzdb` | 0.1.10 | Unlicense OR MIT |
| `jiff-tzdb` | 1.0.0 | Unlicense OR MIT |
| `jiff-tzdb-platform` | 0.1.3 | Unlicense OR MIT |
| `jiff-tzdb-platform` | 1.0.0 | Unlicense OR MIT |
| `json-patch` | 4.2.0 | MIT/Apache-2.0 |
| `jsonptr` | 0.7.1 | MIT OR Apache-2.0 |
| `keyboard-types` | 0.8.3 | MIT OR Apache-2.0 |
| `libc` | 0.2.191 | MIT OR Apache-2.0 |
| `litemap` | 0.8.3 | Unicode-3.0 |
| `lock_api` | 0.4.14 | MIT OR Apache-2.0 |
| `log` | 0.4.35 | MIT OR Apache-2.0 |
| `markup5ever` | 0.39.0 | MIT OR Apache-2.0 |
| `memchr` | 2.8.3 | Unlicense OR MIT |
| `mime` | 0.3.18 | MIT OR Apache-2.0 |
| `miniz_oxide` | 0.8.9 | MIT OR Zlib OR Apache-2.0 |
| `miniz_oxide` | 0.9.1 | MIT OR Zlib OR Apache-2.0 |
| `mio` | 1.2.5 | MIT |
| `muda` | 0.20.0 | Apache-2.0 OR MIT |
| `new_debug_unreachable` | 1.0.6 | MIT |
| `num-conv` | 0.2.2 | MIT OR Apache-2.0 |
| `num-traits` | 0.2.19 | MIT OR Apache-2.0 |
| `once_cell` | 1.21.4 | MIT OR Apache-2.0 |
| `option-ext` | 0.2.0 | MPL-2.0 |
| `parking_lot` | 0.12.5 | MIT OR Apache-2.0 |
| `parking_lot_core` | 0.9.12 | MIT OR Apache-2.0 |
| `percent-encoding` | 2.3.2 | MIT OR Apache-2.0 |
| `phf` | 0.13.1 | MIT |
| `phf_codegen` | 0.13.1 | MIT |
| `phf_generator` | 0.13.1 | MIT |
| `phf_macros` | 0.13.1 | MIT |
| `phf_shared` | 0.13.1 | MIT |
| `pin-project-lite` | 0.2.18 | Apache-2.0 OR MIT |
| `plist` | 1.10.5 | MIT |
| `png` | 0.18.1 | MIT OR Apache-2.0 |
| `potential_utf` | 0.1.6 | Unicode-3.0 |
| `powerfmt` | 0.2.1 | MIT OR Apache-2.0 |
| `ppv-lite86` | 0.2.21 | MIT OR Apache-2.0 |
| `precomputed-hash` | 0.1.1 | MIT |
| `proc-macro2` | 1.0.107 | MIT OR Apache-2.0 |
| `quick-xml` | 0.42.0 | MIT |
| `quote` | 1.0.47 | MIT OR Apache-2.0 |
| `rand` | 0.8.8 | MIT OR Apache-2.0 |
| `rand_chacha` | 0.3.1 | MIT OR Apache-2.0 |
| `rand_core` | 0.6.4 | MIT OR Apache-2.0 |
| `raw-window-handle` | 0.6.2 | MIT OR Apache-2.0 OR Zlib |
| `ref-cast` | 1.0.27 | MIT OR Apache-2.0 |
| `ref-cast-impl` | 1.0.27 | MIT OR Apache-2.0 |
| `regex` | 1.13.2 | MIT OR Apache-2.0 |
| `regex-automata` | 0.4.19 | MIT OR Apache-2.0 |
| `regex-syntax` | 0.8.12 | MIT OR Apache-2.0 |
| `rustc-hash` | 2.1.3 | Apache-2.0 OR MIT |
| `rustc_version` | 0.4.1 | MIT OR Apache-2.0 |
| `same-file` | 1.0.6 | Unlicense/MIT |
| `schemars` | 0.8.22 | MIT |
| `schemars` | 0.9.0 | MIT |
| `schemars` | 1.2.3 | MIT |
| `schemars_derive` | 0.8.22 | MIT |
| `scopeguard` | 1.2.0 | MIT OR Apache-2.0 |
| `selectors` | 0.38.0 | MPL-2.0 |
| `semver` | 1.0.28 | MIT OR Apache-2.0 |
| `serde` | 1.0.229 | MIT OR Apache-2.0 |
| `serde-untagged` | 0.1.9 | MIT OR Apache-2.0 |
| `serde_core` | 1.0.229 | MIT OR Apache-2.0 |
| `serde_derive` | 1.0.229 | MIT OR Apache-2.0 |
| `serde_derive_internals` | 0.29.1 | MIT OR Apache-2.0 |
| `serde_json` | 1.0.154 | MIT OR Apache-2.0 |
| `serde_repr` | 0.1.21 | MIT OR Apache-2.0 |
| `serde_spanned` | 1.1.3 | MIT OR Apache-2.0 |
| `serde_with` | 3.25.0 | MIT OR Apache-2.0 |
| `serde_with_macros` | 3.25.0 | MIT OR Apache-2.0 |
| `serialize-to-javascript` | 0.1.2 | MIT OR Apache-2.0 |
| `serialize-to-javascript-impl` | 0.1.2 | MIT OR Apache-2.0 |
| `servo_arc` | 0.4.3 | MIT OR Apache-2.0 |
| `sha2` | 0.11.2 | MIT OR Apache-2.0 |
| `shlex` | 2.0.1 | MIT OR Apache-2.0 |
| `simd-adler32` | 0.3.10 | MIT |
| `siphasher` | 1.0.4 | MIT OR Apache-2.0 |
| `smallvec` | 1.16.6 | MIT OR Apache-2.0 |
| `socket2` | 0.6.5 | MIT OR Apache-2.0 |
| `softbuffer` | 0.4.8 | MIT OR Apache-2.0 |
| `stable_deref_trait` | 1.2.1 | MIT OR Apache-2.0 |
| `static_vcruntime` | 3.0.0 | MIT OR Apache-2.0 OR Zlib |
| `string_cache` | 0.9.0 | MIT OR Apache-2.0 |
| `string_cache_codegen` | 0.6.1 | MIT OR Apache-2.0 |
| `strsim` | 0.11.1 | MIT |
| `syn` | 2.0.119 | MIT OR Apache-2.0 |
| `syn` | 3.0.10 | MIT OR Apache-2.0 |
| `synstructure` | 0.14.0 | MIT |
| `tao` | 0.37.3 | Apache-2.0 |
| `tauri` | 2.12.7 | Apache-2.0 OR MIT |
| `tauri-build` | 2.7.6 | Apache-2.0 OR MIT |
| `tauri-codegen` | 2.7.6 | Apache-2.0 OR MIT |
| `tauri-macros` | 2.7.6 | Apache-2.0 OR MIT |
| `tauri-runtime` | 2.12.4 | Apache-2.0 OR MIT |
| `tauri-runtime-wry` | 2.12.5 | Apache-2.0 OR MIT |
| `tauri-utils` | 2.10.4 | Apache-2.0 OR MIT |
| `tauri-winres` | 0.3.7 | MIT |
| `tendril` | 0.5.1 | MIT OR Apache-2.0 |
| `thiserror` | 2.0.21 | MIT OR Apache-2.0 |
| `thiserror-impl` | 2.0.21 | MIT OR Apache-2.0 |
| `time` | 0.3.55 | MIT OR Apache-2.0 |
| `time-core` | 0.1.9 | MIT OR Apache-2.0 |
| `time-macros` | 0.2.32 | MIT OR Apache-2.0 |
| `tinystr` | 0.8.5 | Unicode-3.0 |
| `tinyvec` | 1.13.3 | Zlib OR Apache-2.0 OR MIT |
| `tokio` | 1.54.1 | MIT |
| `toml` | 1.2.3+spec-1.1.0 | MIT OR Apache-2.0 |
| `toml_datetime` | 1.1.3+spec-1.1.0 | MIT OR Apache-2.0 |
| `toml_parser` | 1.1.7+spec-1.1.0 | MIT OR Apache-2.0 |
| `toml_writer` | 1.2.0+spec-1.1.0 | MIT OR Apache-2.0 |
| `tracing` | 0.1.44 | MIT |
| `tracing-core` | 0.1.36 | MIT |
| `tray-icon` | 0.25.1 | MIT OR Apache-2.0 |
| `typeid` | 1.0.3 | MIT OR Apache-2.0 |
| `typenum` | 1.20.1 | MIT OR Apache-2.0 |
| `unicode-ident` | 1.0.27 | (MIT OR Apache-2.0) AND Unicode-3.0 |
| `unicode-segmentation` | 1.13.3 | MIT OR Apache-2.0 |
| `url` | 2.5.9 | MIT OR Apache-2.0 |
| `urlpattern` | 0.6.0 | MIT |
| `utf8_iter` | 1.1.0 | Apache-2.0 OR MIT |
| `utf_types` | 1.0.0 | Apache-2.0 OR MIT |
| `uuid` | 1.29.3 | Apache-2.0 OR MIT |
| `version_check` | 0.9.5 | MIT/Apache-2.0 |
| `vswhom` | 0.1.0 | MIT |
| `vswhom-sys` | 0.1.3 | MIT |
| `walkdir` | 2.5.1 | Unlicense/MIT |
| `web-time` | 1.1.0 | MIT OR Apache-2.0 |
| `web_atoms` | 0.2.6 | MIT OR Apache-2.0 |
| `webview2-com` | 0.39.1 | MIT |
| `webview2-com-macros` | 0.8.1 | MIT |
| `webview2-com-sys` | 0.39.1 | MIT |
| `winapi-util` | 0.1.11 | Unlicense OR MIT |
| `window-vibrancy` | 0.8.1 | Apache-2.0 OR MIT |
| `windows` | 0.62.2 | MIT OR Apache-2.0 |
| `windows-collections` | 0.3.2 | MIT OR Apache-2.0 |
| `windows-core` | 0.62.2 | MIT OR Apache-2.0 |
| `windows-future` | 0.3.2 | MIT OR Apache-2.0 |
| `windows-implement` | 0.60.2 | MIT OR Apache-2.0 |
| `windows-interface` | 0.59.3 | MIT OR Apache-2.0 |
| `windows-link` | 0.2.1 | MIT OR Apache-2.0 |
| `windows-numerics` | 0.3.1 | MIT OR Apache-2.0 |
| `windows-result` | 0.4.1 | MIT OR Apache-2.0 |
| `windows-strings` | 0.5.1 | MIT OR Apache-2.0 |
| `windows-sys` | 0.61.2 | MIT OR Apache-2.0 |
| `windows-threading` | 0.2.1 | MIT OR Apache-2.0 |
| `windows-version` | 0.1.7 | MIT OR Apache-2.0 |
| `winnow` | 1.0.5 | MIT |
| `winreg` | 0.56.0 | MIT |
| `writeable` | 0.6.4 | Unicode-3.0 |
| `wry` | 0.57.4 | Apache-2.0 OR MIT |
| `yoke` | 0.8.4 | Unicode-3.0 |
| `yoke-derive` | 0.8.4 | Unicode-3.0 |
| `zerocopy` | 0.8.66 | BSD-2-Clause OR Apache-2.0 OR MIT |
| `zerofrom` | 0.1.8 | Unicode-3.0 |
| `zerofrom-derive` | 0.1.8 | Unicode-3.0 |
| `zerotrie` | 0.2.5 | Unicode-3.0 |
| `zerovec` | 0.11.9 | Unicode-3.0 |
| `zerovec-derive` | 0.11.7 | Unicode-3.0 |
| `zlib-rs` | 0.6.9 | Zlib |
| `zmij` | 1.0.23 | MIT |

## Fonts

The interface loads **Inter** and **Newsreader** from Google Fonts at run time. Both are under the SIL Open Font License 1.1.

## Included license text: reearth/ygo (MIT)

```text
MIT License

Copyright (c) 2026 Re:Earth contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
