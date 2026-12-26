package multipart

import (
	"net/mail"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var simpleEmail = `From: from@example.com
To: to1@example.com
Subject: Test email

This is the body of the email.`

var messageSimpleAttachment = `From: from@example.com
To: to1@example.com, to2@example.com
Subject: Test email
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="boundary"

--boundary
Content-Type: text/plain
Content-Disposition: attachment; filename="file.txt"

This is the attachment.

--boundary
Content-Type: text/plain

This is the body of the email.


--boundary--
`

var messagePlainHTML = `From: from@example.com
To: to1@example.com, to2@example.com
Subject: Test email
MIME-Version: 1.0
Content-Type: multipart/alternative; boundary="boundary"

--boundary
Content-Type: text/plain

This is the body of the email.

--boundary
Content-Type: text/html

<html>
<body>
<p>This is the body of the email.</p>
</body>
</html>

--boundary--`

var messagePlainHTMLAttachment = `From: from@example.com
To: to1@example.com, to2@example.com
Subject: Test email
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="boundary"

--boundary
Content-Type: multipart/alternative; boundary="boundary2"

--boundary2
Content-Type: text/plain

This is the body of the email.

--boundary2
Content-Type: text/html

<html>
<body>
<p>This is the body of the email.</p>
</body>
</html>

--boundary2--
--boundary
Content-Type: text/plain
Content-Disposition: attachment; filename="file.txt"

This is the attachment of a an email with plain and html body.

--boundary
Content-Type: text/plain
Content-Disposition: attachment; filename="file2.txt"

This is another attachment of a an email with plain and html body.

--boundary--`

func TestParseMultipartEmail(t *testing.T) {
	// create a new email
	messages := map[string]string{
		"simpleEmail":         simpleEmail,
		"simpleAttachment":    messageSimpleAttachment,
		"plainHTML":           messagePlainHTML,
		"plainHTMLAttachment": messagePlainHTMLAttachment,
	}
	for name, message := range messages {
		t.Logf("Parsing email: %v", name)
		// read the email
		email, err := mail.ReadMessage(strings.NewReader(message))
		if err != nil {
			t.Fatal(err)
		}
		// parse the email
		multipart, err := New(email)
		if err != nil {
			t.Fatal(err)
		}
		// print the email
		t.Logf("Printing email:\n%v", multipart)
	}
}

func TestParseMultipartEmailHasAttachments(t *testing.T) {
	// create a new email
	messages := map[string]string{
		"simpleAttachment":    messageSimpleAttachment,
		"plainHTMLAttachment": messagePlainHTMLAttachment,
	}
	for name, message := range messages {
		t.Logf("Parsing email: %v", name)
		// read the email
		email, err := mail.ReadMessage(strings.NewReader(message))
		if err != nil {
			t.Fatal(err)
		}
		// parse the email
		multipart, err := New(email)
		if err != nil {
			t.Fatal(err)
		}
		// check if the email has attachments
		if !multipart.HasAttachments() {
			t.Fatalf("Email %v should have attachments", name)
		}
	}
}

func TestParseMultipartEmailGetPreview(t *testing.T) {
	// create a new email
	messages := map[string]string{
		"simpleEmail":         simpleEmail,
		"simpleAttachment":    messageSimpleAttachment,
		"plainHTML":           messagePlainHTML,
		"plainHTMLAttachment": messagePlainHTMLAttachment,
	}
	for name, message := range messages {
		t.Logf("Parsing email: %v", name)
		// read the email
		email, err := mail.ReadMessage(strings.NewReader(message))
		if err != nil {
			t.Fatal(err)
		}
		// parse the email
		multipart, err := New(email)
		if err != nil {
			t.Fatal(err)
		}
		// print the email
		t.Logf("printing email preview:\n%v", multipart.GetPreview())
	}
}

func TestParseMultipartEmailGetAttachments(t *testing.T) {
	// create a new email
	messages := map[string]string{
		"simpleAttachment":    messageSimpleAttachment,
		"plainHTMLAttachment": messagePlainHTMLAttachment,
	}
	for name, message := range messages {
		t.Logf("Parsing email: %v", name)
		// read the email
		email, err := mail.ReadMessage(strings.NewReader(message))
		if err != nil {
			t.Fatal(err)
		}
		// parse the email
		multipart, err := New(email)
		if err != nil {
			t.Fatal(err)
		}
		// print the email
		// Iterate over attachments using GetAttachments()
		attachments := multipart.GetAttachments()
		for id, att := range attachments {
			t.Logf("Attachment [%s]: %v %v %v", id, att.GetContentType(), att.GetFilename(), att.GetSize())
			t.Logf("Attachment body: %v", string(att.GetBody())) // Use getBody (lowercase)
		}
	}
}

func loadTestEmail(t *testing.T, filePath string) *Multipart {
	t.Helper()
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read email file %s: %v", filePath, err)
	}
	email, err := mail.ReadMessage(strings.NewReader(string(content)))
	if err != nil {
		t.Fatalf("Failed to parse email from file %s: %v", filePath, err)
	}
	mp, err := New(email)
	if err != nil {
		t.Fatalf("Failed to create Multipart from email %s: %v", filePath, err)
	}
	return mp
}

