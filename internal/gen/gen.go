package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type kind int

const (
	kScalar kind = iota
	kStruct
	kSlice
	kMap
	kAny
)

type fieldDef struct {
	GoName string
	JSON   string
	Type   string // full Go type expression as written in the struct
	Base   string // scalar base type for getters (string, int64…) or the full type
	Kind   kind
	Ptr    bool
	Omit   bool
	Doc    string
}

type structDef struct {
	Name   string
	Doc    string
	Fields []*fieldDef
	Resp   bool // response side: gets nil-safe getters
	Top    bool // a method's response: gets RawJSON
}

type opDef struct {
	ID, Method, Path, GoName, Summary, Description string
	Params, Response                               string // type names
	Media                                          bool
	Query                                          []queryParam
	Pages                                          *pageDef
	Example                                        json.RawMessage
	Tags                                           []string
}

type queryParam struct {
	Name, GoName, Doc, In string
	Required              bool
}

// pageDef says how to follow an operation's pages.
type pageDef struct {
	ReqField     string // Go field on Params set to the next cursor (Cursor or After)
	ReqType      string // its Go base type
	NextField    string // getter on the response giving the next cursor ("" when none)
	NextType     string
	NextURLField string // getter giving a next-page URL whose `after` query param continues
	HasMore      bool   // response has hasMore
}

type pkgGen struct {
	plat     platform
	spec     *Spec
	structs  []*structDef
	byName   map[string]*structDef
	bySig    map[string]*structDef
	reserved map[string]bool
	ops      []*opDef
	path     []string // property path while walking, for overrides
	opID     string
	warnings []string
}

func newPkgGen(p platform, s *Spec) *pkgGen {
	return &pkgGen{plat: p, spec: s, byName: map[string]*structDef{}, bySig: map[string]*structDef{},
		reserved: map[string]bool{"Service": true, "Caller": true, "Platform": true, "New": true, "DocsURL": true}}
}

type tctx struct {
	hint   string // preferred type name for a nested struct
	op     string // operation Go name
	parent string // enclosing struct name
	resp   bool
}

func (g *pkgGen) component(ref string) (string, *Schema) {
	name := ref[strings.LastIndex(ref, "/")+1:]
	return name, g.spec.Components.Schemas[name]
}

// override applies spec corrections found by checking live responses.
func (g *pkgGen) override(s *Schema) *Schema {
	key := g.plat.Segment + " " + g.opID + " " + strings.Join(g.path, ".")
	if t, ok := typeOverrides[key]; ok {
		c := *s
		c.Type = json.RawMessage(t)
		usedOverrides[key] = true
		return &c
	}
	return s
}

// sig is a structural signature: two schemas with the same signature share a Go type.
func (g *pkgGen) sig(s *Schema, resp bool) string {
	if s == nil {
		return "any"
	}
	if s.Ref != "" {
		return "ref:" + s.Ref
	}
	ts, _ := s.Types()
	var b strings.Builder
	b.WriteString(strings.Join(ts, "|"))
	if s.Properties != nil {
		keys := append([]string(nil), s.Properties.Keys...)
		sort.Strings(keys)
		b.WriteString("{")
		req := map[string]bool{}
		for _, r := range s.Required {
			req[r] = true
		}
		for _, k := range keys {
			fmt.Fprintf(&b, "%s%v:%s,", k, req[k] && !resp, g.sig(s.Properties.M[k], resp))
		}
		b.WriteString("}")
	}
	if s.Items != nil {
		b.WriteString("[" + g.sig(s.Items, resp) + "]")
	}
	return b.String()
}

