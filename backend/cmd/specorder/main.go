// Command specorder rewrites swag's swagger.json so every schema lists its
// properties in Go struct field order instead of alphabetically.
//
// swag stores properties in a Go map, so its output is always sorted by name
// (LoginRequest shows password before username). This reads the struct
// declarations under the given source directory and re-emits the spec with
// each definition's properties in declaration order. Run it right after swag,
// from backend/. Full regeneration:
//
//	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --quiet -g cmd/server/main.go -o internal/docs --outputTypes json --overridesFile .swaggo --parseInternal --parseDependencyLevel 1 --useStructName
//	go run ./cmd/specorder internal/docs/swagger.json ./internal
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: specorder <swagger.json> <source dir>")
	}
	specPath, srcDir := os.Args[1], os.Args[2]

	order, err := structFieldOrder(srcDir)
	if err != nil {
		log.Fatalf("specorder: read structs: %v", err)
	}
	raw, err := os.ReadFile(specPath)
	if err != nil {
		log.Fatalf("specorder: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		log.Fatalf("specorder: parse %s: %v", specPath, err)
	}

	var buf bytes.Buffer
	if err := encode(&buf, spec, nil, order, 0); err != nil {
		log.Fatalf("specorder: %v", err)
	}
	buf.WriteByte('\n')
	if err := os.WriteFile(specPath, buf.Bytes(), 0o644); err != nil {
		log.Fatalf("specorder: %v", err)
	}
}

// structFieldOrder maps each struct name to its JSON field names in
// declaration order. Names match swag's --useStructName definitions.
func structFieldOrder(dir string) (map[string][]string, error) {
	order := map[string][]string{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			var names []string
			for _, f := range st.Fields.List {
				for _, name := range jsonNames(f) {
					names = append(names, name)
				}
			}
			order[ts.Name.Name] = names
			return true
		})
		return nil
	})
	return order, err
}

// jsonNames returns the JSON keys a struct field produces, honouring the json tag.
func jsonNames(f *ast.Field) []string {
	tagName := ""
	if f.Tag != nil {
		if tag, err := strconv.Unquote(f.Tag.Value); err == nil {
			tagName, _, _ = strings.Cut(reflect.StructTag(tag).Get("json"), ",")
		}
	}
	if tagName == "-" {
		return nil
	}
	if tagName != "" {
		return []string{tagName}
	}
	var names []string
	for _, n := range f.Names {
		if n.IsExported() {
			names = append(names, n.Name)
		}
	}
	return names
}

// encode writes v as indented JSON. Object keys are sorted, except the
// properties of a definition, which follow the Go struct's field order.
func encode(buf *bytes.Buffer, v any, path []string, order map[string][]string, depth int) error {
	obj, ok := v.(map[string]any)
	if !ok {
		if arr, isArr := v.([]any); isArr && len(arr) > 0 {
			buf.WriteString("[\n")
			for i, item := range arr {
				indent(buf, depth+1)
				if err := encode(buf, item, append(path, "[]"), order, depth+1); err != nil {
					return err
				}
				if i < len(arr)-1 {
					buf.WriteByte(',')
				}
				buf.WriteByte('\n')
			}
			indent(buf, depth)
			buf.WriteByte(']')
			return nil
		}
		b, err := json.Marshal(v)
		buf.Write(b)
		return err
	}
	if len(obj) == 0 {
		buf.WriteString("{}")
		return nil
	}

	keys := sortedKeys(obj)
	// path is ["definitions", "<Name>", "properties"] for a definition's fields.
	if len(path) == 3 && path[0] == "definitions" && path[2] == "properties" {
		base, _, _ := strings.Cut(path[1], "-") // "SuccessResponse-Foo" -> "SuccessResponse"
		keys = inStructOrder(keys, order[base])
	}

	buf.WriteString("{\n")
	for i, k := range keys {
		indent(buf, depth+1)
		name, _ := json.Marshal(k)
		buf.Write(name)
		buf.WriteString(": ")
		if err := encode(buf, obj[k], append(path, k), order, depth+1); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		if i < len(keys)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	indent(buf, depth)
	buf.WriteByte('}')
	return nil
}

// inStructOrder puts keys in struct order; any key the struct doesn't name
// (there shouldn't be any) goes last, alphabetically.
func inStructOrder(keys, fields []string) []string {
	rank := map[string]int{}
	for i, f := range fields {
		rank[f] = i
	}
	sort.SliceStable(keys, func(i, j int) bool {
		ri, iok := rank[keys[i]]
		rj, jok := rank[keys[j]]
		switch {
		case iok && jok:
			return ri < rj
		case iok != jok:
			return iok
		default:
			return keys[i] < keys[j]
		}
	})
	return keys
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func indent(buf *bytes.Buffer, depth int) {
	buf.WriteString(strings.Repeat("    ", depth))
}
