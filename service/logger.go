package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/appengine/v2"
	applog "google.golang.org/appengine/v2/log"
)

// shortcut: GraphQL error text is taken from the first 64KB of the response, raise the cap if a large payload hides errors past that.
const graphqlErrorCapture = 64 << 10

var logOut io.Writer = os.Stderr

type requestMeta struct {
	userID    string
	sessionID string
}

type cloudTrace struct {
	id      string
	span    string
	sampled *bool
}

type logFields struct {
	severity      string
	event         string
	message       string
	method        string
	path          string
	status        int
	graphqlError  bool
	errorMessages []string
	http          *httpRequestLog
}

type entry struct {
	Severity      string            `json:"severity"`
	Message       string            `json:"message"`
	Timestamp     string            `json:"timestamp"`
	Event         string            `json:"event"`
	TranID        string            `json:"tranId,omitempty"`
	Function      string            `json:"function,omitempty"`
	UserID        string            `json:"userId,omitempty"`
	SessionID     string            `json:"sessionId,omitempty"`
	ClientIP      string            `json:"clientIp,omitempty"`
	Auth          string            `json:"auth,omitempty"`
	Operation     string            `json:"operation,omitempty"`
	Queue         string            `json:"queue,omitempty"`
	Method        string            `json:"method,omitempty"`
	Path          string            `json:"path,omitempty"`
	Status        int               `json:"status,omitempty"`
	GraphQLError  bool              `json:"graphqlError,omitempty"`
	ErrorMessages []string          `json:"errorMessages,omitempty"`
	TraceID       string            `json:"traceId,omitempty"`
	Trace         string            `json:"logging.googleapis.com/trace,omitempty"`
	SpanID        string            `json:"logging.googleapis.com/spanId,omitempty"`
	Sampled       *bool             `json:"logging.googleapis.com/trace_sampled,omitempty"`
	Labels        map[string]string `json:"logging.googleapis.com/labels,omitempty"`
	HTTPRequest   *httpRequestLog   `json:"httpRequest,omitempty"`
}

type httpRequestLog struct {
	RequestMethod string `json:"requestMethod"`
	RequestURL    string `json:"requestUrl"`
	Status        int    `json:"status"`
	Latency       string `json:"latency"`
	ResponseSize  string `json:"responseSize"`
	UserAgent     string `json:"userAgent,omitempty"`
	RemoteIP      string `json:"remoteIp,omitempty"`
	Protocol      string `json:"protocol,omitempty"`
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	bytes   int
	capture bool
	body    bytes.Buffer
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	if s.capture && s.body.Len() < graphqlErrorCapture {
		room := graphqlErrorCapture - s.body.Len()
		if len(p) > room {
			s.body.Write(p[:room])
		} else {
			s.body.Write(p)
		}
	}
	n, err := s.ResponseWriter.Write(p)
	s.bytes += n
	return n, err
}

func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

// Logger writes one info line. event is app. The line carries the request's tranId, user, session, client IP, and trace when those are on c.
func Logger(c *ContextDetail, message string) {
	logLine(c, logFields{severity: "INFO", event: "app", message: message})
}

// Event writes one line with a stable event name and a Cloud Logging severity: DEBUG, INFO, WARNING, ERROR, or CRITICAL.
func Event(c *ContextDetail, severity, event, message string) {
	logLine(c, logFields{severity: severity, event: event, message: message})
}

// NoteUser records the user id learned during this request so later lines, including the request log, are keyed by it.
func NoteUser(ctx context.Context, userID string) {
	if meta := requestMetaFrom(ctx); meta != nil && userID != "" {
		meta.userID = userID
	}
}

// NoteSession records the session id learned during this request.
func NoteSession(ctx context.Context, sessionID string) {
	if meta := requestMetaFrom(ctx); meta != nil && sessionID != "" {
		meta.sessionID = sessionID
	}
}

func requestMetaFrom(ctx context.Context) *requestMeta {
	if ctx == nil {
		return nil
	}
	meta, _ := ctx.Value(requestMetaKey).(*requestMeta)
	return meta
}

