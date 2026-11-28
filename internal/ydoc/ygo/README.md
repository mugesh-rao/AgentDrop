# Vendored Yjs engine

The `crdt`, `encoding`, and `internal/anycodec` packages come from
[reearth/ygo v1.57.1](https://github.com/reearth/ygo/tree/v1.57.1) under the
included MIT license. The imports between those packages use this module's
paths. The daemon uses the Yjs V1 binary format and the XML types for Tiptap
collaboration. The engine lives here so the package can build without changes
to the root module files.
