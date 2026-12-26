package multipart

import (
	"mock-my-mta/storage/matcher"
	"net/mail"
	"strings"
	"testing"
)

const simpleEmailMatcher = `From: sender@example.com
To: to1@example.com, to2@example.com
Cc: cc1@example.com, cc2@example.com
Subject: This is the subject of the email
Date: Sat, 03 Nov 1979 00:00:00 +0000
Message-ID: <1234567890@mock-my-mta>
Content-Type: text/plain

Hello, this is a simple email.
`

func TestMatch(t *testing.T) {
	// read the email
	email, err := mail.ReadMessage(strings.NewReader(simpleEmailMatcher))
	if err != nil {
		t.Fatal(err)
	}
	// parse the email
	multipart, err := New(email)
	if err != nil {
		t.Fatal(err)
	}

	// Plain text queries search the body, subject, from and recipients, ignoring case.
	matching := []string{
		"mailbox:to1@example.com",
		"mailbox:TO1@EXAMPLE.COM",
		"mailbox:cc1@example.com",
		"\"simple email\"",
		"\"SIMPLE EMAIL\"",
		"Hello",
		"\"subject of\"",
		"sender@example",
		"to1@example",
		"before:1979-11-04",
		"after:1979-11-02",
		"from:sender@example.com",
		"newer_than:438000h",
		"older_than:1h",
		"subject:subject",
		"subject:SUBJECT",
		"subject:\"of the email\"",
		"subject:\"OF THE EMAIL\"",
	}
	notMatching := []string{
		"mailbox:sender@example.com",
		"mailbox:unknown@example.com",
		"has:attachment",
		"zzz_nonexistent_text",
		"before:1979-11-02",
		"after:1979-11-04",
		"from:unknown@example.com",
		"newer_than:1h",
		"older_than:438000h",
		"subject:unknown",
		"subject:\"oof the email\"",
	}

	check := func(queries []string, expected bool) {
		for _, query := range queries {
			t.Run(query, func(t *testing.T) {
				if actual := multipart.match(mustParseQuery(t, query)); actual != expected {
					t.Errorf("expected %v, got %v", expected, actual)
				}
			})
		}
	}
	check(matching, true)
	check(notMatching, false)
}

func TestMatchAll(t *testing.T) {
	// read the email
	email, err := mail.ReadMessage(strings.NewReader(simpleEmailMatcher))
	if err != nil {
		t.Fatal(err)
	}
	// parse the email
	multipart, err := New(email)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		input         []interface{}
		expectedValue bool
	}{
		{"match-all", []interface{}{
			mustParseQuery(t, "mailbox:to1@example.com"),
			mustParseQuery(t, "from: sender@example.com"),
		}, true},
		{"match-one-first", []interface{}{
			mustParseQuery(t, "mailbox:to1@example.com"),
			mustParseQuery(t, "from:unknown@example.com"),
		}, false},
		{"match-one-second", []interface{}{
			mustParseQuery(t, "mailbox:unknown@example.com"),
			mustParseQuery(t, "from:sender@example.com"),
		}, false},
		{"match-none", []interface{}{
			mustParseQuery(t, "mailbox:unknown@example.com"),
			mustParseQuery(t, "from:unknown@example.com"),
		}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Logf("Running test %s", test.name)
			actual := multipart.MatchAll(test.input)
			if actual != test.expectedValue {
				t.Errorf("expected %v, got %v", test.expectedValue, actual)
			}
		})
	}

}

func mustParseQuery(t *testing.T, query string) interface{} {
	matchers, err := matcher.ParseQuery(query)
	if err != nil {
		t.Fatalf("Error parsing query: %v", err)
	}
	if len(matchers) != 1 {
		t.Fatalf("Expected 1 matcher, got %v", len(matchers))
	}
	return matchers[0]
}