func logRequest(c *ContextDetail, r *http.Request, rec *statusRecorder, start time.Time) {
	detail := ContextDetail{}
	if c != nil {
		detail = *c
	}
	detail.FunctionName = ""
	status := http.StatusOK
	n := 0
	var errs []string
	if rec != nil {
		if rec.status != 0 {
			status = rec.status
		}
		n = rec.bytes
		if rec.capture {
			errs = graphqlErrorMessages(rec.body.Bytes())
		}
	}
	auth := ""
	if detail.Ctx != nil {
		auth, _ = detail.Ctx.Value(authKey).(string)
	}
	severity := "INFO"
	if status >= 500 {
		severity = "ERROR"
	} else if status >= 400 || auth == "invalid" || len(errs) > 0 {
		severity = "WARNING"
	}
	elapsed := time.Since(start)
	op := ""
	if detail.Ctx != nil {
		op, _ = detail.Ctx.Value(operationKey).(string)
	}
	agent := ""
	proto := ""
	if r != nil {
		agent = clip(r.UserAgent(), 256)
		proto = r.Proto
	}
	logLine(&detail, logFields{
		severity:      severity,
		event:         "http.request",
		message:       requestMessage(r, op, status, elapsed),
		method:        r.Method,
		path:          r.URL.Path,
		status:        status,
		graphqlError:  len(errs) > 0,
		errorMessages: errs,
		http: &httpRequestLog{
			RequestMethod: r.Method,
			RequestURL:    requestURL(r),
			Status:        status,
			Latency:       latencySeconds(elapsed),
			ResponseSize:  strconv.Itoa(n),
			UserAgent:     agent,
			RemoteIP:      clientIP(r),
			Protocol:      proto,
		},
	})
}

func logLine(c *ContextDetail, f logFields) {
	id := identity(c)
	event := eventName(f.event)
	message := clip(strings.TrimSpace(f.message), 2000)
	if message == "" {
		message = event
	}
	labels := map[string]string{
		"component": "govig",
		"event":     event,
	}
	if id.auth != "" {
		labels["auth"] = clip(id.auth, 64)
	}
	if id.operation != "" {
		labels["operation"] = id.operation
	}
	if id.queue != "" {
		labels["queue"] = clip(id.queue, 64)
	}
	e := entry{
		Severity:      canonicalSeverity(f.severity),
		Message:       message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
		Event:         event,
		TranID:        id.tranID,
		Function:      id.function,
		UserID:        id.userID,
		SessionID:     id.sessionID,
		ClientIP:      id.clientIP,
		Auth:          id.auth,
		Operation:     id.operation,
		Queue:         id.queue,
		Method:        f.method,
		Path:          f.path,
		Status:        f.status,
		GraphQLError:  f.graphqlError,
		ErrorMessages: f.errorMessages,
		Labels:        labels,
		HTTPRequest:   f.http,
	}
	if id.trace.id != "" {
		e.TraceID = id.trace.id
		if p := loggingProject(); p != "" {
			e.Trace = "projects/" + p + "/traces/" + id.trace.id
		}
		e.SpanID = id.trace.span
		e.Sampled = id.trace.sampled
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	var ctx context.Context
	if c != nil {
		ctx = c.Ctx
	}
	emit(ctx, b)
}

type idFields struct {
	tranID    string
	function  string
	userID    string
	sessionID string
	clientIP  string
	auth      string
	operation string
	queue     string
	trace     cloudTrace
}

func identity(c *ContextDetail) idFields {
	var id idFields
	if c == nil {
		return id
	}
	id.tranID = c.TranID
	id.function = c.FunctionName
	if c.Ctx == nil {
		return id
	}
	if id.tranID == "" {
		id.tranID = GetTranID(c.Ctx)
	}
	id.userID = GetUserId(c.Ctx)
	id.sessionID = GetSessionID(c.Ctx)
	if ip, ok := c.Ctx.Value(UserIPKey).(string); ok {
		id.clientIP = ip
	}
	if auth, ok := c.Ctx.Value(authKey).(string); ok {
		id.auth = auth
	}
	if op, ok := c.Ctx.Value(operationKey).(string); ok {
		id.operation = op
	}
	if q, ok := c.Ctx.Value(queueKey).(string); ok {
		id.queue = q
	}
	if tr, ok := c.Ctx.Value(cloudTraceKey).(cloudTrace); ok {
		id.trace = tr
	}
	if meta := requestMetaFrom(c.Ctx); meta != nil {
		if meta.userID != "" {
			id.userID = meta.userID
		}
		if meta.sessionID != "" {
			id.sessionID = meta.sessionID
		}
	}
	return id
}

func emit(ctx context.Context, line []byte) {
	if ctx != nil && appengine.IsAppEngine() && appEngineLog(ctx, line) {
		return
	}
	fmt.Fprintf(logOut, "%s\n", line)
}

// App Engine's logger panics when ctx is not its request context. The JSON line still goes to stderr.
func appEngineLog(ctx context.Context, line []byte) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	applog.Infof(ctx, "%s", line)
	return true
}

