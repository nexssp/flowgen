package generator

import "testing"

func TestSnakeCase(t *testing.T) {
	for input, want := range map[string]string{
		"FindUser":   "find_user",
		"HTTPServer": "http_server",
		"ID":         "id",
		"Save2FA":    "save2_fa",
	} {
		got, err := SnakeCase(input)
		if err != nil || got != want {
			t.Errorf("SnakeCase(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
}

func TestValidateNamespace(t *testing.T) {
	for _, value := range []string{"catalog", "http_api", "nflow2"} {
		if err := ValidateNamespace(value); err != nil {
			t.Errorf("ValidateNamespace(%q) = %v", value, err)
		}
	}
	for _, value := range []string{"", "Catalog", "two.parts", "bad-name", "2catalog", "bad__name", "trailing_"} {
		if err := ValidateNamespace(value); err == nil {
			t.Errorf("ValidateNamespace(%q) unexpectedly succeeded", value)
		}
	}
}
