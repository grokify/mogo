// Copyright 2026 John Wang. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package gosec

import (
	"fmt"
	"net/http"
)

// Nolint formats a nolint:gosec comment with the given rule and reason.
//
// Example:
//
//	comment := gosec.Nolint("G117", "OAuth token response per RFC 6749")
//	// Returns: "//nolint:gosec // G117: OAuth token response per RFC 6749"
func Nolint(rule, reason string) string {
	return fmt.Sprintf("//nolint:gosec // %s: %s", rule, reason)
}

// NolintG101 returns a nolint comment for G101 (hardcoded credentials).
//
// Use this when a string, or a struct literal with credential-named fields (ClientSecret,
// APIKey, Password, Token, etc.), matches gosec's credential heuristic but does not
// actually contain a hardcoded credential (e.g., URL paths, test fixtures, documentation,
// a config struct whose fields are set from caller-supplied parameters rather than
// literals, an environment variable name constant, or an enum/const identifier that merely
// contains a credential-flagged substring like "secret" or "cred" in its Go name).
//
// Example reasons:
//   - "URL path, not a credential"
//   - "Test fixture with fake credentials"
//   - "Documentation example"
//   - "Field populated from a caller-supplied parameter, not a hardcoded literal"
//   - "This is an environment variable name, not a credential"
//   - "Enum/constant identifier matches the credential-name heuristic, but the value is a public tag, not a secret"
func NolintG101(reason string) string {
	return Nolint("G101", reason)
}

// NolintG115 returns a nolint comment for G115 (integer overflow conversion).
//
// Use this when an integer conversion is known to be safe due to
// validated input ranges or domain constraints.
//
// Example reasons:
//   - "Value bounded by prior validation"
//   - "Domain constraint ensures safe range"
//   - "Year value always fits in int32"
func NolintG115(reason string) string {
	return Nolint("G115", reason)
}

// NolintG117 returns a nolint comment for G117 (secret in JSON response).
//
// Use this when marshaling structs with intentional secret fields like
// OAuth access_token, client_secret, etc.
//
// Example reasons:
//   - "OAuth token response per RFC 6749"
//   - "OAuth registration response per RFC 7591"
//   - "API key response for authenticated user"
func NolintG117(reason string) string {
	return Nolint("G117", reason)
}

// NolintG118 returns a nolint comment for G118 (context.Background in goroutine).
//
// Use this when a goroutine intentionally uses context.Background because
// the request context is not appropriate (e.g., shutdown handlers).
//
// Example reasons:
//   - "Shutdown handler runs after request context is cancelled"
//   - "Background job outlives request lifecycle"
//   - "Cleanup routine needs independent timeout"
func NolintG118(reason string) string {
	return Nolint("G118", reason)
}

// NolintG703 returns a nolint comment for G703 (path traversal via taint analysis).
//
// IMPORTANT: Only use this in cmd/ directories (CLI entry points) where users
// explicitly provide paths. For library code in pkg/, use osutil.WriteFileSecure,
// osutil.CopyFileSecure, or osutil.CleanPathSecure instead.
//
// CLI entry points should:
//  1. Use filepath.Clean() on user-provided paths before calling libraries
//  2. Use this nolint comment to suppress the warning
//
// Example reasons for cmd/:
//   - "Path from CLI flag"
//   - "Path from user config"
//   - "Output path specified by user"
func NolintG703(reason string) string {
	return Nolint("G703", reason)
}

// NolintG706 returns a nolint comment for G706 (log injection via taint analysis).
//
// IMPORTANT: Prefer the code fix over nolint. Wrapping the tainted value with
// strconv.Quote (not just changing the format verb to %q) is recognized by gosec's
// taint analysis as a sanitizing call and clears the finding without a nolint at all.
// Reserve this nolint for cases where the value cannot be quoted (e.g. it is written to
// a non-text log sink) or for test code with controlled input.
//
// Example reasons:
//   - "Test uses controlled input, no untrusted source"
//   - "Value already sanitized by an upstream validator"
func NolintG706(reason string) string {
	return Nolint("G706", reason)
}

// NolintG704 returns a nolint comment for G704 (SSRF via taint analysis).
//
// Use this when making HTTP requests to URLs from trusted sources.
//
// Example reasons:
//   - "Test uses httptest server URL"
//   - "URL from validated allowlist"
//   - "Internal service URL from config"
//   - "URL constructed from trusted constants"
func NolintG704(reason string) string {
	return Nolint("G704", reason)
}

// NolintG705 returns a nolint comment for G705 (XSS via taint analysis).
//
// Use this when writing content to HTTP responses where the data comes from
// trusted sources rather than user input.
//
// Example reasons:
//   - "Content from embedded static assets"
//   - "Pre-sanitized HTML from trusted source"
//   - "Static SVG/image served with appropriate Content-Type"
//   - "Template output with auto-escaping enabled"
func NolintG705(reason string) string {
	return Nolint("G705", reason)
}

