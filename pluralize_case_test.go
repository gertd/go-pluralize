package pluralize

import "testing"

func TestUnicodeInflectionCase(t *testing.T) {
	client := NewClient()
	client.AddIrregularRule("échine", "échines")
	client.AddIrregularRule("élite", "groupes")
	client.AddIrregularRule("cadre", "équipes")
	client.AddIrregularRule("ǆak", "ǆaci")

	tests := []struct {
		name    string
		inflect func(string) string
		input   string
		want    string
	}{
		{"plural Unicode title", client.Plural, "Échine", "Échines"},
		{"singular Unicode title", client.Singular, "Échines", "Échine"},
		{"Unicode title to ASCII", client.Plural, "Élite", "Groupes"},
		{"ASCII title to Unicode", client.Plural, "Cadre", "Équipes"},
		{"distinct titlecase letter", client.Plural, "ǅak", "ǅaci"},
		{"distinct uppercase letter", client.Plural, "ǄAK", "ǄACI"},
		{"uppercase", client.Plural, "ÉCHINE", "ÉCHINES"},
		{"lowercase", client.Plural, "échine", "échines"},
		{"mixed case starting lowercase", client.Plural, "éChine", "échines"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.inflect(test.input); got != test.want {
				t.Errorf("inflect(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}
