package persona

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReadCast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    string
		want    *Cast
		wantErr string
	}{
		{
			name: "two personas, the name defaulting to the login",
			data: `{"personas": [{"login": "cadet", "name": "Cadet Example", "email": "cadet@example.com", "roles": ["Cadet"]}, {"login": "navigator"}]}`,
			want: &Cast{Personas: []Persona{
				{Login: "cadet", Name: "Cadet Example", Email: "cadet@example.com", Roles: []string{"Cadet"}},
				{Login: "navigator", Name: "navigator"},
			}},
		},
		{name: "no persona", data: `{"personas": []}`, wantErr: "the cast names no persona"},
		{name: "a login with a space", data: `{"personas": [{"login": "cadet one"}]}`, wantErr: `the login "cadet one" is not lowercase letters`},
		{name: "a capitalized login", data: `{"personas": [{"login": "Cadet"}]}`, wantErr: `the login "Cadet" is not`},
		{name: "a login twice", data: `{"personas": [{"login": "cadet"}, {"login": "cadet"}]}`, wantErr: `the login "cadet" names two personas`},
		{name: "an unknown field", data: `{"personas": [{"login": "cadet", "password": "x"}]}`, wantErr: "unknown field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadCast([]byte(tt.data))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ReadCast() error = %v, want %q", err, tt.wantErr)
				}

				return
			}
			if err != nil {
				t.Fatalf("ReadCast() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ReadCast() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
