package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/toon-format/toon-go"
	"gopkg.in/yaml.v3"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
)

// Column defines one table column; Path is a dot path into a row object.
type Column struct {
	Header string
	Path   string
}

// TableSpec customizes table rendering for a command.
type TableSpec struct {
	Columns    []Column
	Mode       string // "", "map" (key/value rows), "single"
	SourcePath string // extract rows from this dot path first
}

// OutputOptions controls rendering of the unwrapped data.
type OutputOptions struct {
	Format string // toon, json, yaml, table
	Select []string
	Table  *TableSpec
}

func marshalJSON(v any) ([]byte, error) { return json.Marshal(v) }

func decodeJSON(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// ParseSelect splits and validates a comma separated --select value.
func ParseSelect(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, apperr.Usage(fmt.Sprintf("invalid --select path %q", s), "use comma-separated dot paths such as --select dataId,groupName")
		}
		for _, seg := range strings.Split(part, ".") {
			if strings.TrimSpace(seg) == "" {
				return nil, apperr.Usage(fmt.Sprintf("invalid --select path %q", part), "dot paths must not contain empty segments")
			}
		}
		out = append(out, part)
	}
	return out, nil
}

type selNode struct {
	leaf     bool
	children map[string]*selNode
}

func buildSelectTrie(paths []string) *selNode {
	root := &selNode{children: map[string]*selNode{}}
	for _, p := range paths {
		cur := root
		for _, seg := range strings.Split(p, ".") {
			child := cur.children[seg]
			if child == nil {
				child = &selNode{children: map[string]*selNode{}}
				cur.children[seg] = child
			}
			cur = child
		}
		cur.leaf = true
	}
	return root
}

func projectWithTrie(src any, node *selNode) any {
	switch s := src.(type) {
	case []any:
		out := make([]any, 0, len(s))
		for _, item := range s {
			out = append(out, projectWithTrie(item, node))
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, child := range node.children {
			val, ok := s[key]
			if !ok {
				continue
			}
			if child.leaf {
				out[key] = val
			} else {
				out[key] = projectWithTrie(val, child)
			}
		}
		return out
	default:
		return src
	}
}

// Project applies dot-path projection to a decoded JSON value.
func Project(v any, paths []string) any {
	if len(paths) == 0 {
		return v
	}
	return projectWithTrie(v, buildSelectTrie(paths))
}

// RenderData renders unwrapped data according to opt. Null data writes nothing.
func RenderData(w io.Writer, raw json.RawMessage, opt OutputOptions) error {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return nil
	}
	v, err := decodeJSON(raw)
	if err != nil {
		return apperr.Internal(fmt.Sprintf("decode response data: %v", err))
	}
	if len(opt.Select) > 0 {
		v = Project(v, opt.Select)
	}
	if opt.Format == "json" && len(opt.Select) == 0 {
		var buf bytes.Buffer
		if err := json.Compact(&buf, raw); err != nil {
			return apperr.Internal(fmt.Sprintf("encode JSON: %v", err))
		}
		_, err := w.Write(append(buf.Bytes(), '\n'))
		return err
	}
	switch opt.Format {
	case "", "toon":
		s, err := toon.MarshalString(v)
		if err != nil {
			return apperr.Internal(fmt.Sprintf("encode TOON: %v", err))
		}
		_, err = io.WriteString(w, s+"\n")
		return err
	case "json":
		b, err := json.Marshal(v)
		if err != nil {
			return apperr.Internal(fmt.Sprintf("encode JSON: %v", err))
		}
		_, err = w.Write(append(b, '\n'))
		return err
	case "yaml":
		conv := yamlFriendly(v)
		b, err := yaml.Marshal(conv)
		if err != nil {
			return apperr.Internal(fmt.Sprintf("encode YAML: %v", err))
		}
		if len(b) > 0 && b[len(b)-1] != '\n' {
			b = append(b, '\n')
		}
		_, err = w.Write(b)
		return err
	case "table":
		return renderTable(w, v, opt.Table)
	default:
		return apperr.Usage(fmt.Sprintf("unknown output format %q", opt.Format), "allowed: toon, json, yaml, table")
	}
}

func yamlFriendly(v any) any {
	switch t := v.(type) {
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		if f, err := t.Float64(); err == nil {
			return f
		}
		return t.String()
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = yamlFriendly(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = yamlFriendly(val)
		}
		return out
	default:
		return v
	}
}

// lookupPath resolves a dot path inside a decoded value. "." or "" is the value itself.
func lookupPath(v any, path string) (any, bool) {
	if path == "" || path == "." {
		return v, true
	}
	cur := v
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[seg]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func cellString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return fmt.Sprintf("%g", t)
	case map[string]any, []any:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	default:
		return fmt.Sprint(t)
	}
}

func extractRows(v any, ts *TableSpec) []any {
	if ts != nil && ts.SourcePath != "" {
		if val, ok := lookupPath(v, ts.SourcePath); ok {
			v = val
		}
	}
	if ts != nil && ts.Mode == "single" {
		return []any{v}
	}
	if ts != nil && ts.Mode == "map" {
		if m, ok := v.(map[string]any); ok {
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			rows := make([]any, 0, len(keys))
			for _, k := range keys {
				rows = append(rows, map[string]any{"key": k, "value": m[k]})
			}
			return rows
		}
		return nil
	}
	switch t := v.(type) {
	case []any:
		return t
	case map[string]any:
		if items, ok := t["pageItems"].([]any); ok {
			return items
		}
		return []any{t}
	default:
		return []any{v}
	}
}

func genericColumns(rows []any) []Column {
	if len(rows) == 0 {
		return nil
	}
	var cols []Column
	seen := map[string]bool{}
	allMaps := true
	for _, row := range rows {
		m, ok := row.(map[string]any)
		if !ok {
			allMaps = false
			break
		}
		for k := range m {
			if !seen[k] {
				seen[k] = true
				cols = append(cols, Column{Header: k, Path: k})
			}
		}
	}
	if !allMaps {
		return []Column{{Header: "value", Path: "."}}
	}
	sort.Slice(cols, func(i, j int) bool { return cols[i].Header < cols[j].Header })
	return cols
}

func renderTable(w io.Writer, v any, ts *TableSpec) error {
	rows := extractRows(v, ts)
	var cols []Column
	if ts != nil && len(ts.Columns) > 0 {
		cols = ts.Columns
	} else {
		cols = genericColumns(rows)
	}
	if len(cols) == 0 {
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	headers := make([]string, len(cols))
	for i, c := range cols {
		headers[i] = c.Header
	}
	fmt.Fprintln(tw, strings.Join(headers, "\t"))
	for _, row := range rows {
		cells := make([]string, len(cols))
		for i, c := range cols {
			val, ok := lookupPath(row, c.Path)
			if !ok {
				cells[i] = ""
			} else {
				cells[i] = cellString(val)
			}
		}
		fmt.Fprintln(tw, strings.Join(cells, "\t"))
	}
	return tw.Flush()
}
