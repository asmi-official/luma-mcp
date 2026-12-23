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

func TestSignedContextDecidesForUsers(t *testing.T) {
	headers := http.Header{"X-App-Env": {"dev"}, "X-Owner-Id": {"11111111-1111-1111-1111-111111111111"}}
	signed := &Signed{OwnerID: "c43d53c4-20e5-422e-8556-87dbe7609d12", Env: EnvProd, Email: "owner@toko.id"}

	rc := RequestContext{Audience: User, Headers: headers, Strict: true, Signed: signed}
	if env, err := rc.EnvFor(""); err != nil || env != EnvProd {
		t.Errorf("signed env = %s %v", env, err)
	}
	if rc.OwnerID() != signed.OwnerID || rc.AppEnv() != "prod" {
		t.Errorf("signed owner %q, app env %q: the plain headers must not win", rc.OwnerID(), rc.AppEnv())
	}

	// strict without a token: the plain headers are not trusted
	rc = RequestContext{Audience: User, Headers: headers, Strict: true}
	if _, err := rc.EnvFor(""); err == nil {
		t.Error("strict user without X-Luma-Context got an env")
	}
	if rc.OwnerID() != "" {
		t.Errorf("strict user without X-Luma-Context got owner %q", rc.OwnerID())
	}

	// not strict (no LUMA_CONTEXT_SECRET): the headers, as before
	rc = RequestContext{Audience: User, Headers: headers}
	if env, _ := rc.EnvFor(""); env != EnvDev || rc.OwnerID() != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("header mode: %s %q", env, rc.OwnerID())
	}
}