// NolintG710 returns a nolint comment for G710 (open redirect via taint analysis).
//
// Use this when redirecting to URLs from trusted sources or validated allowlists.
// For untrusted user input, validate the URL against an allowlist first.
//
// Example reasons:
//   - "URL validated against allowlist"
//   - "URL from server-controlled OAuth config"
//   - "Internal redirect path, not user-controlled"
//   - "Post-login redirect validated by session"
func NolintG710(reason string) string {
	return Nolint("G710", reason)
}

// NolintG124 returns a nolint comment for G124 (insecure cookie attributes).
//
// Use this when cookie security attributes (Secure, HttpOnly, SameSite) are
// set dynamically or from configuration, which the linter cannot verify.
//
// Example reasons:
//   - "Cookie has Secure, HttpOnly, SameSite set from config"
//   - "Security attributes set dynamically based on TLS"
//   - "Cookie clearing (MaxAge=-1) doesn't need security attributes"
//   - "Test code - security attributes not needed for httptest"
func NolintG124(reason string) string {
	return Nolint("G124", reason)
}

// NolintG122 returns a nolint comment for G122 (filepath.Walk TOCTOU race).
//
// IMPORTANT: Only use this in cmd/ directories (CLI entry points) where users
// explicitly provide directories. For library code in pkg/, use os.Root (Go 1.24+)
// or osutil.WalkFilesSecure/osutil.ReadDirFilesSecure to perform symlink-safe
// filesystem operations.
//
// G122 detects TOCTOU (time-of-check-time-of-use) race conditions in
// filepath.Walk/WalkDir callbacks where filesystem operations use the
// potentially race-prone path provided by Walk.
//
// For pkg/ code, use one of the osutil helpers or os.Root directly:
//
//	// Option 1: Read every file into memory at once
//	files, err := osutil.ReadDirFilesSecure(dir)
//
//	// Option 2: Stream files one at a time, with directory skipping —
//	// the closest drop-in for a filepath.Walk callback that filters by
//	// extension and skips vendor/testdata/hidden directories
//	err := osutil.WalkFilesSecure(dir, func(name string) bool {
//		return name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".")
//	}, func(path string, content []byte) error {
//		if !strings.HasSuffix(path, ".go") {
//			return nil
//		}
//		// ... scan content ...
//		return nil
//	})
//
//	// Option 3: Use os.Root directly
//	root, err := os.OpenRoot(dir)
//	if err != nil { return err }
//	defer root.Close()
//	content, err := root.ReadFile(relativePath) // Symlink-safe
//
// Example reasons for cmd/:
//   - "Directory from CLI flag"
//   - "Walking config directory from trusted source"
func NolintG122(reason string) string {
	return Nolint("G122", reason)
}

// NolintG404 returns a nolint comment for G404 (weak random number generator).
//
// G404 flags any use of math/rand or math/rand/v2, regardless of context — it
// cannot tell a cryptographic use (session tokens, keys, nonces) from a
// non-security one (shuffling display data, jitter, sampling, test fixtures).
// Only suppress this when the value produced is NOT used for anything
// security-sensitive. If it is (tokens, passwords, keys, nonces), switch to
// crypto/rand instead of adding a nolint.
//
// Example reasons:
//   - "Shuffling display data, not security-sensitive"
//   - "Jitter/backoff delay, not security-sensitive"
//   - "Sampling for load testing or simulation"
//   - "Test fixture with deterministic seed"
func NolintG404(reason string) string {
	return Nolint("G404", reason)
}

// NolintG202 returns a nolint comment for G202 (SQL string concatenation).
//
// Use this only when a query's clauses are assembled at runtime from constant
// fragments and generated placeholders, with every user-supplied value bound
// as a query parameter. Fixed SQL should be a const instead (gosec resolves
// const-only concatenation), and user input must never be concatenated.
//
// Example reasons:
//   - "Dynamic clauses are constant fragments; all user values are bound parameters"
//   - "Identifier chosen from a constant allowlist, not from input"
func NolintG202(reason string) string {
	return Nolint("G202", reason)
}

// NolintG203 returns a nolint comment for G203 (html/template value
// that is not auto-escaped).
//
// Use this only when the converted value is a constant compiled into the
// binary, or HTML from a renderer that writes no raw input. Anything that
// may hold input must stay a plain string so the template escapes it.
//
// Example reasons:
//   - "a constant style sheet compiled in, not input"
//   - "HTML from a Markdown renderer that writes no raw input"
func NolintG203(reason string) string {
	return Nolint("G203", reason)
}