// goType returns the Go type for a schema (without the optional pointer).
func (g *pkgGen) goType(s *Schema, c tctx) (string, kind) {
	if s == nil {
		return "any", kAny
	}
	if s.Ref != "" {
		name, cs := g.component(s.Ref)
		if cs == nil {
			g.warnings = append(g.warnings, "missing component "+s.Ref)
			return "any", kAny
		}
		if len(cs.props()) > 0 {
			return g.structFor(cs, c, name, false), kStruct
		}
		return g.goType(cs, c)
	}
	ts, _ := s.Types()
	if len(ts) == 0 {
		switch {
		case len(s.props()) > 0:
			ts = []string{"object"}
		case s.Items != nil:
			ts = []string{"array"}
		default:
			return "any", kAny
		}
	}
	if len(ts) > 1 {
		return "any", kAny
	}
	switch ts[0] {
	case "string":
		return "string", kScalar
	case "integer":
		return "int64", kScalar
	case "number":
		return "float64", kScalar
	case "boolean":
		return "bool", kScalar
	case "array":
		if s.Items == nil {
			return "[]any", kSlice
		}
		g.path = append(g.path, "[]")
		it := g.override(s.Items)
		elem, _ := g.goType(it, tctx{hint: singularHint(c.hint), op: c.op, parent: c.parent, resp: c.resp})
		g.path = g.path[:len(g.path)-1]
		return "[]" + elem, kSlice
	case "object":
		if len(s.props()) > 0 {
			return g.structFor(s, c, "", false), kStruct
		}
		var ap Schema
		if len(s.AdditionalProperties) > 0 && json.Unmarshal(s.AdditionalProperties, &ap) == nil {
			if apt, _ := ap.Types(); len(apt) > 0 || ap.Ref != "" {
				elem, _ := g.goType(&ap, tctx{hint: c.hint + "Value", op: c.op, parent: c.parent, resp: c.resp})
				return "map[string]" + elem, kMap
			}
		}
		return "map[string]any", kMap
	}
	return "any", kAny
}

func singularHint(h string) string { return goName(singular(h)) }

func (g *pkgGen) taken(n string) bool {
	_, comp := g.spec.Components.Schemas[n]
	return g.byName[n] != nil || g.reserved[n] || comp
}

// structFor registers (or reuses) the struct for an object schema and returns its name.
// fixed is a name that must be used (components and top-level types); top forces a new type.
func (g *pkgGen) structFor(s *Schema, c tctx, fixed string, top bool) string {
	ns := "resp:"
	if !c.resp {
		ns = "req:"
	}
	sig := ns + g.sig(s, c.resp)
	if fixed != "" && g.byName[fixed] != nil && !g.reserved[fixed] {
		if top {
			g.byName[fixed].Top = true
		}
		return fixed
	}
	if !top {
		if d := g.bySig[sig]; d != nil {
			return d.Name
		}
	}
	name := fixed
	if name == "" {
		base := c.hint
		if base == "" {
			base = "Object"
		}
		for _, cand := range []string{base, c.op + base, c.parent + base} {
			if !g.taken(cand) {
				name = cand
				break
			}
		}
		for i := 2; name == ""; i++ {
			if cand := fmt.Sprintf("%s%s%d", c.parent, base, i); !g.taken(cand) {
				name = cand
			}
		}
	}
	d := &structDef{Name: name, Doc: s.Description, Resp: c.resp, Top: top}
	g.byName[name] = d
	if !top {
		g.bySig[sig] = d
	}
	g.structs = append(g.structs, d)

	req := map[string]bool{}
	for _, r := range s.Required {
		req[r] = true
	}
	used := map[string]bool{}
	if top && c.resp {
		used["RawJSON"] = true
	}
	for _, key := range s.props() {
		g.path = append(g.path, key)
		ps := g.override(s.Properties.M[key])
		fn := goName(key)
		for i := 2; used[fn]; i++ {
			fn = fmt.Sprintf("%s%d", goName(key), i)
		}
		used[fn] = true
		t, k := g.goType(ps, tctx{hint: goName(key), op: c.op, parent: name, resp: c.resp})
		g.path = g.path[:len(g.path)-1]
		f := &fieldDef{GoName: fn, JSON: key, Base: t, Kind: k, Doc: ps.Description, Omit: true}
		switch k {
		case kScalar:
			if c.resp || !req[key] {
				f.Ptr = true
			} else {
				f.Omit = false
			}
		case kStruct:
			f.Ptr = true
		}
		f.Type = t
		if f.Ptr {
			f.Type = "*" + t
		}
		d.Fields = append(d.Fields, f)
	}
	return name
}

