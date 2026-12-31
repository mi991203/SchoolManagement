package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"github.com/sirupsen/logrus"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type strictJSON struct{ runtime.JSONPb }
type decoder struct {
	r io.Reader
	j *strictJSON
}

func (j *strictJSON) NewDecoder(r io.Reader) runtime.Decoder { return &decoder{r: r, j: j} }
func invalidField(field, message string) error {
	st, _ := status.New(codes.InvalidArgument, message).WithDetails(&errdetails.ErrorInfo{Domain: "school.v1", Reason: "VALIDATION_FAILED"}, &errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: message}}})
	return st.Err()
}

func (d *decoder) Decode(v interface{}) error {
	b, e := io.ReadAll(io.LimitReader(d.r, 1048577))
	if e != nil {
		return e
	}
	if len(b) > 1048576 {
		return status.Error(codes.InvalidArgument, "request too large")
	}
	var obj map[string]json.RawMessage
	if e = json.Unmarshal(b, &obj); e != nil || obj == nil {
		return status.Error(codes.InvalidArgument, "invalid JSON object")
	}
	m, ok := v.(proto.Message)
	if !ok {
		return status.Error(codes.InvalidArgument, "invalid request")
	}
	fields := m.ProtoReflect().Descriptor().Fields()
	for k, value := range obj {
		if k == "id" || fields.ByName(protoreflect.Name(k)) == nil || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return invalidField(k, "unknown, read-only or null field")
		}
	}
	return d.j.Unmarshal(b, v)
}
func ErrorHandler(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	s := status.Convert(err)
	code := runtime.HTTPStatusFromCode(s.Code())
	if s.Code() == codes.FailedPrecondition {
		code = 409
	}
	reason := "VALIDATION_FAILED"
	message := s.Message()
	fields := []map[string]string{}
	if s.Code() == codes.Internal || s.Code() == codes.Unknown {
		code = 500
		reason = "INTERNAL_ERROR"
		message = "internal service error"
	}
	for _, d := range s.Details() {
		switch x := d.(type) {
		case *errdetails.ErrorInfo:
			reason = x.Reason
		case *errdetails.BadRequest:
			for _, f := range x.FieldViolations {
				fields = append(fields, map[string]string{"field": f.Field, "message": f.Description})
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"reason": reason, "message": message, "fields": fields}})
}

type capture struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (c *capture) Header() http.Header { return c.header }
func (c *capture) WriteHeader(n int) {
	if c.status == 0 {
		c.status = n
	}
}
func (c *capture) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.status = 200
	}
	return c.body.Write(b)
}

var requestSequence atomic.Uint64

func HTTP(ctx context.Context, s pb.SchoolManagementServiceServer) (http.Handler, error) {
	j := &strictJSON{runtime.JSONPb{MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}, UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: false}}}
	mux := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, j), runtime.WithErrorHandler(ErrorHandler))
	if e := pb.RegisterSchoolManagementServiceHandlerServer(ctx, mux, s); e != nil {
		return nil, e
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := strconv.FormatInt(start.UnixNano(), 36) + "-" + strconv.FormatUint(requestSequence.Add(1), 36)
		w.Header().Set("X-Request-ID", requestID)
		defer func() {
			logrus.WithFields(logrus.Fields{"request_id": requestID, "method": r.Method, "duration_ms": time.Since(start).Milliseconds()}).Info("request completed")
		}()
		// Gateway supports nested query syntax; this API accepts only the documented flat keys.
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		allowed := map[string]bool{}
		if len(parts) == 3 && r.Method == "GET" {
			for _, k := range []string{"page", "page_size"} {
				allowed[k] = true
			}
			switch parts[2] {
			case "schools":
				allowed["name"] = true
			case "classes":
				allowed["school_id"] = true
				allowed["grade"] = true
			case "students":
				for _, k := range []string{"school_id", "class_id", "name", "student_no"} {
					allowed[k] = true
				}
			}
		}
		query, e := url.ParseQuery(r.URL.RawQuery)
		if e != nil {
			ErrorHandler(r.Context(), mux, j, w, r, status.Error(codes.InvalidArgument, "invalid query"))
			return
		}
		for k, v := range query {
			if !allowed[k] || len(v) != 1 {
				ErrorHandler(r.Context(), mux, j, w, r, status.Error(codes.InvalidArgument, "unknown or repeated query parameter"))
				return
			}
		}
		c := &capture{header: make(http.Header)}
		mux.ServeHTTP(c, r)
		for k, v := range c.header {
			w.Header()[k] = v
		}
		n := c.status
		if n == 0 {
			n = 200
		}
		if n >= 200 && n < 300 {
			if r.Method == "POST" {
				n = 201
			}
			if r.Method == "DELETE" {
				w.Header().Del("Content-Length")
				w.Header().Del("Content-Type")
				w.WriteHeader(204)
				return
			}
		}
		w.WriteHeader(n)
		_, _ = w.Write(c.body.Bytes())
	}), nil
}
