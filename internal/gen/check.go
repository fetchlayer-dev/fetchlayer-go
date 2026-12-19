package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// checkLive compares saved live responses (dir/<platform>/<operationId>.json,
// written by internal/livecheck) with the schemas the code is generated from.
// It reports values whose JSON type the generated Go type cannot hold (these
// would be left empty when decoding) and keys the spec does not declare
// (these are only reachable through RawJSON).
func checkLive(root, dir, writeFields string) error {
	mismatches := map[string]map[string]bool{} // override key → seen JSON types
	undeclared := map[string]int{}
	inferred := map[string]string{}
	checked := 0
	if err := loadLiveFields(root); err != nil {
		return err
	}
	for _, p := range platforms {
		raw, err := os.ReadFile(filepath.Join(root, "spec", p.Segment+".json"))
		if err != nil {
			return err
		}
		var s Spec
		if err := json.Unmarshal(raw, &s); err != nil {
			return err
		}
		g := newPkgGen(p, &s)
		normalizeSpec(g, &s)
		for _, path := range s.Paths.Keys {
			op := s.Paths.M[path]["post"]
			if op == nil {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, p.Segment, op.OperationID+".json"))
			if err != nil {
				continue
			}
			var v any
			if err := json.Unmarshal(data, &v); err != nil {
				fmt.Printf("%s %s: invalid JSON: %v\n", p.Segment, op.OperationID, err)
				continue
			}
			checked++
			r := op.Responses["200"].Content["application/json"].Schema
			g.opID = op.OperationID
			c := &checker{g: g, mismatches: mismatches, undeclared: undeclared, inferred: inferred}
			c.walk(r, v, []string{"resp"})
		}
	}
	fmt.Printf("checked %d live responses\n\n== type mismatches (override key → JSON types seen)\n", checked)
	keys := make([]string, 0, len(mismatches))
	for k := range mismatches {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		var ts []string
		for t := range mismatches[k] {
			ts = append(ts, t)
		}
		sort.Strings(ts)
		fmt.Printf("%s\t%s\n", k, strings.Join(ts, ","))
	}
	fmt.Printf("\n== undeclared keys (%d)\n", len(undeclared))
	keys = keys[:0]
	for k := range undeclared {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, inferred[k])
	}
	if writeFields == "" {
		return nil
	}
	// Merge into the existing file so that fields seen in earlier runs stay.
	fields := map[string]string{}
	if raw, err := os.ReadFile(writeFields); err == nil {
		_ = json.Unmarshal(raw, &fields)
	}
	for k, t := range inferred {
		last := k[strings.LastIndex(k, ".")+1:]
		if skipLiveField[last] {
			continue
		}
		if t == "" {
			t = "any"
		}
		if old, ok := fields[k]; ok {
			t = mergeType(old, t)
		}
		fields[k] = t
	}
	out, _ := json.MarshalIndent(fields, "", "  ")
	return os.WriteFile(writeFields, append(out, '\n'), 0o644)
}

// skipLiveField are keys that only appear on request (includeRaw debug output).
var skipLiveField = map[string]bool{"raw": true, "rawIncluded": true}

type checker struct {
	g          *pkgGen
	mismatches map[string]map[string]bool
	undeclared map[string]int
	inferred   map[string]string
}

// infer returns a JSON Schema type for a live value: scalars as themselves,
// arrays by their item type, objects as free-form. "" when it cannot tell (null).
func infer(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []any:
		item := ""
		for _, e := range x {
			t := infer(e)
			if t == "" {
				continue
			}
			if item != "" && item != t {
				if (item == "integer" && t == "number") || (item == "number" && t == "integer") {
					item = "number"
					continue
				}
				return "array:any"
			}
			item = t
		}
		if item == "" || strings.HasPrefix(item, "array") {
			return "array:any"
		}
		return "array:" + item
	default:
		return jsonType(v)
	}
}

// mergeType combines two observations of the same key.
func mergeType(a, b string) string {
	switch {
	case a == "" || a == b:
		return b
	case b == "":
		return a
	case (a == "integer" && b == "number") || (a == "number" && b == "integer"):
		return "number"
	case strings.HasPrefix(a, "array") && strings.HasPrefix(b, "array"):
		if a == "array:any" {
			return b
		}
		if b == "array:any" {
			return a
		}
		return "array:any"
	}
	return "any"
}

func jsonType(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

func (c *checker) walk(s *Schema, v any, path []string) {
	if s == nil || v == nil {
		return
	}
	if s.Ref != "" {
		_, cs := c.g.component(s.Ref)
		c.walk(cs, v, path)
		return
	}
	c.g.path = path
	s = c.g.override(s)
	ts, _ := s.Types()
	if len(ts) == 0 {
		switch {
		case len(s.props()) > 0:
			ts = []string{"object"}
		case s.Items != nil:
			ts = []string{"array"}
		default:
			return // any
		}
	}
	if len(ts) > 1 {
		return // decoded as any
	}
	jt := jsonType(v)
	ok := jt == ts[0] || (ts[0] == "number" && jt == "integer")
	if !ok {
		key := c.g.plat.Segment + " " + c.g.opID + " " + strings.Join(path, ".")
		if c.mismatches[key] == nil {
			c.mismatches[key] = map[string]bool{"schema:" + ts[0]: true}
		}
		c.mismatches[key][jt] = true
		return
	}
	switch ts[0] {
	case "array":
		for _, it := range v.([]any) {
			c.walk(s.Items, it, append(append([]string(nil), path...), "[]"))
		}
	case "object":
		if len(s.props()) == 0 {
			return
		}
		for k, val := range v.(map[string]any) {
			ps, declared := s.Properties.M[k]
			if !declared {
				key := c.g.plat.Segment + " " + c.g.opID + " " + strings.Join(path, ".") + "." + k
				c.undeclared[key]++
				prev, seen := c.inferred[key]
				t := infer(val)
				if seen {
					t = mergeType(prev, t)
				}
				c.inferred[key] = t
				continue
			}
			c.walk(ps, val, append(append([]string(nil), path...), k))
		}
	}
}
