// Package receiver sends backups to the InkToCloud web app in the owner's
// Google account. docs/technical/protocol.md describes the protocol.
package receiver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

const (
	protocolVersion = 1

	// maxArchiveBytes matches the limit in the receiver.
	maxArchiveBytes = 35 << 20
	maxAnswerBytes  = 64 << 10
	maxRedirects    = 5
)

var (
	// ErrInvalidURL means an address is not a deployed Apps Script web app.
	ErrInvalidURL = errors.New("not a web app URL; it must start with https://script.google.com/ and end in /exec")

	// ErrUnexpectedAnswer means the reply did not come from the receiver.
	ErrUnexpectedAnswer = errors.New("Google returned a web page instead of an answer; check that the web app's access is set to Anyone")

	errReceipt = errors.New("the receiver did not confirm the whole archive")

	webAppPath = regexp.MustCompile(`^/macros/(a/[\w.-]+/)?s/[\w-]+/exec$`)
)

// Error is a failure reported by the receiver.
type Error struct {
	Code      string `json:"code"`
	Retryable bool   `json:"retryable"`
}

func (e *Error) Error() string {
	switch e.Code {
	case "unauthorized":
		return "the receiver refused this tablet; connect it again"
	case "pairing_closed":
		return "the receiver is not accepting tablets; run setup in Apps Script and try again within 30 minutes"
	case "unsupported_version":
		return "the receiver and this program have different versions; update both"
	default:
		return "the receiver reported " + e.Code
	}
}

// Is lets the backup rules recognize failures that need a special reaction.
func (e *Error) Is(target error) bool {
	switch e.Code {
	case "unauthorized", "unsupported_version", "pairing_closed":
		return target == backup.ErrUnavailable
	case "unknown_document":
		return target == backup.ErrUnknownDocument
	case "too_large":
		return target == backup.ErrTooLarge
	}
	return false
}

// Client talks to one receiver.
type Client struct {
	endpoint string
	key      string
	http     *http.Client
}

// NewClient returns a Client that sends requests with httpClient.
func NewClient(endpoint, key string, httpClient *http.Client) *Client {
	return &Client{endpoint: endpoint, key: key, http: httpClient}
}

// NewHTTPClient returns an HTTP client that only follows redirects to the
// Google hosts used by Apps Script.
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute, CheckRedirect: checkRedirect}
}

func checkRedirect(next *http.Request, previous []*http.Request) error {
	if len(previous) >= maxRedirects {
		return errors.New("too many redirects")
	}
	host := next.URL.Hostname()
	if next.URL.Scheme != "https" || host != "script.google.com" && host != "script.googleusercontent.com" {
		return ErrUnexpectedAnswer
	}
	return nil
}

// CheckURL reports whether address is a deployed Apps Script web app.
func CheckURL(address string) error {
	u, err := url.Parse(address)
	// The cause is left out because it would quote the address.
	if err != nil || u.Scheme != "https" || u.Host != "script.google.com" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || !webAppPath.MatchString(u.Path) {
		return ErrInvalidURL
	}
	return nil
}

type request struct {
	Version  int       `json:"version"`
	Key      string    `json:"key"`
	Action   string    `json:"action"`
	Document *document `json:"document,omitempty"`
	// Archive stays last: see newPutBody.
	Archive *archive `json:"archive,omitempty"`
}

type document struct {
	ID   backup.DocumentID `json:"id"`
	Name string            `json:"name"`
	Path []string          `json:"path"`
}

// newDocument always sends the path as a list, even when it is empty.
func newDocument(doc backup.Document) *document {
	return &document{ID: doc.ID, Name: doc.Name, Path: append([]string{}, doc.Path...)}
}

type archive struct {
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	// Data stays last: see newPutBody.
	Data string `json:"data"`
}

type receipt struct {
	ID     backup.DocumentID `json:"id"`
	Size   int64             `json:"size"`
	SHA256 string            `json:"sha256"`
}

