// Thin C shim between Go and the statically linked tree-sitter runtime +
// 18 built-in language grammars. Every export takes and returns plain i32
// values so the Go host never marshals C structs by value.

#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#include "tree_sitter/api.h"

#define EXPORT(name) __attribute__((export_name(#name), used))

extern const TSLanguage *tree_sitter_go(void);
extern const TSLanguage *tree_sitter_rust(void);
extern const TSLanguage *tree_sitter_python(void);
extern const TSLanguage *tree_sitter_javascript(void);
extern const TSLanguage *tree_sitter_typescript(void);
extern const TSLanguage *tree_sitter_tsx(void);
extern const TSLanguage *tree_sitter_json(void);
extern const TSLanguage *tree_sitter_yaml(void);
extern const TSLanguage *tree_sitter_toml(void);
extern const TSLanguage *tree_sitter_sql(void);
extern const TSLanguage *tree_sitter_bash(void);
extern const TSLanguage *tree_sitter_css(void);
extern const TSLanguage *tree_sitter_html(void);
extern const TSLanguage *tree_sitter_c(void);
extern const TSLanguage *tree_sitter_cpp(void);
extern const TSLanguage *tree_sitter_markdown(void);
extern const TSLanguage *tree_sitter_markdown_inline(void);
extern const TSLanguage *tree_sitter_diff(void);

EXPORT(shim_lang) const TSLanguage *shim_lang(uint32_t id) {
  switch (id) {
    case 0:  return tree_sitter_go();
    case 1:  return tree_sitter_rust();
    case 2:  return tree_sitter_python();
    case 3:  return tree_sitter_javascript();
    case 4:  return tree_sitter_typescript();
    case 5:  return tree_sitter_tsx();
    case 6:  return tree_sitter_json();
    case 7:  return tree_sitter_yaml();
    case 8:  return tree_sitter_toml();
    case 9:  return tree_sitter_sql();
    case 10: return tree_sitter_bash();
    case 11: return tree_sitter_css();
    case 12: return tree_sitter_html();
    case 13: return tree_sitter_c();
    case 14: return tree_sitter_cpp();
    case 15: return tree_sitter_markdown();
    case 16: return tree_sitter_markdown_inline();
    case 17: return tree_sitter_diff();
    default: return NULL;
  }
}

EXPORT(shim_malloc) void *shim_malloc(uint32_t n) { return malloc(n); }
EXPORT(shim_free) void shim_free(void *p) { free(p); }

EXPORT(shim_parser_new) TSParser *shim_parser_new(const TSLanguage *l) {
  TSParser *p = ts_parser_new();
  if (!ts_parser_set_language(p, l)) {
    ts_parser_delete(p);
    return NULL;
  }
  return p;
}

EXPORT(shim_parser_delete) void shim_parser_delete(TSParser *p) { ts_parser_delete(p); }

EXPORT(shim_parse) TSTree *shim_parse(TSParser *p, const TSTree *old,
                                      const char *src, uint32_t len) {
  TSTree *t = ts_parser_parse_string(p, old, src, len);
  if (!t) ts_parser_reset(p);
  return t;
}

EXPORT(shim_tree_delete) void shim_tree_delete(TSTree *t) { ts_tree_delete(t); }

EXPORT(shim_tree_edit) void shim_tree_edit(TSTree *t, uint32_t start_byte,
                                           uint32_t old_end_byte, uint32_t new_end_byte,
                                           uint32_t start_row, uint32_t start_col,
                                           uint32_t old_end_row, uint32_t old_end_col,
                                           uint32_t new_end_row, uint32_t new_end_col) {
  TSInputEdit e = {
    .start_byte = start_byte,
    .old_end_byte = old_end_byte,
    .new_end_byte = new_end_byte,
    .start_point = {start_row, start_col},
    .old_end_point = {old_end_row, old_end_col},
    .new_end_point = {new_end_row, new_end_col},
  };
  ts_tree_edit(t, &e);
}

// out[0] = error offset, out[1] = TSQueryError.
EXPORT(shim_query_new) TSQuery *shim_query_new(const TSLanguage *l, const char *src,
                                               uint32_t len, uint32_t *out) {
  TSQueryError err = TSQueryErrorNone;
  TSQuery *q = ts_query_new(l, src, len, &out[0], &err);
  out[1] = (uint32_t)err;
  return q;
}

EXPORT(shim_query_delete) void shim_query_delete(TSQuery *q) { ts_query_delete(q); }

EXPORT(shim_query_pattern_count) uint32_t shim_query_pattern_count(const TSQuery *q) {
  return ts_query_pattern_count(q);
}

EXPORT(shim_query_capture_count) uint32_t shim_query_capture_count(const TSQuery *q) {
  return ts_query_capture_count(q);
}

EXPORT(shim_query_string_count) uint32_t shim_query_string_count(const TSQuery *q) {
  return ts_query_string_count(q);
}

EXPORT(shim_query_capture_name) const char *shim_query_capture_name(const TSQuery *q, uint32_t id,
                                                                    uint32_t *len) {
  return ts_query_capture_name_for_id(q, id, len);
}

EXPORT(shim_query_string_value) const char *shim_query_string_value(const TSQuery *q, uint32_t id,
                                                                    uint32_t *len) {
  return ts_query_string_value_for_id(q, id, len);
}

EXPORT(shim_query_predicates) const TSQueryPredicateStep *shim_query_predicates(
    const TSQuery *q, uint32_t pattern, uint32_t *len) {
  return ts_query_predicates_for_pattern(q, pattern, len);
}

EXPORT(shim_query_pattern_start) uint32_t shim_query_pattern_start(const TSQuery *q,
                                                                  uint32_t pattern) {
  return ts_query_start_byte_for_pattern(q, pattern);
}

static TSQueryCursor *cursor;
static uint32_t *buf;
static uint32_t buf_len, buf_cap;

static void push(uint32_t v) {
  if (buf_len == buf_cap) {
    buf_cap = buf_cap ? buf_cap * 2 : 4096;
    buf = realloc(buf, buf_cap * sizeof(uint32_t));
  }
  buf[buf_len++] = v;
}

// Runs q over [start, end) of t and returns every match as a flat u32 stream:
// pattern, capture_count, then (capture_id, start_byte, end_byte) per capture.
EXPORT(shim_query_matches) const uint32_t *shim_query_matches(const TSQuery *q, const TSTree *t,
                                                              uint32_t start, uint32_t end,
                                                              uint32_t match_limit,
                                                              uint32_t *out_len) {
  if (!cursor) cursor = ts_query_cursor_new();
  ts_query_cursor_set_match_limit(cursor, match_limit);
  ts_query_cursor_set_byte_range(cursor, start, end);
  ts_query_cursor_exec(cursor, q, ts_tree_root_node(t));
  buf_len = 0;
  TSQueryMatch m;
  while (ts_query_cursor_next_match(cursor, &m)) {
    push(m.pattern_index);
    push(m.capture_count);
    for (uint16_t i = 0; i < m.capture_count; i++) {
      const TSQueryCapture *c = &m.captures[i];
      push(c->index);
      push(ts_node_start_byte(c->node));
      push(ts_node_end_byte(c->node));
    }
  }
  *out_len = buf_len;
  return buf;
}
