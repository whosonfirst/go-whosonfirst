package iterate

import (
	"net/url"
	"testing"
)

func TestScrubURI(t *testing.T) {

	has_token := []string{
		"example://?access_token=1234",
	}

	for _, uri := range has_token {

		new_uri, err := ScrubURI(uri)

		if err != nil {
			t.Fatalf("Failed to scrub '%s', %v", uri, err)
		}

		u, err := url.Parse(new_uri)

		if err != nil {
			t.Fatalf("Failed to parse new URI '%s' (derived from '%s'), %v", new_uri, uri, err)
		}

		q := u.Query()

		if q.Get("access_token") != "..." {
			t.Fatalf("Invalid access_token query parameter: %s", q.Get("access_token"))
		}
	}
}

func TestScrubURIOtherSecrets(t *testing.T) {

	new_uri, err := ScrubURI("example://user:hunter2@host/path?Token=abc&secret=xyz&keep=me")

	if err != nil {
		t.Fatalf("Failed to scrub URI, %v", err)
	}

	u, err := url.Parse(new_uri)

	if err != nil {
		t.Fatalf("Failed to parse '%s', %v", new_uri, err)
	}

	if pswd, _ := u.User.Password(); pswd != "..." {
		t.Fatalf("Password not scrubbed: %s", new_uri)
	}

	q := u.Query()

	if q.Get("Token") != "..." || q.Get("secret") != "..." {
		t.Fatalf("Secrets not scrubbed: %s", new_uri)
	}

	if q.Get("keep") != "me" {
		t.Fatalf("Unexpected change to non-sensitive parameter: %s", new_uri)
	}
}
