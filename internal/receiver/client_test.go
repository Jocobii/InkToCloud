package receiver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

const answerPath = "/answer"

var emotions = backup.Document{
	ID:   "3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90",
	Name: `Emotions "<1>" & más`,
	Path: []string{"Psicología"},
}

func archiveOf(content string) backup.Archive {
	return backup.Archive{Content: strings.NewReader(content), Size: int64(len(content)), SHA256: "abc"}
}

// startServer answers like Apps Script: it takes the POST and sends the reply
// from another address. It returns the last request it received.
func startServer(t *testing.T, reply func(request) string) (*Client, *request) {
	t.Helper()
	var last request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == answerPath {
			io.WriteString(w, reply(last))
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
		}
		if r.ContentLength != int64(len(body)) {
			t.Errorf("Content-Length = %d, body has %d bytes", r.ContentLength, len(body))
		}
		if err := json.Unmarshal(body, &last); err != nil {
			t.Errorf("request is not JSON: %v", err)
		}
		http.Redirect(w, r, answerPath, http.StatusFound)
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL+"/secret-address", "key", server.Client()), &last
}

func confirm(r request) string {
	data, _ := json.Marshal(answer{OK: true, Receipt: receipt{r.Document.ID, r.Archive.Size, r.Archive.SHA256}})
	return string(data)
}

func TestClientPut(t *testing.T) {
	// Lengths that need every kind of base64 padding.
	for _, content := range []string{"i", "in", "ink", strings.Repeat("ink ", 50_000)} {
		client, got := startServer(t, confirm)

		if err := client.Put(t.Context(), emotions, archiveOf(content)); err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		data, err := base64.StdEncoding.DecodeString(got.Archive.Data)
		if err != nil || string(data) != content {
			t.Errorf("received %d bytes (error %v), want %d", len(data), err, len(content))
		}
		if got.Action != "put" || got.Key != "key" || got.Version != 1 {
			t.Errorf("request = %q with key %q and version %d", got.Action, got.Key, got.Version)
		}
		if got.Document.Name != emotions.Name || got.Document.Path[0] != "Psicología" {
			t.Errorf("document = %+v", got.Document)
		}
	}
}

func TestClientPutSendsEmptyPathAsList(t *testing.T) {
	client, got := startServer(t, confirm)
	doc := backup.Document{ID: emotions.ID, Name: "Top level"}

	if err := client.Put(t.Context(), doc, archiveOf("ink")); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	if got.Document.Path == nil {
		t.Error("path was sent as null, want an empty list")
	}
}

func TestClientPutErrors(t *testing.T) {
	tests := []struct {
		name  string
		reply string
		want  error
	}{
		{"wrong receipt", `{"ok":true,"receipt":{"id":"other","size":3,"sha256":"abc"}}`, errReceipt},
		{"web page", "<html>Sign in</html>", ErrUnexpectedAnswer},
		{"empty answer", `{}`, ErrUnexpectedAnswer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := startServer(t, func(request) string { return tt.reply })
			if err := client.Put(t.Context(), emotions, archiveOf("ink")); !errors.Is(err, tt.want) {
				t.Errorf("Put() error = %v, want %v", err, tt.want)
			}
		})
	}

	t.Run("reported by the receiver", func(t *testing.T) {
		client, _ := startServer(t, func(request) string {
			return `{"ok":false,"error":{"code":"busy","retryable":true}}`
		})
		err := client.Put(t.Context(), emotions, archiveOf("ink"))
		var reported *Error
		if !errors.As(err, &reported) || reported.Code != "busy" || !reported.Retryable {
			t.Errorf("Put() error = %v, want a retryable busy error", err)
		}
	})

	t.Run("too large", func(t *testing.T) {
		client := NewClient("http://127.0.0.1:0", "key", http.DefaultClient)
		err := client.Put(t.Context(), emotions, backup.Archive{Size: backup.MaxArchiveSize + 1})
		if !errors.Is(err, backup.ErrTooLarge) {
			t.Errorf("Put() error = %v, want %v", err, backup.ErrTooLarge)
		}
	})

	t.Run("archive cannot be read", func(t *testing.T) {
		// The server may see the request cut short, so it checks nothing.
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			io.Copy(io.Discard, r.Body)
		}))
		defer server.Close()
		client := NewClient(server.URL, "key", server.Client())
		errDisk := errors.New("disk failure")
		broken := backup.Archive{Content: io.MultiReader(strings.NewReader("i"), errReader{errDisk}), Size: 3}
		if err := client.Put(t.Context(), emotions, broken); !errors.Is(err, errDisk) {
			t.Errorf("Put() error = %v, want %v", err, errDisk)
		}
	})
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

func TestClientErrorsHideTheAddress(t *testing.T) {
	client := NewClient("http://127.0.0.1:1/secret-address", "key", http.DefaultClient)

	err := client.Pair(t.Context(), "ABCD-EFGH")

	if err == nil || strings.Contains(err.Error(), "secret-address") {
		t.Errorf("Pair() error = %v, want one without the address", err)
	}
}

func TestClientPair(t *testing.T) {
	client, got := startServer(t, func(request) string { return `{"ok":true,"receipt":{}}` })

	if err := client.Pair(t.Context(), "ABCD-EFGH"); err != nil {
		t.Fatalf("Pair() error = %v", err)
	}
	if got.Action != "pair" || got.Key != "key" || got.Code != "ABCD-EFGH" || got.Version != 1 {
		t.Errorf("request = %+v", got)
	}
}

