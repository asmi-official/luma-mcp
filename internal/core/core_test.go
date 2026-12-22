package core

import (
	"net/http"
	"testing"
)

func TestEnvFor(t *testing.T) {
	h := func(env string) http.Header {
		hdr := http.Header{}
		if env != "" {
			hdr.Set("X-App-Env", env)
		}
		return hdr
	}
	cases := []struct {
		name      string
		rc        RequestContext
		requested string
		want      Env
		wantErr   bool
	}{
		{"user stdio uses default", RequestContext{Audience: User, DefaultEnv: EnvProd}, "", EnvProd, false},
		{"user header wins over requested", RequestContext{Audience: User, Headers: h("UAT")}, "dev", EnvUAT, false},
		{"user without header refused", RequestContext{Audience: User, Headers: h("")}, "", "", true},
		{"user bad header refused", RequestContext{Audience: User, Headers: h("staging")}, "", "", true},
		{"developer requested", RequestContext{Audience: Developer, Headers: h("prod"), DefaultEnv: EnvDev}, "uat", EnvUAT, false},
		{"developer header", RequestContext{Audience: Developer, Headers: h("prod"), DefaultEnv: EnvDev}, "", EnvProd, false},
		{"developer default", RequestContext{Audience: Developer, DefaultEnv: EnvDev}, "", EnvDev, false},
		{"developer bad env", RequestContext{Audience: Developer, DefaultEnv: EnvDev}, "staging", "", true},
	}
	for _, c := range cases {
		got, err := c.rc.EnvFor(c.requested)
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("%s: got %q, %v; want %q, err=%v", c.name, got, err, c.want, c.wantErr)
		}
	}
}
