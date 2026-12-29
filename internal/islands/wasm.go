package islands

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// A package under wasm/ is ordinary Go: the server imports it. Its exported
// functions are also what a page calls once it is compiled to WebAssembly
// (#342), and this file reads them the way the rest of the package reads props,
// so both sides of the bridge come from one declaration.

// WasmKind says how a value crosses the bridge.
type WasmKind int

const (
	KindJSON    WasmKind = iota // encoding/json, for structs, slices and maps
	KindBool                    // boolean
	KindInt                     // number, through Int
	KindFloat                   // number, through Float
	KindString                  // string
	KindBytes                   // []byte ↔ Uint8Array, copied once
	KindFloat32                 // []float32 ↔ Float32Array, copied once
	KindFloat64                 // []float64 ↔ Float64Array, copied once
	KindInt32                   // []int32 ↔ Int32Array, copied once
)

// WasmValue is a parameter or a result.
type WasmValue struct {
	Name string
	Go   string // the type, written for a file outside the package
	TS   string
	Kind WasmKind
}

// WasmFunc is one exported function the page can call.
type WasmFunc struct {
	Name   string // as in Go: "Step"
	JS     string // as in JavaScript: "step"
	Doc    string
	Params []WasmValue
	Result *WasmValue
	Err    bool // the last result is an error, thrown on the other side
}

// WasmPackage is what the bridge is written from.
type WasmPackage struct {
	Name    string
	Funcs   []WasmFunc
	Objects []Object
	Imports map[string]string // name → path, of the packages the types mention
	Notes   []string          // functions left out, and why
	MaxKB   int               // //trilha:wasm maxGzipKB=N in the package comment; 0 is no budget
}

// ScanWasm reads the exported functions of the package in dir. A function with
// a type that has no way across is left out with a note.
func ScanWasm(dir string) (*WasmPackage, error) {
	s := newScanner(dir)
	matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	for _, p := range matches {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(s.fset, p, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		s.pkgName[dir] = f.Name.Name
		s.files = append(s.files, fileInfo{path: p, dir: dir, file: f})
	}
	if len(s.files) == 0 {
		return nil, nil
	}
	own := len(s.files)
	if err := s.modulePackages(dir); err != nil {
		return nil, err
	}
	for _, fi := range s.files {
		s.index(fi)
	}
	pkg := &WasmPackage{Name: s.pkgName[dir], Imports: map[string]string{}}
	for _, fi := range s.files[:own] {
		if pkg.MaxKB == 0 {
			pkg.MaxKB = wasmBudget(fi.file)
		}
		for _, d := range fi.file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || !fd.Name.IsExported() {
				continue
			}
			f, why := s.wasmFunc(pkg, fi, fd)
			if why != "" {
				pkg.Notes = append(pkg.Notes, fmt.Sprintf("%s: %s is not in the bridge: %s", s.where(fi, fd), fd.Name.Name, why))
				continue
			}
			pkg.Funcs = append(pkg.Funcs, *f)
		}
	}
	sort.Slice(pkg.Funcs, func(i, j int) bool { return pkg.Funcs[i].Name < pkg.Funcs[j].Name })
	pkg.Objects = s.res.Objects
	pkg.Notes = append(pkg.Notes, s.res.Notes...)
	sort.Strings(pkg.Notes)
	return pkg, nil
}

func wasmBudget(f *ast.File) int {
	for _, g := range f.Comments {
		for _, c := range g.List {
			rest, ok := strings.CutPrefix(c.Text, "//trilha:wasm ")
			if !ok {
				continue
			}
			for _, kv := range strings.Fields(rest) {
				if v, ok := strings.CutPrefix(kv, "maxGzipKB="); ok {
					n, _ := strconv.Atoi(v)
					return n
				}
			}
		}
	}
	return 0
}

