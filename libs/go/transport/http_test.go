package transport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type fake struct {
	pb.UnimplementedSchoolManagementServiceServer
}

func (fake) CreateSchool(_ context.Context, r *pb.CreateSchoolRequest) (*pb.School, error) {
	return &pb.School{Id: "9007199254740993", Name: r.Name, Code: r.Code}, nil
}
func (fake) DeleteSchool(context.Context, *pb.DeleteSchoolRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (fake) GetSchool(_ context.Context, r *pb.GetSchoolRequest) (*pb.School, error) {
	if r.Id == "500" {
		return nil, status.Error(codes.Internal, "password=secret SQL")
	}
	s := status.New(codes.FailedPrecondition, "school has classes")
	s, _ = s.WithDetails(&errdetails.ErrorInfo{Domain: "school.v1", Reason: "SCHOOL_NOT_EMPTY"})
	return nil, s.Err()
}
func TestHTTPContract(t *testing.T) {
	h, e := HTTP(t.Context(), fake{})
	if e != nil {
		t.Fatal(e)
	}
	for _, tt := range []struct {
		method, path, body string
		want               int
		contains           string
	}{
		{"POST", "schools", `{"name":"学校","code":"001"}`, 201, `"id":"9007199254740993"`},
		{"DELETE", "schools/1", "", 204, ""},
		{"GET", "schools/1", "", 409, "SCHOOL_NOT_EMPTY"},
		{"GET", "schools/500", "", 500, "INTERNAL_ERROR"},
		{"POST", "schools", `{"id":"1","name":"x","code":"x"}`, 400, "VALIDATION_FAILED"},
		{"POST", "schools", `{"name":null,"code":"x"}`, 400, "VALIDATION_FAILED"},
		{"POST", "schools", `{"unknown":"x"}`, 400, "VALIDATION_FAILED"},
		{"POST", "schools", `[]`, 400, "VALIDATION_FAILED"},
		{"POST", "schools", `{"name":"x"} {}`, 400, "VALIDATION_FAILED"},
		{"POST", "schools", `{`, 400, "VALIDATION_FAILED"},
		{"PATCH", "schools/1", `{"id":"2","name":"x"}`, 400, "VALIDATION_FAILED"},
		{"GET", "schools?created_at=x", "", 400, "VALIDATION_FAILED"},
		{"GET", "schools?page=1&page=2", "", 400, "VALIDATION_FAILED"},
		{"GET", "schools?name=%zz", "", 400, "VALIDATION_FAILED"},
	} {
		t.Run(tt.method+tt.path+tt.body, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/api/v1/"+tt.path, strings.NewReader(tt.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			resp := w.Result()
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want || !strings.Contains(string(b), tt.contains) || strings.Contains(string(b), "secret") {
				t.Fatalf("got %d %s", resp.StatusCode, b)
			}
			if tt.want == http.StatusNoContent && len(b) != 0 {
				t.Fatal(string(b))
			}
		})
	}
}
