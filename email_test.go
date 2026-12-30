package types_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/go-api-libs/types"
)

type wrapEmail struct {
	Email types.Email `json:"email,omitempty"`
}

type wrapPointerToEmail struct {
	Email *types.Email `json:"email,omitempty"`
}

func TestEmail(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		json string
		want string
	}{
		{"empty", `{"email":""}`, ""},
		{"fully empty", `{}`, ""},
		{"valid", `{"email":"max@example.com"}`, "max@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			t.Run("no pointer", func(t *testing.T) {
				res := &wrapEmail{}
				if err := json.Unmarshal([]byte(tc.json), res); err != nil {
					t.Fatal(err)
				}

				if res.Email != types.Email(tc.want) {
					t.Fatalf("got: %v, want: %v", res.Email, tc.want)
				}

				if tc.want != "" {
					if err := res.Email.Validate(); err != nil {
						t.Fatal(err)
					}
				}
			})

			t.Run("pointer", func(t *testing.T) {
				res := &wrapPointerToEmail{}
				if err := json.Unmarshal([]byte(tc.json), res); err != nil {
					t.Fatal(err)
				}

				if (res.Email == nil && tc.want != "") ||
					(res.Email != nil && *res.Email != types.Email(tc.want)) {
					t.Fatalf("got: %#v, want: %q", res.Email, tc.want)
				}

				if tc.want != "" {
					if err := res.Email.Validate(); err != nil {
						t.Fatal(err, res.Email == nil)
					}
				}
			})
		})
	}
}

func TestEmail_Validate(t *testing.T) {
	t.Parallel()

	// domain returns a domain of n characters, its first two labels as long as a label may be
	domain := func(n int) string {
		d := strings.Repeat(strings.Repeat("d", 63)+".", 2)
		return d + strings.Repeat("d", n-len(d)-len(".com")) + ".com"
	}

	for _, tc := range []struct {
		email string
		valid bool
	}{
		{"max@example.com", true},
		{"Max.Mustermann@Example.COM", true},
		{"max+news@mail.example.co.uk", true},
		{"!#$%&'*+-/=?^_`{|}~@example.com", true},
		{"max@xn--mller-kva.example", true},
		{"max@1and1.com", true},
		{`"max mustermann"@example.com`, true},
		{`"max@home"@example.com`, true},
		{`"a \"quote\" and a \\"@example.com`, true},
		{"max@[192.0.2.1]", true},
		{"max@[IPv6:2001:db8::1]", true},
		{"max@[ipv6:::ffff:192.0.2.1]", true},
		{strings.Repeat("m", 64) + "@example.com", true},
		{strings.Repeat("m", 64) + "@" + domain(189), true},

		{"", false},
		{"max", false},
		{"@example.com", false},
		{"max@", false},
		{"write to max@example.com", false},
		{"max@example.com, please", false},
		{"Max <max@example.com>", false},
		{"<max@example.com>", false},
		{"max@example.com\n", false},
		{"max@example.com\nbcc: moritz@example.com", false},
		{"max mustermann@example.com", false},
		{"max@home@example.com", false},
		{".max@example.com", false},
		{"max.@example.com", false},
		{"max..mustermann@example.com", false},
		{"max(home)@example.com", false},
		{"mäx@example.com", false},
		{"max@müller.example", false},
		{`"max"mustermann@example.com`, false},
		{`"max@example.com`, false},
		{`"max"mustermann"@example.com`, false},
		{"\"max\nmustermann\"@example.com", false},
		{"max@localhost", false},
		{"max@.example.com", false},
		{"max@example.com.", false},
		{"max@example..com", false},
		{"max@-example.com", false},
		{"max@example-.com", false},
		{"max@exam_ple.com", false},
		{"max@192.0.2.1", false},
		{"max@[192.0.2.256]", false},
		{"max@[192.0.2.1", false},
		{"max@[2001:db8::1]", false},
		{"max@[IPv6:192.0.2.1]", false},
		{"max@[IPv6:fe80::1%eth0]", false},
		{"max@[example.com]", false},
		{"max@" + strings.Repeat("d", 64) + ".com", false},
		{strings.Repeat("m", 65) + "@example.com", false},
		{strings.Repeat("m", 64) + "@" + domain(190), false},
	} {
		t.Run(tc.email, func(t *testing.T) {
			t.Parallel()

			err := types.Email(tc.email).Validate()
			if tc.valid && err != nil {
				t.Fatal(err)
			}

			if !tc.valid && !errors.Is(err, types.ErrInvalidEmail) {
				t.Fatalf("got: %v, want: %v", err, types.ErrInvalidEmail)
			}
		})
	}
}

func TestEmail_Errors(t *testing.T) {
	emailType := reflect.TypeFor[types.Email]()

	t.Run("invalid email", func(t *testing.T) {
		body := []byte(`{"email":"foo"}`)
		for _, out := range []any{&wrapEmail{}, &wrapPointerToEmail{}} {
			semErr := &json.SemanticError{}
			if err := json.Unmarshal(body, out); err == nil {
				t.Fatal("expected error")
			} else if !errors.As(err, &semErr) {
				t.Fatalf("wanted: %T, got: %T", semErr, err)
			} else if semErr.GoType != emailType {
				t.Fatalf("wanted: %T, got: %T", emailType, semErr.GoType)
			}
		}
	})

	t.Run("unexpected EOF", func(t *testing.T) {
		body := []byte(`{"email":"foo`)
		for _, out := range []any{&wrapEmail{}, &wrapPointerToEmail{}} {
			synErr := &jsontext.SyntacticError{}
			if err := json.Unmarshal(body, out); err == nil {
				t.Fatal("expected error")
			} else if !errors.As(err, &synErr) {
				t.Fatalf("wanted: %T, got: %T", synErr, err)
			} else if want := `unexpected EOF`; synErr.Err.Error() != want {
				t.Fatalf("wanted: %s, got: %s", want, synErr.Err)
			}
		}
	})
}
