package logic

import (
	"errors"
	"strings"
	"testing"

	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"

	driver "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestID(t *testing.T) {
	for _, s := range []string{"", "0", "-1", "01", " 1", "18446744073709551616", "1.0"} {
		if _, e := ID(s); status.Code(e) != codes.InvalidArgument {
			t.Fatalf("accepted %q", s)
		}
	}
	for _, s := range []string{"1", "18446744073709551615"} {
		if _, e := ID(s); e != nil {
			t.Fatal(e)
		}
	}
}
func TestValidation(t *testing.T) {
	f := map[string]string{"name": " 张三 ", "student_no": " 001 ", "class_id": "1"}
	if e := validate("students", f, true); e != nil {
		t.Fatal(e)
	}
	if f["name"] != "张三" || f["student_no"] != "001" {
		t.Fatal(f)
	}
	for _, f := range []map[string]string{{}, {"name": " "}, {"name": strings.Repeat("学", 101)}, {"student_no": ""}, {"class_id": "0"}, {"unexpected": "x"}} {
		if e := validate("students", f, false); e == nil {
			t.Fatalf("accepted %#v", f)
		}
	}
	if e := validate("schools", map[string]string{"address": ""}, false); e != nil {
		t.Fatal(e)
	}
	if e := validate("schools", map[string]string{"name": strings.Repeat("学", 100), "code": "001"}, true); e != nil {
		t.Fatal(e)
	}
}
func TestDBError(t *testing.T) {
	for _, tt := range []struct {
		n uint16
		c codes.Code
	}{{1062, codes.AlreadyExists}, {1451, codes.FailedPrecondition}, {1452, codes.NotFound}, {1213, codes.Internal}} {
		if e := convert(&driver.MySQLError{Number: tt.n, Message: "secret SQL"}, "students"); status.Code(e) != tt.c || strings.Contains(e.Error(), "secret") {
			t.Fatal(e)
		}
	}
}
func TestPaginationRejectedWithoutDatabase(t *testing.T) {
	s := &Server{}
	for _, pair := range [][2]int32{{0, 20}, {1, 0}, {-1, 1}, {1, 101}} {
		_, e := s.ListSchools(t.Context(), &pb.ListSchoolsRequest{Page: &pair[0], PageSize: &pair[1]})
		if status.Code(e) != codes.InvalidArgument {
			t.Fatal(e)
		}
	}
}

// Parent lookups must not mask retryable database failures before the
// transaction runner can inspect the original driver error.
func TestParentErrorPreservesDatabaseFailure(t *testing.T) {
	for _, n := range []uint16{1213, 1205, 1062} {
		original := &driver.MySQLError{Number: n, Message: "private database detail"}
		if got := parentError(original, "classes"); !errors.Is(got, original) {
			t.Fatalf("driver error %d was replaced before transaction handling", n)
		}
	}
}