func TestDecodeHeader(t *testing.T) {
	check := func(name, encoded, expected string) {
		t.Run(name, func(t *testing.T) {
			if decoded := decodeHeader(encoded); decoded != expected {
				t.Errorf("decodeHeader(%q) got %q, want %q", encoded, decoded, expected)
			}
		})
	}

	check("UTF-8 Q-encoding",
		"=?UTF-8?Q?This_is_a_test?= <test@example.com>",
		"This is a test <test@example.com>")
	check("UTF-8 Q-encoding with special characters",
		"=?UTF-8?Q?=E2=98=9D_Point_here_?= <test@example.com>",
		"☝ Point here  <test@example.com>")
	check("ISO-8859-1 B-encoding",
		"=?ISO-8859-1?B?SWYgeW91IGNhbiByZWFkIHRoaXMgeW8=?= =?ISO-8859-1?B?dSB1bmRlcnN0YW5kIHRoZSBleGFtcGxlLg==?=",
		"If you can read this you understand the example.")
	check("Mixed Q-encoded and B-encoded",
		"=?UTF-8?Q?First_part?= =?UTF-8?B?U2Vjb25kIHBhcnQ=?=",
		"First partSecond part")
	check("Encoded word at the beginning",
		"=?UTF-8?Q?Beginning?= rest of the string",
		"Beginning rest of the string")
	check("Encoded word in the middle",
		"Start =?UTF-8?Q?Middle?= End",
		"Start Middle End")
	check("Encoded word at the end",
		"Start of the string =?UTF-8?Q?End?=",
		"Start of the string End")
	check("Multiple encoded words",
		"=?UTF-8?Q?First?= =?UTF-8?Q?Second?= =?UTF-8?Q?Third?=",
		"FirstSecondThird")
	check("From header with display name ISO-8859-1 B-encoding",
		"=?ISO-8859-1?B?R2lvdmFubmkgR2FsbGk=?= <test@example.com>",
		"Giovanni Galli <test@example.com>")
	check("Subject with UTF-8 chars Q-encoding",
		"=?UTF-8?Q?Test_subject_with_special_chars_?= =?UTF-8?Q?=C3=A9=C3=A0=C3=B2?= <test@example.com>",
		"Test subject with special chars éàò <test@example.com>")

	// Headers that are not encoded, malformed or in an unsupported charset are left as they are
	unchanged := map[string]string{
		"KOI8-R Q-encoding":                     "=?KOI8-R?Q?=C3=CF=D7=C5=D4=2C_=D7=CF=D2=CF=C4=CE=C9=CA=21?= <test@example.com>",
		"Not encoded":                           "This is a simple string",
		"Empty string":                          "",
		"Malformed header - invalid encoding":   "=?INVALID_ENCODING?Q?Test?=",
		"Malformed header - invalid Q-encoding": "=?UTF-8?Q?Test%=?=",
	}
	for name, header := range unchanged {
		check(name, header, header)
	}
}