func (g *pkgGen) build() error {
	// Reserve top-level names first so nested types never take them.
	type entry struct {
		path, method string
		op           *Operation
	}
	var entries []entry
	for _, p := range g.spec.Paths.Keys {
		item := g.spec.Paths.M[p]
		for _, m := range []string{"get", "post"} {
			if op := item[m]; op != nil {
				entries = append(entries, entry{p, m, op})
			}
		}
	}
	for _, e := range entries {
		n := goName(e.op.OperationID)
		g.reserved[n+"Params"] = true
		g.reserved[n+"Response"] = true
		g.reserved[n+"Pages"] = true
	}
	for _, e := range entries {
		op := e.op
		path := e.path
		if p, ok := pathOverrides[g.plat.Segment+" "+op.OperationID]; ok {
			path = p
			usedOverrides["path "+g.plat.Segment+" "+op.OperationID] = true
		}
		od := &opDef{ID: op.OperationID, Method: strings.ToUpper(e.method), Path: path, GoName: goName(op.OperationID),
			Summary: op.Summary, Description: op.Description, Tags: op.Tags}
		g.opID = op.OperationID
		c := tctx{op: od.GoName}
		if e.method == "get" {
			od.Media = true
			od.Params = od.GoName + "Params"
			sd := &structDef{Name: od.Params, Doc: fmt.Sprintf("%s holds the query and header parameters of %s.", od.Params, od.GoName)}
			g.byName[sd.Name] = sd
			g.structs = append(g.structs, sd)
			for _, prm := range op.Parameters {
				q := queryParam{Name: prm.Name, GoName: goName(prm.Name), Doc: prm.Description, In: prm.In, Required: prm.Required}
				od.Query = append(od.Query, q)
				f := &fieldDef{GoName: q.GoName, JSON: prm.Name, Base: "string", Type: "string", Kind: kScalar, Doc: prm.Description}
				if !prm.Required {
					f.Ptr, f.Type = true, "*string"
				}
				sd.Fields = append(sd.Fields, f)
			}
			g.ops = append(g.ops, od)
			continue
		}
		mt := op.RequestBody.Content["application/json"]
		rs := mt.Schema
		if rs.Ref != "" {
			_, rs = g.component(rs.Ref)
		}
		for _, ex := range mt.Examples {
			od.Example = ex.Value
			break
		}
		if len(mt.Example) > 0 {
			od.Example = mt.Example
		}
		c.resp = false
		g.path = []string{"req"}
		od.Params = g.structFor(rs, c, od.GoName+"Params", true)
		g.byName[od.Params].Doc = fmt.Sprintf("%s is the request body of %s.", od.Params, od.GoName)

		r200 := op.Responses["200"]
		var respSchema *Schema
		if r200 != nil {
			if m := r200.Content["application/json"]; m != nil {
				respSchema = m.Schema
			}
		}
		if respSchema == nil {
			respSchema = &Schema{Type: json.RawMessage(`"object"`)}
		}
		c.resp = true
		g.path = []string{"resp"}
		if respSchema.Ref != "" {
			name, cs := g.component(respSchema.Ref)
			od.Response = g.structFor(cs, c, name, true)
		} else {
			od.Response = g.structFor(respSchema, c, od.GoName+"Response", true)
			g.byName[od.Response].Doc = fmt.Sprintf("%s is the response of %s.", od.Response, od.GoName)
		}
		od.Pages = g.pageDef(od)
		g.ops = append(g.ops, od)
	}
	return nil
}

func fieldByJSON(d *structDef, key string) *fieldDef {
	if d == nil {
		return nil
	}
	for _, f := range d.Fields {
		if f.JSON == key {
			return f
		}
	}
	return nil
}

// pageDef detects cursor pagination: a cursor/after request field and a
// next cursor in the response.
func (g *pkgGen) pageDef(od *opDef) *pageDef {
	params, resp := g.byName[od.Params], g.byName[od.Response]
	var req *fieldDef
	for _, k := range []string{"cursor", "after"} {
		if f := fieldByJSON(params, k); f != nil && f.Kind == kScalar {
			req = f
			break
		}
	}
	if req == nil {
		return nil
	}
	pd := &pageDef{ReqField: req.GoName, ReqType: req.Base}
	for _, k := range []string{"nextCursor", "cursor", "nextAfter", "after"} {
		if f := fieldByJSON(resp, k); f != nil && f.Kind == kScalar && (f.Base == "string" || f.Base == "int64") {
			pd.NextField, pd.NextType = f.GoName, f.Base
			break
		}
	}
	if f := fieldByJSON(resp, "nextPageUrl"); f != nil && req.JSON == "after" && f.Base == "string" {
		pd.NextURLField = f.GoName
	}
	if pd.NextField == "" && pd.NextURLField == "" {
		return nil
	}
	if f := fieldByJSON(resp, "hasMore"); f != nil && f.Base == "bool" {
		pd.HasMore = true
	}
	if pd.ReqType != "string" && pd.ReqType != "int64" {
		return nil
	}
	return pd
}