func (s *scanner) wasmFunc(pkg *WasmPackage, fi fileInfo, fd *ast.FuncDecl) (*WasmFunc, string) {
	if fd.Type.TypeParams != nil {
		return nil, "it has type parameters"
	}
	f := &WasmFunc{Name: fd.Name.Name, JS: jsName(fd.Name.Name), Doc: docText(fd.Doc)}
	imports := map[string]string{}
	for _, p := range fd.Type.Params.List {
		v, why := s.wasmValue(fi, p.Type, imports)
		if why != "" {
			return nil, why
		}
		names := p.Names
		if len(names) == 0 {
			names = []*ast.Ident{ast.NewIdent("_")}
		}
		for _, n := range names {
			one := *v
			one.Name = n.Name
			if n.Name == "_" || tsReserved[n.Name] {
				one.Name = "arg" + strconv.Itoa(len(f.Params))
			}
			f.Params = append(f.Params, one)
		}
	}
	var results []ast.Expr
	if fd.Type.Results != nil {
		for _, r := range fd.Type.Results.List {
			for range max(1, len(r.Names)) {
				results = append(results, r.Type)
			}
		}
	}
	if n := len(results); n > 0 {
		if id, ok := results[n-1].(*ast.Ident); ok && id.Name == "error" {
			f.Err = true
			results = results[:n-1]
		}
	}
	switch len(results) {
	case 0:
	case 1:
		v, why := s.wasmValue(fi, results[0], imports)
		if why != "" {
			return nil, why
		}
		f.Result = v
	default:
		return nil, "it returns more than one value besides the error; return a struct"
	}
	for k, v := range imports {
		if old, ok := pkg.Imports[k]; ok && old != v {
			return nil, "two packages in its types are called " + k
		}
		pkg.Imports[k] = v
	}
	return f, ""
}

func (s *scanner) wasmValue(fi fileInfo, e ast.Expr, imports map[string]string) (*WasmValue, string) {
	switch t := e.(type) {
	case *ast.Ellipsis:
		return nil, "it is variadic; take a slice"
	case *ast.FuncType, *ast.ChanType, *ast.InterfaceType:
		return nil, "a function, a channel or an interface has no way across"
	case *ast.Ident:
		if t.Name == "any" || t.Name == "error" {
			return nil, "a function, a channel or an interface has no way across"
		}
	case *ast.ArrayType:
		if id, ok := t.Elt.(*ast.Ident); ok && t.Len == nil {
			k, ts := KindJSON, ""
			switch id.Name {
			case "byte", "uint8":
				k, ts = KindBytes, "Uint8Array"
			case "float32":
				k, ts = KindFloat32, "Float32Array"
			case "float64":
				k, ts = KindFloat64, "Float64Array"
			case "int32", "rune":
				k, ts = KindInt32, "Int32Array"
			}
			if ts != "" {
				return &WasmValue{Go: "[]" + id.Name, TS: ts, Kind: k}, ""
			}
		}
	}
	goType, why := s.outside(fi, e, imports)
	if why != "" {
		return nil, why
	}
	ts, _ := s.tsType(fi.dir, e)
	return &WasmValue{Go: goType, TS: ts, Kind: s.basicKind(fi.dir, e, 0)}, ""
}

// basicKind follows defined types down to a basic one.
func (s *scanner) basicKind(dir string, e ast.Expr, depth int) WasmKind {
	var under ast.Expr
	switch t := e.(type) {
	case *ast.Ident:
		switch t.Name {
		case "bool":
			return KindBool
		case "string":
			return KindString
		case "float32", "float64":
			return KindFloat
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "byte", "rune":
			return KindInt
		}
		under = s.named[dir+"."+t.Name]
	case *ast.SelectorExpr:
		if x, ok := t.X.(*ast.Ident); ok {
			if x.Name == "time" && t.Sel.Name == "Duration" {
				return KindInt
			}
			dir = s.imports[dir][x.Name]
			under = s.named[dir+"."+t.Sel.Name]
		}
	}
	if under == nil || depth > 8 {
		return KindJSON
	}
	return s.basicKind(dir, under, depth+1)
}