// checkBody checks that a body version contains every given text.
func checkBody(t *testing.T, mp *Multipart, version string, texts ...string) {
	t.Helper()
	body, err := mp.GetBody(version)
	if err != nil {
		t.Errorf("GetBody(%q) returned error: %v", version, err)
	}
	for _, text := range texts {
		if !strings.Contains(body, text) {
			t.Errorf("GetBody(%q) got %q, want to contain %q", version, body, text)
		}
	}
}

// checkNoBody checks that a body version is empty.
func checkNoBody(t *testing.T, mp *Multipart, version string) {
	t.Helper()
	if body, err := mp.GetBody(version); err != nil || body != "" {
		t.Errorf("GetBody(%q) got %q, %v, want an empty body", version, body, err)
	}
}

// checkVersions checks the available body versions, in any order.
func checkVersions(t *testing.T, mp *Multipart, expected ...string) {
	t.Helper()
	versions := slices.Sorted(slices.Values(mp.GetBodyVersions()))
	slices.Sort(expected)
	if !slices.Equal(versions, expected) {
		t.Errorf("GetBodyVersions() got %v, want %v", versions, expected)
	}
}

// checkPreview checks that the preview contains a text and none of the excluded ones.
func checkPreview(t *testing.T, mp *Multipart, text string, excluded ...string) {
	t.Helper()
	preview := mp.GetPreview()
	if !strings.Contains(preview, text) {
		t.Errorf("GetPreview() got %q, want to contain %q", preview, text)
	}
	for _, unwanted := range excluded {
		if strings.Contains(preview, unwanted) {
			t.Errorf("GetPreview() got %q, want not to contain %q", preview, unwanted)
		}
	}
}

// checkAlternativeWithAttachment checks an email made of a plain text and an HTML
// version of the same body, and of attachment.txt.
func checkAlternativeWithAttachment(t *testing.T, filename string) {
	t.Helper()
	mp := loadTestEmail(t, filepath.Join("testdata", filename))

	// Preview should be from the plain text part of the alternative
	plainText := "This is the plain text part of the alternative."
	if preview := mp.GetPreview(); preview != plainText {
		t.Errorf("GetPreview() got %q, want %q", preview, plainText)
	}
	checkBody(t, mp, "plain-text", plainText)
	checkBody(t, mp, "html", "<p>This is the <b>HTML</b> part of the alternative.</p>")
	checkVersions(t, mp, "plain-text", "html")

	if !mp.HasAttachments() {
		t.Errorf("HasAttachments() returned false, want true")
	}
	attachments := mp.GetAttachments()
	if len(attachments) != 1 {
		t.Fatalf("GetAttachments() returned %d attachments, want 1. Attachments: %v", len(attachments), attachments)
	}
	for _, att := range attachments {
		if att.GetFilename() != "attachment.txt" {
			t.Errorf("GetFilename() got %q, want attachment.txt", att.GetFilename())
		}
		if !strings.Contains(string(att.GetBody()), "This is an attachment.") {
			t.Errorf("Attachment content incorrect: got %s", string(att.GetBody()))
		}
	}
}

