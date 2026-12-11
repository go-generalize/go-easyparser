package easyparser

import (
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"

	alias "github.com/go-generalize/go-easyparser/testdata/alias"
	"github.com/go-generalize/go-easyparser/testdata/conflict"
	"github.com/go-generalize/go-easyparser/testdata/fieldname"
	"github.com/go-generalize/go-easyparser/testdata/recursive"
	"github.com/go-generalize/go-easyparser/testdata/replace"
	"github.com/go-generalize/go-easyparser/testdata/success"
	tstypes "github.com/go-generalize/go-easyparser/types"
	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/packages"
)

func parse(t *testing.T, dir string) []*packages.Package {
	t.Helper()

	parser, err := NewParser(dir, All)

	if err != nil {
		t.Fatalf("failed to initialize parser: %+v", err)
	}

	return parser.pkgs
}

func TestParser_Parse(t *testing.T) {
	base := "github.com/go-generalize/go-easyparser/testdata/success"

	type fields struct {
		pkgs        []*packages.Package
		types       map[string]tstypes.Type
		consts      map[string][]constCandidate
		basePackage string
		Filter      func(opt *FilterOpt) bool
		Replacer    func(t types.Type) tstypes.Type

		IgnoreOmittedJSONField bool
		KeyByFieldName         bool
	}
	tests := []struct {
		name    string
		fields  fields
		wantRes map[string]tstypes.Type
		wantErr bool
	}{
		{
			name: "success",
			fields: fields{
				pkgs: parse(t, "./testdata/success/base"),
				Filter: func(opt *FilterOpt) bool {
					if !Default(opt) {
						return false
					}

					return opt.Name != "Unexported"
				},
				basePackage: base,
			},
			wantRes: success.NormalType,
			wantErr: false,
		},
		{
			name: "all exported",
			fields: fields{
				pkgs:        parse(t, "./testdata/success/base"),
				basePackage: base,
				Filter:      All,
			},
			wantRes: success.AllExportedType,
			wantErr: false,
		},
		{
			name: "recursive",
			fields: fields{
				pkgs:        parse(t, "./testdata/recursive/base"),
				basePackage: base,
				Filter:      All,
			},
			wantRes: recursive.Type,
			wantErr: false,
		},
		{
			name: "conflicting",
			fields: fields{
				pkgs:        parse(t, "./testdata/conflict/base"),
				basePackage: base,
				Filter:      All,
			},
			wantRes: conflict.Type,
			wantErr: false,
		},
		{
			name: "unsupported_map_key",
			fields: fields{
				pkgs: parse(t, "./testdata/unsupported_map_key"),
			},
			wantErr: true,
		},
		{
			name: "replace",
			fields: fields{
				pkgs:   parse(t, "./testdata/replace/base"),
				Filter: All,
				Replacer: func(t types.Type) tstypes.Type {
					named, ok := t.(*types.Named)
					if !ok {
						return nil
					}

					if named.String() == "github.com/go-generalize/go-easyparser/testdata/replace/base.A" {
						return &tstypes.Number{}
					}

					return nil
				},
			},
			wantRes: replace.Type,
			wantErr: false,
		},
		{
			name: "alias",
			fields: fields{
				pkgs:   parse(t, "./testdata/alias/base"),
				Filter: All,
			},
			wantRes: alias.Type,
			wantErr: false,
		},
		{
			name: "keyed by JSON name",
			fields: fields{
				pkgs:   parse(t, "./testdata/fieldname/base"),
				Filter: All,
			},
			wantRes: fieldname.ByJSONName,
		},
		{
			name: "keyed by field name",
			fields: fields{
				pkgs:           parse(t, "./testdata/fieldname/base"),
				Filter:         All,
				KeyByFieldName: true,
			},
			wantRes: fieldname.ByFieldName,
		},
		{
			name: "keyed by field name with omitted JSON fields",
			fields: fields{
				pkgs:                   parse(t, "./testdata/fieldname/base"),
				Filter:                 All,
				IgnoreOmittedJSONField: true,
				KeyByFieldName:         true,
			},
			wantRes: fieldname.ByFieldNameWithOmitted,
		},
	}

	wd, err := os.Getwd()

	if err != nil {
		t.Fatal(err)
	}
	posTransformer := func(p token.Position) string {
		p.Filename = strings.TrimPrefix(p.Filename, wd+"/")

		return p.String()
	}
	posPtrTransformer := func(p *token.Position) *string {
		if p == nil {
			return nil
		}

		s := posTransformer(*p)
		return &s
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Parser{
				pkgs:        tt.fields.pkgs,
				types:       tt.fields.types,
				consts:      tt.fields.consts,
				basePackage: tt.fields.basePackage,
				Filter:      tt.fields.Filter,
				Replacer:    tt.fields.Replacer,

				IgnoreOmittedJSONField: tt.fields.IgnoreOmittedJSONField,
				KeyByFieldName:         tt.fields.KeyByFieldName,
			}
			gotRes, err := p.Parse()
			if (err != nil) != tt.wantErr {
				t.Errorf("Parser.Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				t.Logf("Parser.Parse() returned expected error = %v", err)
			}

			if diff := cmp.Diff(
				tt.wantRes,
				gotRes,
				cmp.Transformer("tokenPosition", posTransformer),
				cmp.Transformer("tokenPositionPointer", posPtrTransformer),
			); diff != "" {
				t.Errorf("Parser.Parse() differed: %s", diff)
			}
		})
	}
}

func TestParser_KeyByFieldNameWithReplacedObject(t *testing.T) {
	p := &Parser{
		pkgs:   parse(t, "./testdata/fieldname/replaced"),
		Filter: All,
		Replacer: func(t types.Type) tstypes.Type {
			named, ok := t.(*types.Named)
			if !ok || named.Obj().Name() != "Meta" {
				return nil
			}

			// Two entries with the same Go name, as from two structs embedded in Meta.
			const id = "ID"

			return &tstypes.Object{
				Entries: map[string]tstypes.ObjectEntry{
					"left_id":  {RawName: id, Type: &tstypes.String{}},
					"right_id": {RawName: id, Type: &tstypes.String{}, FieldIndex: 1},
				},
			}
		},
		KeyByFieldName: true,
	}

	res, err := p.Parse()
	if err != nil {
		t.Fatal(err)
	}

	obj, ok := res["github.com/go-generalize/go-easyparser/testdata/fieldname/replaced.Struct"].(*tstypes.Object)
	if !ok {
		t.Fatalf("Struct is not an Object: %v", res)
	}

	_, left := obj.Entries["Meta.left_id"]
	_, right := obj.Entries["Meta.right_id"]
	if !left || !right || len(obj.Entries) != 2 {
		t.Errorf("entries = %v, want Meta.left_id and Meta.right_id", obj.Entries)
	}
}
