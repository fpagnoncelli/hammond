package controllers

import "testing"

func TestOIDCStateRoundTrip(t *testing.T) {
	in := oidcState{State: "s1", Nonce: "n1", Verifier: "v1", RedirectURL: "https://h.example/api/auth/oidc/callback"}
	out, err := parseOIDCState(signOIDCState(in))
	if err != nil || out != in {
		t.Fatalf("round trip: %+v, %v", out, err)
	}
}

func TestOIDCStateRejectsTampering(t *testing.T) {
	signed := signOIDCState(oidcState{State: "s1", Nonce: "n1", Verifier: "v1", RedirectURL: "x"})
	for _, bad := range []string{
		"S1" + signed[2:],            // changed state
		signed[:len(signed)-1] + "0", // changed signature
		"a.b.c",
		"",
	} {
		if _, err := parseOIDCState(bad); err == nil {
			t.Errorf("accepted tampered value %q", bad)
		}
	}
}