func TestClientMoveAndRetire(t *testing.T) {
	client, got := startServer(t, func(request) string { return `{"ok":true,"receipt":{}}` })
	orders := map[string]func(context.Context, backup.Document) error{
		"move":   client.Move,
		"retire": client.Retire,
	}
	for action, order := range orders {
		if err := order(t.Context(), emotions); err != nil {
			t.Fatalf("%s: error = %v", action, err)
		}
		if got.Action != action || got.Document.ID != emotions.ID || got.Archive != nil {
			t.Errorf("request = %+v, want %s without an archive", got, action)
		}
	}
}

func TestErrorIs(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{"unauthorized", backup.ErrUnavailable},
		{"unsupported_version", backup.ErrUnavailable},
		{"unknown_document", backup.ErrUnknownDocument},
		{"too_large", backup.ErrTooLarge},
		{"invalid_request", backup.ErrRefused},
	}
	for _, tt := range tests {
		if err := error(&Error{Code: tt.code}); !errors.Is(err, tt.want) {
			t.Errorf("%s is not %v", tt.code, tt.want)
		}
	}
	if errors.Is(&Error{Code: "busy"}, backup.ErrUnavailable) {
		t.Error("a busy receiver stops the whole run")
	}
}

func TestClientReportsLostConnection(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", "key", http.DefaultClient)
	if err := client.Move(t.Context(), emotions); !errors.Is(err, backup.ErrUnavailable) {
		t.Errorf("Move() error = %v, want %v", err, backup.ErrUnavailable)
	}
}

func TestCheckURL(t *testing.T) {
	valid := []string{
		"https://script.google.com/macros/s/AKfy_c-1/exec",
		"https://script.google.com/macros/a/example.com/s/AKfy_c-1/exec",
	}
	for _, address := range valid {
		if err := CheckURL(address); err != nil {
			t.Errorf("CheckURL(%q) = %v", address, err)
		}
	}

	invalid := []string{
		"",
		"http://script.google.com/macros/s/AKfy/exec",
		"https://script.google.com/macros/s/AKfy/dev",
		"https://script.google.com.evil.example/macros/s/AKfy/exec",
		"https://user@script.google.com/macros/s/AKfy/exec",
		"https://script.google.com/macros/s/AKfy/exec?key=1",
		"https://script.google.com/macros/library/d/AKfy/1",
	}
	for _, address := range invalid {
		if err := CheckURL(address); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("CheckURL(%q) = %v, want %v", address, err, ErrInvalidURL)
		}
	}
}

func TestCheckRedirect(t *testing.T) {
	tests := []struct {
		address string
		allowed bool
	}{
		{"https://script.googleusercontent.com/macros/echo?user_content_key=1", true},
		{"https://script.google.com/macros/echo", true},
		{"http://script.googleusercontent.com/macros/echo", false},
		{"https://accounts.google.com/signin", false},
		{"https://evil.example/", false},
	}
	for _, tt := range tests {
		err := checkRedirect(httptest.NewRequest(http.MethodGet, tt.address, nil), nil)
		if allowed := err == nil; allowed != tt.allowed {
			t.Errorf("redirect to %s: allowed = %t, want %t", tt.address, allowed, tt.allowed)
		}
	}

	next := httptest.NewRequest(http.MethodGet, tests[0].address, nil)
	if err := checkRedirect(next, make([]*http.Request, maxRedirects)); err == nil {
		t.Error("an endless chain of redirects was followed")
	}
}

func TestClientAdjustsNamesTheReceiverWouldRefuse(t *testing.T) {
	client, got := startServer(t, confirm)
	doc := backup.Document{ID: emotions.ID, Name: " ", Path: append([]string{""}, make([]string, 60)...)}

	if err := client.Put(t.Context(), doc, archiveOf("ink")); err != nil {
		t.Fatal(err)
	}
	if got.Document.Name != "Untitled" || got.Document.Path[0] != "Untitled" || len(got.Document.Path) != maxPathLength {
		t.Errorf("document = %+v", got.Document)
	}

	doc.Name = strings.Repeat("😀", 600)
	if err := client.Put(t.Context(), doc, archiveOf("ink")); err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("😀", maxNameLength); got.Document.Name != want {
		t.Errorf("name has %d bytes, want %d", len(got.Document.Name), len(want))
	}
}

func TestRetryDialWaitsForTheConnection(t *testing.T) {
	attempts := 0
	dial := func(context.Context, string, string) (net.Conn, error) {
		if attempts++; attempts < 3 {
			return nil, errors.New("network is unreachable")
		}
		conn, _ := net.Pipe()
		return conn, nil
	}
	conn, err := retryDial(dial, time.Minute, time.Millisecond)(t.Context(), "tcp", "example.com:443")
	if err != nil || conn == nil || attempts != 3 {
		t.Errorf("connected = %t after %d attempts, error = %v", conn != nil, attempts, err)
	}
}

func TestRetryDialGivesUp(t *testing.T) {
	attempts := 0
	errOffline := errors.New("network is unreachable")
	dial := func(context.Context, string, string) (net.Conn, error) {
		attempts++
		return nil, errOffline
	}
	if _, err := retryDial(dial, 0, time.Minute)(t.Context(), "tcp", ""); !errors.Is(err, errOffline) || attempts != 1 {
		t.Errorf("without patience: %d attempts, error = %v", attempts, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := retryDial(dial, time.Hour, time.Minute)(ctx, "tcp", ""); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled: error = %v", err)
	}
}
