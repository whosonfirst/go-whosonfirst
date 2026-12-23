package webfinger

import (
	"fmt"
	"net/mail"
	"strings"
)

// AccountScheme is the URI scheme prefix of WebFinger "acct:" URIs.
const AccountScheme string = "acct:"

// DeriveWhosOnFirstURIFromResource derives a Who's On First URI string (to be parsed by the
// `whosonfirst/go-whosonfirst/v5/uri` package) from 'resource', which must be an "acct:" URI containing an email-style
// address. It returns the local part of the address, without checking that it is a valid Who's On First URI.
func DeriveWhosOnFirstURIFromResource(resource string) (string, error) {

	if !strings.HasPrefix(resource, AccountScheme) {
		return "", fmt.Errorf("URI is missing account scheme")
	}

	str_addr := strings.Replace(resource, AccountScheme, "", 1)

	addr, err := mail.ParseAddress(str_addr)

	if err != nil {
		return "", fmt.Errorf("Failed to parse address, %w", err)
	}

	parts := strings.Split(addr.Address, "@")

	return parts[0], nil
}
