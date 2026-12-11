package fieldname

import (
	"github.com/go-generalize/go-easyparser/testutil"
	tstypes "github.com/go-generalize/go-easyparser/types"
)

const base = "github.com/go-generalize/go-easyparser/testdata/fieldname/base"

func entry(name, tag string, index int, pos string) tstypes.ObjectEntry {
	return tstypes.ObjectEntry{
		RawName:    name,
		RawTag:     tag,
		FieldIndex: index,
		Type:       &tstypes.String{},
		Position:   testutil.ParsePositionString("testdata/fieldname/base/main.go:" + pos),
	}
}

func types(entries map[string]tstypes.ObjectEntry) map[string]tstypes.Type {
	return map[string]tstypes.Type{
		base + ".Embedded": &tstypes.Object{
			Common: tstypes.Common{
				PkgName:  "main",
				Position: testutil.ParsePositionString("testdata/fieldname/base/main.go:3:6"),
			},
			Name:    base + ".Embedded",
			Entries: map[string]tstypes.ObjectEntry{"same": entry("Inner", `json:"same"`, 0, "4:2")},
		},
		base + ".Struct": &tstypes.Object{
			Common: tstypes.Common{
				PkgName:  "main",
				Position: testutil.ParsePositionString("testdata/fieldname/base/main.go:7:6"),
			},
			Name:    base + ".Struct",
			Entries: entries,
		},
	}
}

func optional(e tstypes.ObjectEntry) tstypes.ObjectEntry {
	e.Optional = true

	return e
}

// ByJSONName is the result without KeyByFieldName: Inner and C share the key "same", and the last
// of them is kept.
var ByJSONName = types(map[string]tstypes.ObjectEntry{
	"same": entry("C", `json:"same"`, 1, "11:2"),
	"d":    optional(entry("D", `json:"d,omitempty"`, 2, "12:2")),
})

// ByFieldName is the result with KeyByFieldName: every field is kept, but A and B, which
// IgnoreOmittedJSONField does not keep.
var ByFieldName = byFieldName(map[string]tstypes.ObjectEntry{
	"Inner": entry("Inner", `json:"same"`, 0, "4:2"),
	"C":     entry("C", `json:"same"`, 1, "11:2"),
	"D":     optional(entry("D", `json:"d,omitempty"`, 2, "12:2")),
})

// ByFieldNameWithOmitted is the result with KeyByFieldName and IgnoreOmittedJSONField: both fields
// tagged json:"-" are kept.
var ByFieldNameWithOmitted = byFieldName(map[string]tstypes.ObjectEntry{
	"Inner": entry("Inner", `json:"same"`, 0, "4:2"),
	"A":     entry("A", `json:"-"`, 1, "9:2"),
	"B":     entry("B", `json:"-"`, 2, "10:2"),
	"C":     entry("C", `json:"same"`, 3, "11:2"),
	"D":     optional(entry("D", `json:"d,omitempty"`, 4, "12:2")),
})

func byFieldName(entries map[string]tstypes.ObjectEntry) map[string]tstypes.Type {
	t := types(entries)
	t[base+".Embedded"].(*tstypes.Object).Entries = map[string]tstypes.ObjectEntry{
		"Inner": entry("Inner", `json:"same"`, 0, "4:2"),
	}

	return t
}
