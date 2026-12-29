#!/bin/sh
# Builds the 18-language statically linked tree-sitter wasm32-wasi reactor,
# transpiles it with goccy/wasm2go (-step-budget), compresses data.bin to
# data.bin.gz, and collects pinned upstream highlight/injection queries and
# licenses under ../../queries/<lang>/.
#
# Needs curl, tar, gzip, python3, shasum (or sha256sum), zig (tested with 0.17),
# and wasm2go (override with WASM2GO=/path/to/wasm2go).
set -eu

gen_dir=$(cd "$(dirname "$0")" && pwd)
here=$(cd "$gen_dir/.." && pwd)/tswasm
mkdir -p "$here"
queries_root=$(cd "$gen_dir/../.." && pwd)/queries
WASM2GO=${WASM2GO:-wasm2go}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

fetch_tag() {
  id=$1 repo=$2 tag=$3 want=$4
  curl -sSLf -o "$work/$id.tar.gz" "https://github.com/$repo/archive/refs/tags/$tag.tar.gz"
  if [ "$want" != "-" ]; then
    got=$(sha256 "$work/$id.tar.gz")
    if [ "$got" != "$want" ]; then
      echo "$repo $tag: checksum mismatch: $got" >&2
      exit 1
    fi
  fi
  mkdir -p "$work/$id"
  tar -xzf "$work/$id.tar.gz" -C "$work/$id" --strip-components=1
}

fetch_commit() {
  id=$1 repo=$2 sha=$3 want=$4
  curl -sSLf -o "$work/$id.tar.gz" "https://github.com/$repo/archive/$sha.tar.gz"
  if [ "$want" != "-" ]; then
    got=$(sha256 "$work/$id.tar.gz")
    if [ "$got" != "$want" ]; then
      echo "$repo $sha: checksum mismatch: $got" >&2
      exit 1
    fi
  fi
  mkdir -p "$work/$id"
  tar -xzf "$work/$id.tar.gz" -C "$work/$id" --strip-components=1
}

# Tree-sitter C runtime + 18 grammars (17 repos: typescript provides ts+tsx, markdown provides block+inline)
fetch_tag ts         tree-sitter/tree-sitter                    v0.26.13 ece24c3c5e2a76384075e830c7139b59fce8fb01e4ef8436fab08bbe10444c89
fetch_tag go         tree-sitter/tree-sitter-go                 v0.25.0  2dc241b97872c53195e01b86542b411a3c1a6201d9c946c78d5c60c063bba1ef
fetch_tag rust       tree-sitter/tree-sitter-rust               v0.24.2  061e90a539a55a6aa65dceb0ad6425c50ab1a6e3e6d4ba430e2795ed4550f10e
fetch_tag python     tree-sitter/tree-sitter-python             v0.25.0  4609a3665a620e117acf795ff01b9e965880f81745f287a16336f4ca86cf270c
fetch_tag javascript tree-sitter/tree-sitter-javascript         v0.25.0  9712fc283d3dc01d996d20b6392143445d05867a7aad76fdd723824468428b86
fetch_tag typescript tree-sitter/tree-sitter-typescript         v0.23.2  2c4ce711ae8d1218a3b2f899189298159d672870b5b34dff5d937bed2f3e8983
fetch_tag json       tree-sitter/tree-sitter-json               v0.24.8  acf6e8362457e819ed8b613f2ad9a0e1b621a77556c296f3abea58f7880a9213
fetch_tag yaml       tree-sitter-grammars/tree-sitter-yaml      v0.7.2   aeaff5731bb8b66c7054c8aed33cd5edea5f4cd2ac71654f3f6c2ba2073d8fac
fetch_tag toml       tree-sitter-grammars/tree-sitter-toml      v0.7.0   -
fetch_commit sql     DerekStride/tree-sitter-sql df94628d6880d4850573bd8e632959b118c457de -
fetch_tag bash       tree-sitter/tree-sitter-bash               v0.25.1  2e785a761225b6c433410ef9c7b63cfb0a4e83a35a19e0f2aec140b42c06b52d
fetch_tag css        tree-sitter/tree-sitter-css                v0.25.0  03965344d8c0435dc54fb45b281578420bb7db8b99df4d34e7e74105a274cb79
fetch_tag html       tree-sitter/tree-sitter-html               v0.23.2  -
fetch_tag c          tree-sitter/tree-sitter-c                  v0.24.2  2eeb4db31f8fa0865e45488503d13403923bcb485a1bdb637abff8c42dd97364
fetch_tag cpp        tree-sitter/tree-sitter-cpp                v0.23.4  7a2c55afe3028f4105f25762ea58cc16537d1f5a1dcd9cca90410b3cd5d46051
fetch_tag markdown   tree-sitter-grammars/tree-sitter-markdown  v0.5.4   481ce2c1cce7b1130bc8455c186052bd0fa461f1ff488666994c6a3da7fca2ac
fetch_tag diff       tree-sitter-grammars/tree-sitter-diff      v0.2.0   6092f7fd11e186d96d3c130fdbe8d03cfc426ee9cc62cf4a2112571b1b0372e6