// CommonReasons provides pre-written reason strings for common scenarios.
//
//nolint:gosec // G101: These are reason strings, not credentials
var CommonReasons = struct {
	// G101 reasons
	URLPathNotCredential string
	TestFixture          string
	DocumentationExample string
	ParameterNotLiteral  string
	EnvVarName           string
	EnumTagNotCredential string
	CredentialIDNotValue string

	// G115 reasons
	BoundedByValidation string
	DomainConstraint    string
	YearValueSafeRange  string
	SmallEnumValue      string

	// G117 reasons
	OAuthTokenResponse        string
	OAuthRegistrationResponse string

	// G118 reasons
	ShutdownHandler   string
	BackgroundJob     string
	CleanupRoutine    string
	IndependentCancel string

	// G703 reasons (use only in cmd/, not library code)
	PathFromCLIFlag  string
	PathFromConfig   string
	OutputPathByUser string

	// G704 reasons
	HttptestServer      string
	ValidatedAllowlist  string
	InternalServiceURL  string
	TrustedConstantsURL string

	// G706 reasons (prefer the strconv.Quote code fix; see NolintG706)
	TestControlledInputNoUntrustedSource string
	AlreadySanitizedUpstream             string

	// G705 reasons
	EmbeddedStaticAssets   string
	PreSanitizedHTML       string
	StaticContentType      string
	TemplateWithAutoEscape string

	// G710 reasons
	ValidatedAllowlistRedirect string
	ServerControlledOAuthURL   string
	InternalRedirectPath       string
	PostLoginRedirectValidated string

	// G124 reasons
	CookieSecurityFromConfig    string
	CookieSecurityDynamicTLS    string
	CookieClearingNoAttrsNeeded string
	TestCodeHttptest            string

	// G120 reasons (test code only - use code fix in production)
	TestHttptestControlled string

	// G122 reasons (cmd/ only - use os.Root in pkg/)
	DirectoryFromCLIFlag string
	TrustedConfigDir     string

	// G203 reasons (only when no input is converted)
	ConstantCompiledIn string
	SafeRendererOutput string

	// G202 reasons (only when no user input is concatenated)
	ParameterizedDynamicClauses string
	AllowlistedSQLIdentifier    string

	// G404 reasons (only when the value is NOT security-sensitive)
	ShufflingDisplayData     string
	JitterOrBackoffDelay     string
	SamplingSimulation       string
	TestFixtureDeterministic string
}{
	// G101
	URLPathNotCredential: "URL path, not a credential",
	TestFixture:          "Test fixture with fake credentials",
	DocumentationExample: "Documentation example",
	ParameterNotLiteral:  "Field populated from a caller-supplied parameter, not a hardcoded literal",
	EnvVarName:           "This is an environment variable name, not a credential",
	EnumTagNotCredential: "Enum/constant identifier matches the credential-name heuristic, but the value is a public tag, not a secret",
	CredentialIDNotValue: "A credential's ID or name in a registry, not its value",

	// G115
	BoundedByValidation: "Value bounded by prior validation",
	DomainConstraint:    "Domain constraint ensures safe range",
	YearValueSafeRange:  "Year value always fits in target type",
	SmallEnumValue:      "Small enum value, no overflow possible",

	// G117
	OAuthTokenResponse:        "OAuth token response per RFC 6749",
	OAuthRegistrationResponse: "OAuth registration response per RFC 7591",

	// G118
	ShutdownHandler:   "Shutdown handler runs after request context is cancelled",
	BackgroundJob:     "Background job outlives request lifecycle",
	CleanupRoutine:    "Cleanup routine needs independent timeout",
	IndependentCancel: "Requires independent cancellation from request",

	// G703 (use only in cmd/, not library code)
	PathFromCLIFlag:  "Path from CLI flag",
	PathFromConfig:   "Path from user config",
	OutputPathByUser: "Output path specified by user",

	// G704
	HttptestServer:      "Test uses httptest server URL",
	ValidatedAllowlist:  "URL from validated allowlist",
	InternalServiceURL:  "Internal service URL from config",
	TrustedConstantsURL: "URL constructed from trusted constants",

	// G706 (prefer the strconv.Quote code fix; see NolintG706)
	TestControlledInputNoUntrustedSource: "Test uses controlled input, no untrusted source",
	AlreadySanitizedUpstream:             "Value already sanitized by an upstream validator",

	// G705
	EmbeddedStaticAssets:   "Content from embedded static assets",
	PreSanitizedHTML:       "Pre-sanitized HTML from trusted source",
	StaticContentType:      "Static content served with appropriate Content-Type",
	TemplateWithAutoEscape: "Template output with auto-escaping enabled",

	// G710
	ValidatedAllowlistRedirect: "URL validated against allowlist",
	ServerControlledOAuthURL:   "URL from server-controlled OAuth config",
	InternalRedirectPath:       "Internal redirect path, not user-controlled",
	PostLoginRedirectValidated: "Post-login redirect validated by session",

	// G124
	CookieSecurityFromConfig:    "Cookie has Secure, HttpOnly, SameSite set from config",
	CookieSecurityDynamicTLS:    "Security attributes set dynamically based on TLS",
	CookieClearingNoAttrsNeeded: "Cookie clearing (MaxAge=-1) doesn't need security attributes",
	TestCodeHttptest:            "Test code - security attributes not needed for httptest",

	// G120 (test code only - use code fix in production)
	TestHttptestControlled: "Test uses httptest with controlled input",

	// G122 (cmd/ only - use os.Root in pkg/)
	DirectoryFromCLIFlag: "Directory from CLI flag",
	TrustedConfigDir:     "Walking config directory from trusted source",

	// G203 (only when no input is converted)
	ConstantCompiledIn: "a constant compiled in, not input",
	SafeRendererOutput: "HTML from a renderer that writes no raw input",

	// G202 (only when no user input is concatenated)
	ParameterizedDynamicClauses: "Dynamic clauses are constant fragments; all user values are bound parameters",
	AllowlistedSQLIdentifier:    "Identifier chosen from a constant allowlist, not from input",

	// G404 (only when the value is NOT security-sensitive)
	ShufflingDisplayData:     "Shuffling display data, not security-sensitive",
	JitterOrBackoffDelay:     "Jitter/backoff delay, not security-sensitive",
	SamplingSimulation:       "Sampling for load testing or simulation",
	TestFixtureDeterministic: "Test fixture with deterministic seed",
}