type answer struct {
	OK      bool    `json:"ok"`
	Receipt receipt `json:"receipt"`
	Error   *Error  `json:"error"`
}

// Pair registers the client's key. The receiver must be open for pairing.
func (c *Client) Pair(ctx context.Context) error {
	return c.order(ctx, "pair", nil)
}

// Move applies the name and folder of doc to its backup.
func (c *Client) Move(ctx context.Context, doc backup.Document) error {
	return c.order(ctx, "move", newDocument(doc))
}

// Retire sets aside the backup of a document that left the tablet.
func (c *Client) Retire(ctx context.Context, doc backup.Document) error {
	return c.order(ctx, "retire", newDocument(doc))
}

// order sends a request that has no archive.
func (c *Client) order(ctx context.Context, action string, doc *document) error {
	body, err := json.Marshal(request{Version: protocolVersion, Key: c.key, Action: action, Document: doc})
	if err != nil {
		return err
	}
	_, err = c.send(ctx, bytes.NewReader(body), int64(len(body)))
	return err
}

// Put creates or replaces the backup of doc.
func (c *Client) Put(ctx context.Context, doc backup.Document, a backup.Archive) error {
	if a.Size > maxArchiveBytes {
		return backup.ErrTooLarge
	}
	body, length, err := c.newPutBody(doc, a)
	if err != nil {
		return err
	}
	defer body.Close()

	got, err := c.send(ctx, body, length)
	if err != nil {
		return err
	}
	if want := (receipt{ID: doc.ID, Size: a.Size, SHA256: a.SHA256}); got != want {
		return errReceipt
	}
	return nil
}

// newPutBody returns the request for doc and its length. The archive is encoded
// while it is being sent, so it is never held in memory.
func (c *Client) newPutBody(doc backup.Document, a backup.Archive) (io.ReadCloser, int64, error) {
	envelope, err := json.Marshal(request{
		Version:  protocolVersion,
		Key:      c.key,
		Action:   "put",
		Document: newDocument(doc),
		Archive:  &archive{Size: a.Size, SHA256: a.SHA256},
	})
	if err != nil {
		return nil, 0, err
	}
	// The data is the last field and is empty, so it belongs before this ending.
	const ending = `"}}`
	start, found := bytes.CutSuffix(envelope, []byte(ending))
	if !found {
		return nil, 0, errors.New("request does not end with the archive data")
	}

	encoded, w := io.Pipe()
	go func() {
		encoder := base64.NewEncoder(base64.StdEncoding, w)
		_, err := io.Copy(encoder, a.Content)
		w.CloseWithError(errors.Join(err, encoder.Close()))
	}()

	length := int64(len(envelope)) + (a.Size+2)/3*4
	return struct {
		io.Reader
		io.Closer
	}{
		io.MultiReader(bytes.NewReader(start), encoded, bytes.NewReader([]byte(ending))),
		encoded,
	}, length, nil
}

func (c *Client) send(ctx context.Context, body io.Reader, length int64) (receipt, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, body)
	if err != nil {
		return receipt{}, hideURL(err)
	}
	req.ContentLength = length
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return receipt{}, fmt.Errorf("%w: contact the receiver: %w", backup.ErrUnavailable, hideURL(err))
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))
	if err != nil {
		return receipt{}, fmt.Errorf("read the receiver's answer: %w", err)
	}
	var got answer
	if err := json.Unmarshal(data, &got); err != nil {
		return receipt{}, fmt.Errorf("%w (HTTP %d)", ErrUnexpectedAnswer, resp.StatusCode)
	}
	switch {
	case got.OK:
		return got.Receipt, nil
	case got.Error != nil:
		return receipt{}, got.Error
	default:
		return receipt{}, ErrUnexpectedAnswer
	}
}

// hideURL removes the address that net/http adds to its errors. It must not
// reach the logs.
func hideURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}
