package diagram

// WidthOfLabel is how wide a label of the English text s is, bold if strong, as a Venn diagram measures one placed by
// its area.
func WidthOfLabel(s string, strong bool) float64 { return labelWidth(Text{"en": s}, strong) }

// Tries is tries, for the random cases of the package's external tests.
func Tries(n int) int { return tries(n) }