// NolintG120 returns a nolint comment for G120 (form parsing without body limit).
//
// IMPORTANT: For production code, use code fixes (http.MaxBytesReader) instead
// of nolint comments. Only use NolintG120 for test code where input is controlled.
//
// Example reasons:
//   - "Test uses httptest with controlled input"
//   - "Integration test with known payload size"
func NolintG120(reason string) string {
	return Nolint("G120", reason)
}

// G120 Fix Helpers
//
// G120 warns about parsing form data without limiting request body size.
// For production code, use code fixes rather than nolint.
// For test code with controlled input (httptest), nolint is acceptable.
//
// Production fix requires:
//  1. Call http.MaxBytesReader to limit body size (MUST be inline, not a helper)
//  2. Call r.ParseForm() or r.ParseMultipartForm()
//  3. Use r.Form.Get() instead of r.FormValue()
//
// Caveats (gosec 2.11+):
//   - Only inline http.MaxBytesReader is recognized; helper functions are not
//   - r.FormValue() is still flagged even after ParseForm; use r.Form.Get()

// G120MaxBytes provides common max body size limits for G120 fixes.
var G120MaxBytes = struct {
	// Form is the default limit for simple form submissions (1MB).
	Form int64

	// Multipart is the limit for file uploads (32MB).
	Multipart int64

	// Webhook is the limit for webhook payloads (64KB).
	Webhook int64

	// Twilio is the limit for Twilio webhook callbacks (64KB).
	// Twilio webhook bodies are typically small (under 10KB).
	Twilio int64
}{
	Form:      1 << 20,  // 1MB
	Multipart: 32 << 20, // 32MB
	Webhook:   64 << 10, // 64KB
	Twilio:    64 << 10, // 64KB
}

// LimitAndParseForm limits the request body and parses form data.
// This is the recommended pattern to fix G120, but note that gosec 2.11+
// may not recognize helper functions - copy the inline pattern if needed.
//
// After calling this, use r.Form.Get() instead of r.FormValue().
//
// Example:
//
//	if err := gosec.LimitAndParseForm(w, r, gosec.G120MaxBytes.Webhook); err != nil {
//	    http.Error(w, "Bad Request", http.StatusBadRequest)
//	    return
//	}
//	value := r.Form.Get("key")
func LimitAndParseForm(w http.ResponseWriter, r *http.Request, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	return r.ParseForm()
}

// G120InlinePattern returns a code comment with the inline fix pattern.
// Use this as documentation when gosec doesn't recognize helper functions.
func G120InlinePattern() string {
	return `// G120 fix pattern (inline for gosec 2.11+ compatibility):
//
//   r.Body = http.MaxBytesReader(w, r.Body, 64<<10) // 64KB
//   if err := r.ParseForm(); err != nil {
//       http.Error(w, "Bad Request", http.StatusBadRequest)
//       return
//   }
//   value := r.Form.Get("key") // NOT r.FormValue("key")`
}
