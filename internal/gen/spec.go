package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// OMap is a JSON object decoded with its key order kept, so that the
// generated code follows the spec's order and is reproducible.
type OMap[T any] struct {
	Keys []string
	M    map[string]T
}

// UnmarshalJSON decodes an object keeping key order.
func (o *OMap[T]) UnmarshalJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	t, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := t.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("expected object, got %v", t)
	}
	o.M = map[string]T{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return err
		}
		k := kt.(string)
		var v T
		if err := dec.Decode(&v); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		if _, dup := o.M[k]; !dup {
			o.Keys = append(o.Keys, k)
		}
		o.M[k] = v
	}
	_, err = dec.Token()
	return err
}

// Schema is the subset of JSON Schema the FetchLayer specs use.
type Schema struct {
	Type                 json.RawMessage   `json:"type"`
	Properties           *OMap[*Schema]    `json:"properties"`
	Items                *Schema           `json:"items"`
	Required             []string          `json:"required"`
	Description          string            `json:"description"`
	Ref                  string            `json:"$ref"`
	AdditionalProperties json.RawMessage   `json:"additionalProperties"`
	Format               string            `json:"format"`
	Example              json.RawMessage   `json:"example"`
	OneOf                []*Schema         `json:"oneOf"`
	AnyOf                []*Schema         `json:"anyOf"`
	Enum                 []json.RawMessage `json:"enum"`
}

// Types returns the schema's types without "null", and whether null is allowed.
func (s *Schema) Types() (types []string, nullable bool) {
	if len(s.Type) == 0 {
		return nil, false
	}
	var one string
	if err := json.Unmarshal(s.Type, &one); err == nil {
		return []string{one}, false
	}
	var many []string
	_ = json.Unmarshal(s.Type, &many)
	for _, t := range many {
		if t == "null" {
			nullable = true
			continue
		}
		types = append(types, t)
	}
	return types, nullable
}

func (s *Schema) props() []string {
	if s.Properties == nil {
		return nil
	}
	return s.Properties.Keys
}

// Spec is one platform's OpenAPI document.
type Spec struct {
	Info struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Version     string `json:"version"`
	} `json:"info"`
	Servers []struct {
		URL string `json:"url"`
	} `json:"servers"`
	Paths      OMap[map[string]*Operation] `json:"paths"`
	Components struct {
		Schemas map[string]*Schema `json:"schemas"`
	} `json:"components"`
}

// Operation is one OpenAPI operation.
type Operation struct {
	OperationID string   `json:"operationId"`
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Parameters  []struct {
		Name        string  `json:"name"`
		In          string  `json:"in"`
		Required    bool    `json:"required"`
		Description string  `json:"description"`
		Schema      *Schema `json:"schema"`
	} `json:"parameters"`
	RequestBody *struct {
		Content map[string]*MediaType `json:"content"`
	} `json:"requestBody"`
	Responses map[string]*struct {
		Description string                `json:"description"`
		Content     map[string]*MediaType `json:"content"`
	} `json:"responses"`
}

// MediaType is a request or response body.
type MediaType struct {
	Schema   *Schema `json:"schema"`
	Examples map[string]struct {
		Value json.RawMessage `json:"value"`
	} `json:"examples"`
	Example json.RawMessage `json:"example"`
}

// normalize repairs documentation shorthand that leaked into the specs as
// property names: "id / url / title" becomes three properties sharing the
// schema, and keys that cannot be JSON field names ("(mention, hashtag)") are
// dropped with a warning (their values stay in RawJSON).
func normalize(s *Schema, where string, warn func(string)) {
	if s == nil {
		return
	}
	if s.Properties != nil {
		var keys []string
		m := map[string]*Schema{}
		for _, k := range s.Properties.Keys {
			v := s.Properties.M[k]
			normalize(v, where+"."+k, warn)
			parts := []string{k}
			if strings.Contains(k, " / ") {
				parts = strings.Split(k, " / ")
			}
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if !validKey(p) {
					warn(fmt.Sprintf("dropped property %q at %s", k, where))
					continue
				}
				if _, dup := m[p]; dup {
					continue
				}
				keys = append(keys, p)
				if len(parts) > 1 {
					// One schema documents several fields: keep a scalar type,
					// otherwise the parts' types are unknown (overrides fix them).
					if ts, _ := v.Types(); len(ts) != 1 || ts[0] == "object" || ts[0] == "array" {
						m[p] = &Schema{Description: v.Description}
						continue
					}
				}
				m[p] = v
			}
		}
		s.Properties.Keys, s.Properties.M = keys, m
	}
	normalize(s.Items, where+"[]", warn)
}

func validKey(k string) bool {
	if k == "" {
		return false
	}
	for _, r := range k {
		if !(r == '_' || r == '-' || r == '$' || r == '@' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// liveFields are response keys the published spec does not declare but live
// responses carry, with their observed type: "<platform> <operationId> <path>"
// → "string", "integer", "array:string", "object", "any"… Written by
// `go run ./internal/gen -check <dir> -write-live-fields`.
var liveFields map[string]string

func loadLiveFields(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "internal", "gen", "live_fields.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &liveFields)
}

func typeSchema(t string) *Schema {
	const doc = "Not in the published API spec: seen in live responses, so it may change."
	switch {
	case t == "any" || t == "":
		return &Schema{Description: doc}
	case t == "object":
		return &Schema{Type: json.RawMessage(`["object","null"]`), Description: doc}
	case strings.HasPrefix(t, "array:"):
		it := strings.TrimPrefix(t, "array:")
		items := &Schema{}
		if it == "object" {
			items.Type = json.RawMessage(`"object"`)
		} else if it != "any" {
			items.Type = json.RawMessage(strconv.Quote(it))
		}
		return &Schema{Type: json.RawMessage(`["array","null"]`), Items: items, Description: doc}
	}
	return &Schema{Type: json.RawMessage(`["` + t + `","null"]`), Description: doc}
}

// addLiveFields adds the liveFields of this platform to its response schemas.
func addLiveFields(g *pkgGen, s *Spec, warn func(string)) {
	keys := make([]string, 0, len(liveFields))
	for k := range liveFields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts := strings.SplitN(k, " ", 3)
		if len(parts) != 3 || parts[0] != g.plat.Segment {
			continue
		}
		var op *Operation
		for _, p := range s.Paths.Keys {
			if o := s.Paths.M[p]["post"]; o != nil && o.OperationID == parts[1] {
				op = o
			}
		}
		if op == nil {
			warn("live field for unknown operation: " + k)
			continue
		}
		cur := op.Responses["200"].Content["application/json"].Schema
		path := strings.Split(parts[2], ".")
		ok := path[0] == "resp"
		for _, seg := range path[1 : len(path)-1] {
			if cur != nil && cur.Ref != "" {
				_, cur = g.component(cur.Ref)
			}
			if cur == nil {
				break
			}
			if seg == "[]" {
				cur = cur.Items
			} else if cur.Properties != nil {
				cur = cur.Properties.M[seg]
			} else {
				cur = nil
			}
		}
		if cur != nil && cur.Ref != "" {
			_, cur = g.component(cur.Ref)
		}
		if !ok || cur == nil || cur.Properties == nil {
			warn("live field path not found: " + k)
			continue
		}
		name := path[len(path)-1]
		if _, exists := cur.Properties.M[name]; exists {
			continue
		}
		cur.Properties.Keys = append(cur.Properties.Keys, name)
		cur.Properties.M[name] = typeSchema(liveFields[k])
	}
}