func TestMultipartAlternative(t *testing.T) {
	basePath := "testdata"

	t.Run("AlternativePlainHTML", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "alternative_plain_html.eml"))

		expectedPreview := "This is the plain text part. It has some special chars like éàò."
		if preview := mp.GetPreview(); preview != expectedPreview {
			t.Errorf("GetPreview() got %q, want %q", preview, expectedPreview)
		}
		checkBody(t, mp, "plain-text", "This is the plain text part.\nIt has some special chars like éàò.")
		checkBody(t, mp, "html", "<p>This is the <b>HTML</b> part.</p>")
		checkVersions(t, mp, "plain-text", "html")
	})

	t.Run("AlternativeOnlyHTML", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "alternative_only_html.eml"))
		// Preview should NOT contain HTML tags — they must be stripped
		checkPreview(t, mp, "This is the", "<", ">")
		checkNoBody(t, mp, "plain-text")
		checkBody(t, mp, "html", "This is the <b>HTML</b> part only.")
		checkVersions(t, mp, "html")
	})

	t.Run("AlternativeOnlyPlain", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "alternative_only_plain.eml"))
		plainText := "This is the plain text part only."
		if preview := mp.GetPreview(); preview != plainText {
			t.Errorf("GetPreview() got %q, want %q", preview, plainText)
		}
		checkBody(t, mp, "plain-text", plainText)
		checkNoBody(t, mp, "html")
		checkVersions(t, mp, "plain-text")
	})

	t.Run("MixedAlternative", func(t *testing.T) {
		checkAlternativeWithAttachment(t, "mixed_alternative.eml")
	})

	// --- Bug fix tests (expected to FAIL until fixed) ---

	t.Run("HTMLOnlyNoMultipart_PreviewStripsHTML", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "html_only_no_multipart.eml"))
		// Preview must NOT contain HTML tags, only the readable text
		checkPreview(t, mp, "Welcome", "<", ">")
		checkPreview(t, mp, "pure HTML email")
	})

	t.Run("HTMLWithScriptAndStyle_PreviewStripsContent", func(t *testing.T) {
		htmlEmail := "From: test@test.com\r\nTo: rcpt@test.com\r\nSubject: Test\r\nContent-Type: text/html; charset=\"utf-8\"\r\n\r\n" +
			"<html><head><style>#outlook a { padding: 0; } body { margin: 0; }</style>" +
			"<script>alert('xss')</script></head><body><p>Hello World</p></body></html>"
		mp, err := ParseEmailFromBytes([]byte(htmlEmail))
		if err != nil {
			t.Fatalf("ParseEmailFromBytes() error: %v", err)
		}
		// Preview must contain the actual text, and no CSS or JS content
		checkPreview(t, mp, "Hello World", "padding", "alert", "outlook")
	})

	t.Run("HTMLWithConditionalComments_PreviewStripsContent", func(t *testing.T) {
		htmlEmail := "From: test@test.com\r\nTo: rcpt@test.com\r\nSubject: Test\r\nContent-Type: text/html; charset=\"utf-8\"\r\n\r\n" +
			"<html><head>" +
			"<!--[if mso]><noscript><xml><o:OfficeDocumentSettings>" +
			"<o:AllowPNG/><o:PixelsPerInch>96</o:PixelsPerInch>" +
			"</o:OfficeDocumentSettings></xml></noscript><![endif]-->" +
			"<!--[if lte mso 11]><style>.mj-outlook-group-fix { width: 100% !important; }</style><![endif]-->" +
			"</head><body><p>Actual content</p></body></html>"
		mp, err := ParseEmailFromBytes([]byte(htmlEmail))
		if err != nil {
			t.Fatalf("ParseEmailFromBytes() error: %v", err)
		}
		checkPreview(t, mp, "Actual content", "OfficeDocument", "PixelsPerInch", "mj-outlook")
	})

	t.Run("NoContentType_GetBodyPlainText", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "no_content_type.eml"))

		// Email with no Content-Type should default to text/plain
		checkBody(t, mp, "plain-text", "no Content-Type header")
		if mp.GetPreview() == "" {
			t.Errorf("GetPreview() returned empty for email without Content-Type")
		}
		if versions := mp.GetBodyVersions(); !slices.Contains(versions, "plain-text") {
			t.Errorf("GetBodyVersions() = %v, want to include 'plain-text'", versions)
		}
	})

	t.Run("ISO8859Body_CharsetDecoded", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "iso8859_body.eml"))

		// After proper charset decoding, ISO-8859-1 bytes should be UTF-8
		// E9=é, E8=è, FB=û, E7=ç, EA=ê
		checkBody(t, mp, "plain-text", "Café", "crème", "brûlée")
	})

	t.Run("RFC2231Filename_Decoded", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "rfc2231_filename.eml"))

		if !mp.HasAttachments() {
			t.Fatal("HasAttachments() returned false, want true")
		}

		attachments := mp.GetAttachments()
		var foundFilename string
		for _, att := range attachments {
			foundFilename = att.GetFilename()
		}

		// RFC 2231 encoded filename*=UTF-8''t%C3%A9st%20r%C3%A9sum%C3%A9.pdf
		// should decode to: tést résumé.pdf
		expected := "tést résumé.pdf"
		if foundFilename != expected {
			t.Errorf("GetFilename() = %q, want %q (RFC 2231 decoded)", foundFilename, expected)
		}
	})

	t.Run("WatchHTML_BodyReturnsContent", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "alternative_with_watch_html.eml"))

		if versions := mp.GetBodyVersions(); !slices.Contains(versions, "watch-html") {
			t.Errorf("GetBodyVersions() = %v, want to include 'watch-html'", versions)
		}
		checkBody(t, mp, "watch-html", "Watch HTML part")
		// Other body versions should also work
		checkBody(t, mp, "html", "standard HTML part")
		checkBody(t, mp, "plain-text", "plain text part")
	})

	// --- New feature tests ---

	t.Run("GetAllHeaders_ReturnsDecodedHeaders", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "alternative_plain_html.eml"))

		headers := mp.GetAllHeaders()
		if len(headers) == 0 {
			t.Fatal("GetAllHeaders() returned empty map")
		}

		// Check that common headers are present (keys are lowercase)
		if _, ok := headers["from"]; !ok {
			t.Error("GetAllHeaders() missing 'from' header")
		}
		if _, ok := headers["to"]; !ok {
			t.Error("GetAllHeaders() missing 'to' header")
		}
		if _, ok := headers["subject"]; !ok {
			t.Error("GetAllHeaders() missing 'subject' header")
		}
		if _, ok := headers["content-type"]; !ok {
			t.Error("GetAllHeaders() missing 'content-type' header")
		}
	})

	t.Run("GetMimeTree_SimpleEmail", func(t *testing.T) {
		email, err := mail.ReadMessage(strings.NewReader(simpleEmail))
		if err != nil {
			t.Fatal(err)
		}
		mp, err := New(email)
		if err != nil {
			t.Fatal(err)
		}

		tree := mp.GetMimeTree()
		if tree == nil {
			t.Fatal("GetMimeTree() returned nil")
		}
		// Simple email is a leaf — should have text/plain content type, no children
		if !strings.HasPrefix(tree.ContentType, "text/plain") {
			t.Errorf("GetMimeTree().ContentType = %q, want prefix 'text/plain'", tree.ContentType)
		}
		if len(tree.Children) > 0 {
			t.Errorf("GetMimeTree() simple email should have no children, got %d", len(tree.Children))
		}
		if tree.Size == 0 {
			t.Error("GetMimeTree().Size should be > 0 for a leaf node")
		}
	})

	t.Run("GetMimeTree_MultipartEmail", func(t *testing.T) {
		mp := loadTestEmail(t, filepath.Join(basePath, "mixed_alternative.eml"))

		tree := mp.GetMimeTree()
		if tree == nil {
			t.Fatal("GetMimeTree() returned nil")
		}
		// mixed_alternative.eml: multipart/mixed > [attachment.txt, multipart/alternative > [plain, html]]
		if !strings.HasPrefix(tree.ContentType, "multipart/mixed") {
			t.Errorf("GetMimeTree().ContentType = %q, want 'multipart/mixed'", tree.ContentType)
		}
		if len(tree.Children) != 2 {
			t.Fatalf("GetMimeTree() should have 2 children, got %d", len(tree.Children))
		}

		// First child is the attachment
		att := tree.Children[0]
		if att.Filename != "attachment.txt" {
			t.Errorf("First child Filename = %q, want 'attachment.txt'", att.Filename)
		}
		if att.Disposition == "" {
			t.Error("Attachment node should have a disposition")
		}

		// Second child is multipart/alternative with plain + html
		alt := tree.Children[1]
		if !strings.HasPrefix(alt.ContentType, "multipart/alternative") {
			t.Errorf("Second child ContentType = %q, want 'multipart/alternative'", alt.ContentType)
		}
		if len(alt.Children) != 2 {
			t.Errorf("Alternative node should have 2 children (plain + html), got %d", len(alt.Children))
		}
	})

	t.Run("AlternativeNestedMixed", func(t *testing.T) {
		checkAlternativeWithAttachment(t, "alternative_nested_mixed.eml")
	})
}
