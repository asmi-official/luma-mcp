package redact

import "testing"

func TestString(t *testing.T) {
	cases := map[string]string{
		"Authorization: Bearer eyJhbGciOi.abc-123":    "Authorization: Bearer [redacted]",
		`{"password":"rahasia","user":"budi"}`:        `{"password":"[redacted]","user":"budi"}`,
		"api_key=abc123&x=1":                          "api_key=[redacted]&x=1",
		"hubungi budi.s@contoh.co.id segera":          "hubungi [email] segera",
		"NIK 3201234567890001 telp +62 812-3456-7890": "NIK [number] telp [number]",
		"error ORD-001 stok tidak mencukupi":          "error ORD-001 stok tidak mencukupi",
	}
	for in, want := range cases {
		if got := String(in); got != want {
			t.Errorf("String(%q) = %q, want %q", in, got, want)
		}
	}
}