mkdir -p "$work/obj"
cc() {
  zig cc -target wasm32-wasi -Os -std=c11 -D_DEFAULT_SOURCE -DNDEBUG "$@"
}

cc -I "$work/ts/lib/include" -I "$work/ts/lib/src" -c "$work/ts/lib/src/lib.c" -o "$work/obj/ts_lib.o"
cc -I "$work/ts/lib/include" -c "$gen_dir/shim.c" -o "$work/obj/shim.o"

compile_grammar() {
  name=$1 dir=$2
  cc -I "$dir" -c "$dir/parser.c" -o "$work/obj/${name}_parser.o"
  if [ -f "$dir/scanner.c" ]; then
    cc -I "$dir" -c "$dir/scanner.c" -o "$work/obj/${name}_scanner.o"
  fi
}

compile_grammar go              "$work/go/src"
compile_grammar rust            "$work/rust/src"
compile_grammar python          "$work/python/src"
compile_grammar javascript      "$work/javascript/src"
compile_grammar typescript      "$work/typescript/typescript/src"
compile_grammar tsx             "$work/typescript/tsx/src"
compile_grammar json            "$work/json/src"
compile_grammar yaml            "$work/yaml/src"
compile_grammar toml            "$work/toml/src"
compile_grammar sql             "$work/sql/src"
compile_grammar bash            "$work/bash/src"
compile_grammar css             "$work/css/src"
compile_grammar html            "$work/html/src"
compile_grammar c               "$work/c/src"
compile_grammar cpp             "$work/cpp/src"
compile_grammar markdown        "$work/markdown/tree-sitter-markdown/src"
compile_grammar markdown_inline "$work/markdown/tree-sitter-markdown-inline/src"
compile_grammar diff            "$work/diff/src"