func canonicalSeverity(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL":
		return strings.ToUpper(strings.TrimSpace(s))
	default:
		return "INFO"
	}
}

func eventName(s string) string {
	s = clip(strings.TrimSpace(s), 64)
	if s == "" {
		return "app"
	}
	return s
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	i := n
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return s[:i]
}

func requestMessage(r *http.Request, operation string, status int, d time.Duration) string {
	if r == nil {
		return "request"
	}
	if operation != "" {
		return fmt.Sprintf("%s %s %s %d %dms", r.Method, r.URL.Path, operation, status, d.Milliseconds())
	}
	return fmt.Sprintf("%s %s %d %dms", r.Method, r.URL.Path, status, d.Milliseconds())
}

func requestURL(r *http.Request) string {
	if r == nil {
		return ""
	}
	// Query strings are omitted: a reset or invite link can put a token there.
	if base := publicBaseURL(r); base != "" {
		return base + r.URL.Path
	}
	return r.URL.Path
}

func latencySeconds(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return strconv.FormatFloat(d.Seconds(), 'f', 6, 64) + "s"
}

func loggingProject() string {
	for _, key := range []string{"GOOGLE_CLOUD_PROJECT", "GCLOUD_PROJECT"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

var (
	traceHeaderRe  = regexp.MustCompile(`^([0-9a-fA-F]+)/([0-9]+)(?:;o=([01]))?`)
	namedOperation = regexp.MustCompile(`(?:query|mutation|subscription)\s+([_A-Za-z][_0-9A-Za-z]{0,63})`)
)

func cloudTraceOf(r *http.Request) (cloudTrace, bool) {
	m := traceHeaderRe.FindStringSubmatch(strings.TrimSpace(r.Header.Get("X-Cloud-Trace-Context")))
	if len(m) < 3 || m[1] == "" {
		return cloudTrace{}, false
	}
	tr := cloudTrace{id: m[1]}
	if span, err := strconv.ParseUint(m[2], 10, 64); err == nil {
		tr.span = fmt.Sprintf("%016x", span)
	}
	if len(m) >= 4 && m[3] != "" {
		sampled := m[3] == "1"
		tr.sampled = &sampled
	}
	return tr, true
}

func graphqlOperation(r *http.Request) string {
	if r == nil || r.URL.Path != "/graphql" || r.Body == nil || r.Method == http.MethodGet || r.Method == http.MethodOptions {
		return ""
	}
	body, err := readAndRestoreBody(r)
	if err != nil || len(body) == 0 {
		return ""
	}
	return operationName(body)
}

func readAndRestoreBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	return body, err
}

func operationName(body []byte) string {
	// The operation name is logged. The query text and variables are not: they can hold a password.
	parsed := body
	if len(parsed) > 1<<20 {
		parsed = parsed[:1<<20]
	}
	var payload struct {
		OperationName string `json:"operationName"`
		Query         string `json:"query"`
	}
	if json.Unmarshal(parsed, &payload) != nil {
		return ""
	}
	if name := safeOperation(payload.OperationName); name != "" {
		return name
	}
	return safeOperation(operationFromQuery(payload.Query))
}

func operationFromQuery(query string) string {
	m := namedOperation.FindStringSubmatch(query)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func safeOperation(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return ""
	}
	for i, r := range name {
		switch {
		case r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
		case i > 0 && r >= '0' && r <= '9':
		default:
			return ""
		}
	}
	return name
}

func graphqlErrorMessages(body []byte) []string {
	if len(body) == 0 {
		return nil
	}
	var payload struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal(body, &payload) != nil || len(payload.Errors) == 0 {
		return nil
	}
	var out []string
	for _, e := range payload.Errors {
		msg := clip(strings.TrimSpace(e.Message), 200)
		if msg == "" {
			continue
		}
		out = append(out, msg)
		if len(out) == 5 {
			break
		}
	}
	return out
}