// ---- emission ----

func comment(b *bytes.Buffer, indent, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	paras := strings.Split(text, "\n\n")
	for pi, p := range paras {
		if pi > 0 {
			b.WriteString(indent + "//\n")
		}
		line := ""
		for _, w := range strings.Fields(p) {
			if line != "" && len(line)+1+len(w) > 90 {
				b.WriteString(indent + "// " + line + "\n")
				line = ""
			}
			if line == "" {
				line = w
			} else {
				line += " " + w
			}
		}
		if line != "" {
			b.WriteString(indent + "// " + line + "\n")
		}
	}
}

func docsURL(p platform, opID string) string {
	if opID == "" {
		return "https://fetchlayer.dev/documentation/" + p.Segment
	}
	return "https://fetchlayer.dev/documentation/" + p.Segment + "/endpoints/" + opID
}

func zero(t string) string {
	switch t {
	case "string":
		return `""`
	case "int64", "float64":
		return "0"
	case "bool":
		return "false"
	}
	return "nil"
}

func (g *pkgGen) emit() ([]byte, error) {
	var b bytes.Buffer
	p := g.plat
	fmt.Fprintf(&b, "// Code generated by internal/gen from spec/%s.json. DO NOT EDIT.\n\n", p.Segment)
	desc := strings.TrimSpace(strings.SplitN(g.spec.Info.Description, "\n\n", 2)[0])
	comment(&b, "", fmt.Sprintf("Package %s is the %s part of the FetchLayer Go SDK: typed requests and responses for the FetchLayer %s API (%d endpoints).",
		p.Pkg, p.Name, p.Name, len(g.ops)))
	b.WriteString("//\n")
	if desc != "" {
		comment(&b, "", desc)
		b.WriteString("//\n")
	}
	comment(&b, "", fmt.Sprintf("Use it through the root client, which handles authentication, retries and errors: client := fetchlayer.NewClient(); client.%s.%s(ctx, &%s.%s{...}).",
		p.Field, g.ops[0].GoName, p.Pkg, g.ops[0].Params))
	b.WriteString("//\n")
	comment(&b, "", "Response fields are pointers because the API may leave any of them out; each has a nil-safe getter (GetX) that returns the zero value instead. A response's RawJSON holds the body exactly as received, including fields this version does not know yet.")
	b.WriteString("//\n")
	fmt.Fprintf(&b, "// API reference: %s\n", docsURL(p, ""))
	fmt.Fprintf(&b, "package %s\n\n", p.Pkg)

	needIter := false
	needURL := false
	needStrconv := false
	for _, o := range g.ops {
		if o.Pages != nil {
			needIter = true
			if o.Pages.NextURLField != "" {
				needURL = true
			}
			if o.Pages.NextType != o.Pages.ReqType && o.Pages.NextType != "" {
				needStrconv = true
			}
			if o.Pages.NextURLField != "" && o.Pages.ReqType == "int64" {
				needStrconv = true
			}
		}
		if o.Media {
			needURL = true
		}
	}
	b.WriteString("import (\n\t\"context\"\n\t\"encoding/json\"\n")
	if needIter {
		b.WriteString("\t\"iter\"\n")
	}
	b.WriteString("\t\"net/http\"\n\t\"net/url\"\n")
	if needStrconv {
		b.WriteString("\t\"strconv\"\n")
	}
	b.WriteString(")\n\n")
	_ = needURL

	fmt.Fprintf(&b, "// Platform is the platform's route segment on https://api.fetchlayer.dev.\nconst Platform = %q\n\n", p.Segment)
	fmt.Fprintf(&b, "// DocsURL is the platform's API reference.\nconst DocsURL = %q\n\n", docsURL(p, ""))
	b.WriteString(`// Caller sends requests to the FetchLayer API. *fetchlayer.Client implements it;
// tests can substitute their own.
type Caller interface {
	// Call sends a JSON request and decodes the JSON response into out.
	Call(ctx context.Context, platform, method, path string, body, out any) error
	// Stream sends a GET request and returns the raw response; the caller closes its body.
	Stream(ctx context.Context, platform, path string, query url.Values, header http.Header) (*http.Response, error)
}

`)
	comment(&b, "", fmt.Sprintf("Service calls the FetchLayer %s API. Get one from fetchlayer.Client.%s, or with New.", p.Name, p.Field))
	b.WriteString("type Service struct{ c Caller }\n\n")
	b.WriteString("// New returns a Service that sends its requests through c.\nfunc New(c Caller) *Service { return &Service{c: c} }\n\n")
	// keep encoding/json used even when no struct has RawJSON
	b.WriteString("var _ json.RawMessage\n\n")

	for _, o := range g.ops {
		g.emitOp(&b, o)
	}
	for _, d := range g.structs {
		g.emitStruct(&b, d)
	}
	src := b.Bytes()
	out, err := format.Source(src)
	if err != nil {
		return src, err
	}
	return out, nil
}

