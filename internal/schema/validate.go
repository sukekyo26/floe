package schema

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"floe/internal/doc"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// Validate checks the values of d against c, the keys floe reads itself (doc.Shared) left out: each leaf of the
// library's ValidationError in its words, at the line and column of its instancePath in d.Root. The
// mistakes are returned Sorted, so that their order does not follow the library's map order.
func (c *Compiled) Validate(d *doc.Data) error {
	values := maps.Clone(d.Values)
	for _, key := range doc.Shared {
		delete(values, key)
	}
	return c.leafMistakes(values, d.File, func(e *jsonschema.ValidationError) *usererr.Error {
		at := placeOf(d, e)
		return usererr.LibraryAt(d.File, at.Line, at.Column, words(e))
	})
}

// ValidateAt checks v against c: each leaf of the library's ValidationError in its words, at the JSON pointer of
// its instancePath in v, with no file, for the caller to place (yamlpos.Place). Sorted, as Validate.
// LIMIT: jsonschema v6.0.3 shares the slice of InstanceLocation with later checks (upstream #276, #269), which
// can make the pointer of a propertyNames mistake wrong; no schema checked by it uses propertyNames. Place it
// as placeOfName does if one comes to.
func (c *Compiled) ValidateAt(v any) error {
	return c.leafMistakes(v, "a value", func(e *jsonschema.ValidationError) *usererr.Error {
		return usererr.LibraryIn("", Pointer(instancePath(e)), words(e))
	})
}

// Pointer returns the JSON pointer of the keys and indexes at, from a value's root, as floe writes one ("#/a/0"): each
// step with ~ and / escaped alone, which yamlpos reads back.
func Pointer(at []string) string {
	steps := make([]string, len(at))
	for i, step := range at {
		steps[i] = escape(step)
	}
	return strings.Join(append([]string{"#"}, steps...), "/")
}

// leafMistakes checks v against c and makes each leaf of the library's ValidationError a usererr.Error with mistake,
// Sorted, so that their order does not follow the library's map order. what names v in floe's failure.
func (c *Compiled) leafMistakes(v any, what string, mistake func(*jsonschema.ValidationError) *usererr.Error) error {
	err := c.Root.Validate(v)
	if err == nil {
		return nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return fmt.Errorf("schema: validate %s: %w", what, err)
	}
	var found usererr.List
	// A data file's anyOf and oneOf hold whole schemas of the author's: the mistakes of the ones it does not take would
	// read as all to mend
	leaves(ve, false, func(e *jsonschema.ValidationError) { found = append(found, mistake(e)) })
	return found.Sorted().Err()
}

// words is the leaf e in the library's words, the names it lists in order: it lists them in the order of a map.
func words(e *jsonschema.ValidationError) string {
	if names, ok := e.ErrorKind.(*kind.AdditionalProperties); ok {
		slices.Sort(names.Properties)
	}
	return e.ErrorKind.LocalizedString(english)
}

// placeOf returns where the mistake e is written in d: the value at its instancePath, or for a property
// name, as placeOfName finds it; the file alone, with no line, where yamlpos.Locate gives none.
func placeOf(d *doc.Data, e *jsonschema.ValidationError) yamlpos.Pos {
	if pn, ok := e.ErrorKind.(*kind.PropertyNames); ok && d.Root != nil {
		return placeOfName(d.Root, len(e.InstanceLocation), pn.Property)
	}
	return d.PosOf(instancePath(e))
}

// instancePath is the path of what e is about: its InstanceLocation, and for additionalProperties naming one key, that
// key, the one kind that names a key written there as the mistake (required and dependentRequired name keys the object
// lacks: the object is what to mend).
func instancePath(e *jsonschema.ValidationError) []string {
	if ap, ok := e.ErrorKind.(*kind.AdditionalProperties); ok && len(ap.Properties) == 1 {
		return append(slices.Clone(e.InstanceLocation), ap.Properties[0])
	}
	return e.InstanceLocation
}

// placeOfName returns where a property name the schema refuses is: the key name of the one object at depth
// in root that has it, or the file alone (yamlpos.Locate of root) when there are none or more. The keys every data
// file shares are not values the schema checks.
// LIMIT: jsonschema v6.0.3 shares the slice of InstanceLocation with later checks, which change what it holds
// (upstream #276, #269): only its length is right. Go back to the library's place once it is fixed; the
// mistakes told at the file alone then move, and the golden files change.
func placeOfName(root *yamlpos.Node, depth int, name string) yamlpos.Pos {
	var found []yamlpos.Pair
	var walk func(n *yamlpos.Node, depth int, top bool)
	walk = func(n *yamlpos.Node, depth int, top bool) {
		switch n.Kind {
		case yamlpos.Mapping:
			for _, v := range n.Pairs {
				key := v.Name()
				switch {
				case top && slices.Contains(doc.Shared, key):
				case depth == 0 && key == name:
					found = append(found, v)
				case depth > 0:
					walk(v.Value, depth-1, false)
				}
			}
		case yamlpos.Sequence:
			if depth > 0 {
				for _, v := range n.Items {
					walk(v, depth-1, false)
				}
			}
		case yamlpos.Scalar:
		}
	}
	walk(root, depth, true)
	if len(found) == 1 {
		return yamlpos.Of(found[0].Key)
	}
	pos, _ := yamlpos.Locate(root, nil)
	return pos
}