zig cc -target wasm32-wasi -mexec-model=reactor -Os \
  "$work/obj"/*.o \
  -Wl,-z,stack-size=1048576 -Wl,--strip-all \
  -o "$work/ts18.wasm"

ls -lh "$work/ts18.wasm"
"$WASM2GO" -dump -i "$work/ts18.wasm"

# Remove previous generated files (preserve build.sh and shim.c).
rm -rf "$here" && mkdir -p "$here"

# Use -out-dir if function bodies exceed 1 MiB, otherwise single-package -o.
mkdir -p "$work/gen"
if "$WASM2GO" -i "$work/ts18.wasm" -o "$work/gen/tswasm.go" -pkg tswasm -import github.com/ironpark/ggui/syntax/builtin/internal/tswasm -step-budget 2>"$work/gen.err"; then
  cp -R "$work/gen"/. "$here/"
else
  cat "$work/gen.err" >&2
  rm -rf "$work/gen" && mkdir -p "$work/gen"
  "$WASM2GO" -i "$work/ts18.wasm" -out-dir "$work/gen" -pkg tswasm -import github.com/ironpark/ggui/syntax/builtin/internal/tswasm -step-budget
  cp -R "$work/gen"/. "$here/"
fi

# Compress data.bin -> data.bin.gz and swap direct slice access to a lazy
# sync.OnceValue gunzip helper (zero init() side effects, ~9x smaller binary).
python3 - "$here" <<'PY'
import gzip, os, pathlib, re, sys

root = pathlib.Path(sys.argv[1])
data_files = list(root.rglob("data.bin"))
if len(data_files) != 1:
    raise SystemExit(f"expected 1 data.bin, found {data_files}")
data_path = data_files[0]
pkg_dir = data_path.parent
raw = data_path.read_bytes()
gz = gzip.compress(raw, compresslevel=9, mtime=0)
(pkg_dir / "data.bin.gz").write_bytes(gz)
data_path.unlink()
print(f"compressed {data_path.name}: {len(raw)/1048576:.2f} MiB -> {len(gz)/1048576:.2f} MiB ({len(raw)/len(gz):.1f}x)")

embed_pat = re.compile(r"//go:embed data\.bin\nvar wasm2goData_data_bin \[\]byte\n")
replaced_embed = False
pkg_name = None
for go_file in sorted(pkg_dir.glob("*.go")):
    src = go_file.read_text()
    if "wasm2goData_data_bin" not in src:
        continue
    if pkg_name is None:
        m = re.search(r"^package (\w+)", src, re.M)
        pkg_name = m.group(1)
    if embed_pat.search(src):
        src = embed_pat.sub("", src, count=1)
        replaced_embed = True
    src = src.replace("wasm2goData_data_bin[", "wasm2goDataBytes()[")
    src = src.replace('\t_ "embed"\n', '')
    go_file.write_text(src)

if not replaced_embed or not pkg_name:
    raise SystemExit("failed to rewrite //go:embed data.bin")

(pkg_dir / "data_gz.go").write_text(f"""// Code generated by build.sh; DO NOT EDIT.

package {pkg_name}

import (
\t"bytes"
\t"compress/gzip"
\t_ "embed"
\t"io"
\t"sync"
)

//go:embed data.bin.gz
var wasm2goDataGZ []byte

var wasm2goDataBytes = sync.OnceValue(func() []byte {{
\tr, err := gzip.NewReader(bytes.NewReader(wasm2goDataGZ))
\tif err != nil {{
\t\tpanic("tswasm: gzip data.bin.gz: " + err.Error())
\t}}
\tdefer r.Close()
\tout, err := io.ReadAll(r)
\tif err != nil {{
\t\tpanic("tswasm: read data.bin.gz: " + err.Error())
\t}}
\treturn out
}})
""")

# Mark every generated .go/.s/.h file with a Go generated header so linters
# treat transpiled wasm2go output as generated code.
for p in sorted(root.rglob("*.go")):
    if p.name == "data_gz.go":
        continue
    txt = p.read_text()
    txt = re.sub(r"(^[ \t]+break\n)\1+", r"\1", txt, flags=re.M)
    if "Code generated" not in txt[:200]:
        txt = "// Code generated by goccy/wasm2go; DO NOT EDIT.\n//lint:file-ignore SA4006,SA4000,SA9003 generated by goccy/wasm2go\n\n" + txt
    p.write_text(txt)
PY

# Collect pinned queries and upstream licenses under syntax/builtin/queries/<lang>/.
rm -rf "$queries_root"
mkdir -p "$queries_root"

concat() {
  : > "$2"
  for q in $1; do
    printf '; From %s/%s\n\n' "${q%%:*}" "${q#*:}" >> "$2"
    cat "$work/${q%%:*}/${q#*:}" >> "$2"
    printf '\n' >> "$2"
  done
}

collect_queries() {
  name=$1 hl=$2 inj=$3 lics=$4
  out="$queries_root/$name"
  mkdir -p "$out"
  concat "$hl" "$out/highlights.scm"
  [ -z "$inj" ] || concat "$inj" "$out/injections.scm"
  for l in $lics; do
    if [ "$l" = "${lics%% *}" ]; then
      cp "$work/${l%%:*}/${l#*:}" "$out/LICENSE"
    else
      cp "$work/${l%%:*}/${l#*:}" "$out/LICENSE.${l%%:*}"
    fi
  done
}

collect_queries go              "go:queries/highlights.scm" "" "go:LICENSE"
collect_queries rust            "rust:queries/highlights.scm" "rust:queries/injections.scm" "rust:LICENSE"
collect_queries python          "python:queries/highlights.scm" "" "python:LICENSE"
collect_queries javascript      "javascript:queries/highlights.scm javascript:queries/highlights-jsx.scm javascript:queries/highlights-params.scm" "javascript:queries/injections.scm" "javascript:LICENSE"
collect_queries typescript      "javascript:queries/highlights.scm typescript:queries/highlights.scm" "javascript:queries/injections.scm" "typescript:LICENSE javascript:LICENSE"
collect_queries tsx             "javascript:queries/highlights.scm javascript:queries/highlights-jsx.scm typescript:queries/highlights.scm" "javascript:queries/injections.scm" "typescript:LICENSE javascript:LICENSE"
collect_queries json            "json:queries/highlights.scm" "" "json:LICENSE"
collect_queries yaml            "yaml:queries/highlights.scm" "" "yaml:LICENSE"
collect_queries toml            "toml:queries/highlights.scm" "" "toml:LICENSE"
collect_queries sql             "sql:queries/highlights.scm" "" "sql:LICENSE"
collect_queries bash            "bash:queries/highlights.scm" "" "bash:LICENSE"
collect_queries css             "css:queries/highlights.scm" "" "css:LICENSE"
collect_queries html            "html:queries/highlights.scm" "html:queries/injections.scm" "html:LICENSE"
collect_queries c               "c:queries/highlights.scm" "" "c:LICENSE"
collect_queries cpp             "c:queries/highlights.scm cpp:queries/highlights.scm" "cpp:queries/injections.scm" "cpp:LICENSE c:LICENSE"
collect_queries markdown        "markdown:tree-sitter-markdown/queries/highlights.scm" "markdown:tree-sitter-markdown/queries/injections.scm" "markdown:LICENSE"
collect_queries markdown_inline "markdown:tree-sitter-markdown-inline/queries/highlights.scm" "markdown:tree-sitter-markdown-inline/queries/injections.scm" "markdown:LICENSE"
collect_queries diff            "diff:queries/highlights.scm" "diff:queries/injections.scm" "diff:LICENSE"

echo "ts18 generation complete."