// outside writes a type of the package the way another package has to.
func (s *scanner) outside(fi fileInfo, e ast.Expr, imports map[string]string) (string, string) {
	switch t := e.(type) {
	case *ast.ParenExpr:
		return s.outside(fi, t.X, imports)
	case *ast.StarExpr:
		in, why := s.outside(fi, t.X, imports)
		return "*" + in, why
	case *ast.ArrayType:
		in, why := s.outside(fi, t.Elt, imports)
		if t.Len == nil {
			return "[]" + in, why
		}
		lit, ok := t.Len.(*ast.BasicLit)
		if !ok {
			return "", "the length of an array is not a plain number"
		}
		return "[" + lit.Value + "]" + in, why
	case *ast.MapType:
		k, why := s.outside(fi, t.Key, imports)
		if why != "" {
			return "", why
		}
		v, why := s.outside(fi, t.Value, imports)
		return "map[" + k + "]" + v, why
	case *ast.Ident:
		if types[t.Name] {
			return t.Name, ""
		}
		if !t.IsExported() {
			return "", "the type " + t.Name + " is not exported"
		}
		return s.pkgName[fi.dir] + "." + t.Name, ""
	case *ast.SelectorExpr:
		x, ok := t.X.(*ast.Ident)
		if !ok {
			break
		}
		for _, im := range fi.file.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			name := p[strings.LastIndex(p, "/")+1:]
			if n := s.pkgName[s.imports[fi.dir][x.Name]]; n == x.Name && strings.HasSuffix(s.imports[fi.dir][x.Name], "/"+name) {
				name = n
			}
			if im.Name != nil {
				name = im.Name.Name
			}
			if name == x.Name {
				imports[name] = p
				return name + "." + t.Sel.Name, ""
			}
		}
	}
	var b strings.Builder
	_ = printer.Fprint(&b, token.NewFileSet(), e)
	return "", "the type " + b.String() + " has no way across"
}

var types = map[string]bool{"bool": true, "string": true, "byte": true, "rune": true, "float32": true, "float64": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true}

var tsReserved = map[string]bool{"default": true, "delete": true, "function": true, "in": true, "new": true, "this": true, "with": true,
	"class": true, "enum": true, "export": true, "extends": true, "super": true, "typeof": true, "void": true, "yield": true, "await": true,
	"let": true, "static": true, "try": true, "catch": true, "throw": true, "while": true, "do": true, "null": true, "true": true, "false": true,
	"instanceof": true, "finally": true, "debugger": true, "arguments": true, "eval": true}

// jsName lowers the leading capitals: Step → step, HTTPGet → httpGet, ID → id.
func jsName(s string) string {
	r := []rune(s)
	for i := range r {
		if !unicode.IsUpper(r[i]) || (i > 0 && i+1 < len(r) && unicode.IsLower(r[i+1])) {
			break
		}
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// TypeScript writes the declaration of the module.
func (p *WasmPackage) TypeScript(header string) string {
	var b strings.Builder
	b.WriteString(header + "\n\n")
	for _, o := range p.Objects {
		writeObject(&b, o)
	}
	b.WriteString("/** The exported functions of the Go package " + p.Name + ". */\nexport interface " + p.TSName() + " {\n")
	for _, f := range p.Funcs {
		writeDoc(&b, f.Doc, "  ")
		var ps []string
		for _, v := range f.Params {
			ps = append(ps, v.Name+": "+v.TS)
		}
		res := "void"
		if f.Result != nil {
			res = f.Result.TS
		}
		b.WriteString("  " + f.JS + "(" + strings.Join(ps, ", ") + "): " + res + ";\n")
	}
	b.WriteString(`}

/** Starts the module; every call answers the same instance. The page needs c.AllowWasm(). */
export default function load(source?: string | URL | Response | BufferSource): Promise<` + p.TSName() + `>;
`)
	return b.String()
}

// TSName is the interface: "sim" → "Sim".
func (p *WasmPackage) TSName() string { return strings.ToUpper(p.Name[:1]) + p.Name[1:] + "Wasm" }
