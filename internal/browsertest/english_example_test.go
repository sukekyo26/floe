package browsertest_test

import (
	"floe/internal/i18n"
	"floe/internal/kit"
)

// englishExample is the English example of x, a template or part, nil for none.
func englishExample(x interface {
	ExampleIn(lang i18n.Lang) (kit.Example, bool)
},
) []byte {
	e, _ := x.ExampleIn(i18n.English)
	return e.Source
}