func (g *pkgGen) emitOp(b *bytes.Buffer, o *opDef) {
	p := g.plat
	sum := strings.TrimSuffix(strings.TrimSpace(o.Summary), ".")
	comment(b, "", fmt.Sprintf("%s: %s (%s /%s%s).", o.GoName, sum, o.Method, p.Segment, o.Path))
	if o.Description != "" {
		b.WriteString("//\n")
		comment(b, "", o.Description)
	}
	b.WriteString("//\n")
	fmt.Fprintf(b, "// Docs: %s\n", docsURL(p, o.ID))
	if o.Media {
		fmt.Fprintf(b, "func (s *Service) %s(ctx context.Context, params *%s) (*http.Response, error) {\n", o.GoName, o.Params)
		fmt.Fprintf(b, "\tif params == nil {\n\t\tparams = &%s{}\n\t}\n", o.Params)
		b.WriteString("\tq := url.Values{}\n\th := http.Header{}\n")
		for _, q := range o.Query {
			target := "q"
			if q.In == "header" {
				target = "h"
			}
			if q.Required {
				fmt.Fprintf(b, "\tif params.%s != \"\" {\n\t\t%s.Set(%q, params.%s)\n\t}\n", q.GoName, target, q.Name, q.GoName)
			} else {
				fmt.Fprintf(b, "\tif params.%s != nil {\n\t\t%s.Set(%q, *params.%s)\n\t}\n", q.GoName, target, q.Name, q.GoName)
			}
		}
		fmt.Fprintf(b, "\treturn s.c.Stream(ctx, Platform, %q, q, h)\n}\n\n", o.Path)
		return
	}
	fmt.Fprintf(b, "func (s *Service) %s(ctx context.Context, params *%s) (*%s, error) {\n", o.GoName, o.Params, o.Response)
	fmt.Fprintf(b, "\tif params == nil {\n\t\tparams = &%s{}\n\t}\n", o.Params)
	fmt.Fprintf(b, "\tout := new(%s)\n", o.Response)
	fmt.Fprintf(b, "\tif err := s.c.Call(ctx, Platform, %q, %q, params, out); err != nil {\n\t\treturn nil, err\n\t}\n\treturn out, nil\n}\n\n", o.Method, o.Path)

	if pd := o.Pages; pd != nil {
		follow := "nextCursor"
		if pd.NextField == "" {
			follow = "the after parameter of nextPageUrl"
		}
		comment(b, "", fmt.Sprintf("%sPages iterates over the pages of %s, starting from params (and params.%s, if set) and following %s until the last page. On an error it yields the error and stops. Each page is one billed request; break out of the loop to stop early.",
			o.GoName, o.GoName, pd.ReqField, follow))
		fmt.Fprintf(b, "func (s *Service) %sPages(ctx context.Context, params *%s) iter.Seq2[*%s, error] {\n", o.GoName, o.Params, o.Response)
		fmt.Fprintf(b, "\tvar base %s\n\tif params != nil {\n\t\tbase = *params\n\t}\n", o.Params)
		fmt.Fprintf(b, "\treturn func(yield func(*%s, error) bool) {\n\t\tp := base\n\t\tseen := map[string]bool{}\n\t\tfor {\n", o.Response)
		fmt.Fprintf(b, "\t\t\tout, err := s.%s(ctx, &p)\n\t\t\tif !yield(out, err) || err != nil {\n\t\t\t\treturn\n\t\t\t}\n", o.GoName)
		b.WriteString("\t\t\tvar next string\n")
		if pd.NextField != "" {
			if pd.NextType == "int64" {
				fmt.Fprintf(b, "\t\t\tif out.%s != nil {\n\t\t\t\tnext = strconv.FormatInt(*out.%s, 10)\n\t\t\t}\n", pd.NextField, pd.NextField)
			} else {
				fmt.Fprintf(b, "\t\t\tnext = out.Get%s()\n", pd.NextField)
			}
		}
		if pd.NextURLField != "" {
			fmt.Fprintf(b, "\t\t\tif next == \"\" {\n\t\t\t\tif u, err := url.Parse(out.Get%s()); err == nil {\n\t\t\t\t\tnext = u.Query().Get(\"after\")\n\t\t\t\t}\n\t\t\t}\n", pd.NextURLField)
		}
		b.WriteString("\t\t\tif next == \"\" || seen[next]")
		if pd.HasMore {
			b.WriteString(" || (out.HasMore != nil && !*out.HasMore)")
		}
		b.WriteString(" {\n\t\t\t\treturn\n\t\t\t}\n\t\t\tseen[next] = true\n")
		if pd.ReqType == "int64" {
			fmt.Fprintf(b, "\t\t\tn, err := strconv.ParseInt(next, 10, 64)\n\t\t\tif err != nil {\n\t\t\t\treturn\n\t\t\t}\n\t\t\tp.%s = &n\n", pd.ReqField)
		} else {
			fmt.Fprintf(b, "\t\t\tp.%s = &next\n", pd.ReqField)
		}
		b.WriteString("\t\t}\n\t}\n}\n\n")
	}
}

