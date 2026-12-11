package fieldname

import (
	"go/token"

	"github.com/go-generalize/go-easyparser/testutil"
	tstypes "github.com/go-generalize/go-easyparser/types"
)

const base = "github.com/go-generalize/go-easyparser/testdata/fieldname/base"

func position(pos string) *token.Position {
	return testutil.ParsePositionString("testdata/fieldname/base/main.go:" + pos)
}

func entry(name, tag string, index int, pos string) tstypes.ObjectEntry {
	return tstypes.ObjectEntry{
		RawName:    name,
		RawTag:     tag,
		FieldIndex: index,
		Type:       &tstypes.String{},
		Position:   position(pos),
	}
}

func optional(e tstypes.ObjectEntry) tstypes.ObjectEntry {
	e.Optional = true

	return e
}

func object(name, pos string, entries map[string]tstypes.ObjectEntry) *tstypes.Object {
	return &tstypes.Object{
		Common: tstypes.Common{
			PkgName:  "main",
			Position: position(pos),
		},
		Name:    base + "." + name,
		Entries: entries,
	}
}

func other() *tstypes.Object {
	return object("Other", "8:6", map[string]tstypes.ObjectEntry{"X": entry("X", "", 0, "9:2")})
}

// otherEntry is the entry of the embedded struct Other, which has a JSON name and is not flattened.
func otherEntry(index int) tstypes.ObjectEntry {
	return tstypes.ObjectEntry{
		RawName:    "Other",
		RawTag:     `json:"other"`,
		FieldIndex: index,
		Type:       other(),
	}
}

// ByJSONName is the result without KeyByFieldName: Embedded.Inner and C share the key "same", and
// the last of them is kept.
var ByJSONName = map[string]tstypes.Type{
	base + ".Embedded": object("Embedded", "3:6", map[string]tstypes.ObjectEntry{
		"same":       entry("Inner", `json:"same"`, 0, "4:2"),
		"embedded_c": entry("C", `json:"embedded_c"`, 1, "5:2"),
	}),
	base + ".Other": other(),
	base + ".Struct": object("Struct", "12:6", map[string]tstypes.ObjectEntry{
		"embedded_c": entry("C", `json:"embedded_c"`, 1, "5:2"),
		"other":      otherEntry(2),
		"same":       entry("C", `json:"same"`, 3, "17:2"),
		"d":          optional(entry("D", `json:"d,omitempty"`, 4, "18:2")),
	}),
}

var embeddedByFieldName = object("Embedded", "3:6", map[string]tstypes.ObjectEntry{
	"Inner": entry("Inner", `json:"same"`, 0, "4:2"),
	"C":     entry("C", `json:"embedded_c"`, 1, "5:2"),
})

// ByFieldName is the result with KeyByFieldName: every field is kept, the ones promoted from
// Embedded under their paths, but A and B, which IgnoreOmittedJSONField does not keep.
var ByFieldName = map[string]tstypes.Type{
	base + ".Embedded": embeddedByFieldName,
	base + ".Other":    other(),
	base + ".Struct": object("Struct", "12:6", map[string]tstypes.ObjectEntry{
		"Embedded.Inner": entry("Inner", `json:"same"`, 0, "4:2"),
		"Embedded.C":     entry("C", `json:"embedded_c"`, 1, "5:2"),
		"Other":          otherEntry(2),
		"C":              entry("C", `json:"same"`, 3, "17:2"),
		"D":              optional(entry("D", `json:"d,omitempty"`, 4, "18:2")),
	}),
}

// ByFieldNameWithOmitted is the result with KeyByFieldName and IgnoreOmittedJSONField: both fields
// tagged json:"-" are kept too.
var ByFieldNameWithOmitted = map[string]tstypes.Type{
	base + ".Embedded": embeddedByFieldName,
	base + ".Other":    other(),
	base + ".Struct": object("Struct", "12:6", map[string]tstypes.ObjectEntry{
		"Embedded.Inner": entry("Inner", `json:"same"`, 0, "4:2"),
		"Embedded.C":     entry("C", `json:"embedded_c"`, 1, "5:2"),
		"Other":          otherEntry(2),
		"A":              entry("A", `json:"-"`, 3, "15:2"),
		"B":              entry("B", `json:"-"`, 4, "16:2"),
		"C":              entry("C", `json:"same"`, 5, "17:2"),
		"D":              optional(entry("D", `json:"d,omitempty"`, 6, "18:2")),
	}),
}