func (g *pkgGen) emitStruct(b *bytes.Buffer, d *structDef) {
	doc := d.Doc
	if doc == "" {
		doc = d.Name + " is part of a " + g.plat.Name + " response."
		if !d.Resp {
			doc = d.Name + " is part of a " + g.plat.Name + " request."
		}
	} else if !strings.HasPrefix(doc, d.Name+" ") {
		doc = d.Name + ": " + doc
	}
	comment(b, "", doc)
	fmt.Fprintf(b, "type %s struct {\n", d.Name)
	for _, f := range d.Fields {
		comment(b, "\t", f.Doc)
		tag := f.JSON
		if f.Omit {
			tag += ",omitempty"
		}
		fmt.Fprintf(b, "\t%s %s `json:%q`\n", f.GoName, f.Type, tag)
	}
	if d.Top && d.Resp {
		b.WriteString("\n\t// RawJSON is the response body exactly as received.\n\tRawJSON json.RawMessage `json:\"-\"`\n")
	}
	b.WriteString("}\n\n")
	if !d.Resp {
		return
	}
	for _, f := range d.Fields {
		getter := "Get" + f.GoName
		switch {
		case f.Kind == kScalar:
			fmt.Fprintf(b, "// %s returns %s, or %s when it is absent.\nfunc (x *%s) %s() %s {\n\tif x == nil || x.%s == nil {\n\t\treturn %s\n\t}\n\treturn *x.%s\n}\n\n",
				getter, f.GoName, zero(f.Base), d.Name, getter, f.Base, f.GoName, zero(f.Base), f.GoName)
		default:
			fmt.Fprintf(b, "// %s returns %s, or nil when it is absent.\nfunc (x *%s) %s() %s {\n\tif x == nil {\n\t\treturn nil\n\t}\n\treturn x.%s\n}\n\n",
				getter, f.GoName, d.Name, getter, f.Type, f.GoName)
		}
	}
}

var timeoutRange = regexp.MustCompile(`1[,_]?000\s*(?:–|-|to)\s*(\d[\d,_]*)`)

// timeoutMax is the smallest documented timeoutMs maximum on the platform's routes, or 0.
func (g *pkgGen) timeoutMax() int {
	best := 0
	for _, o := range g.ops {
		d := g.byName[o.Params]
		f := fieldByJSON(d, "timeoutMs")
		if f == nil {
			continue
		}
		m := timeoutRange.FindStringSubmatch(f.Doc)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(strings.NewReplacer(",", "", "_", "").Replace(m[1]))
		if err == nil && n >= 1000 && (best == 0 || n < best) {
			best = n
		}
	}
	return best
}
