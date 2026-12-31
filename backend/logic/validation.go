package logic

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mi991203/SchoolManagement/backend/dao"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func problem(code codes.Code, reason, field string) error {
	s := status.New(code, reason)
	ds := &errdetails.ErrorInfo{Reason: reason, Domain: "school.v1"}
	if field != "" {
		n, _ := s.WithDetails(ds, &errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: reason}}})
		return n.Err()
	}
	n, _ := s.WithDetails(ds)
	return n.Err()
}
func invalid(field string) error { return problem(codes.InvalidArgument, "VALIDATION_FAILED", field) }
func ID(s string) (uint64, error) {
	n, e := strconv.ParseUint(s, 10, 64)
	if e != nil || n == 0 || strconv.FormatUint(n, 10) != s {
		return 0, invalid("id")
	}
	return n, nil
}

var fieldValidator = validator.New()

func validate(kind string, fields map[string]string, create bool) error {
	limits := map[string]int{"name": 100, "code": 64, "address": 255, "grade": 32, "student_no": 64}
	required := map[string][]string{"schools": {"name", "code"}, "classes": {"school_id", "grade", "name", "code"}, "students": {"name", "student_no", "class_id"}}
	if create {
		for _, k := range required[kind] {
			if _, ok := fields[k]; !ok {
				return invalid(k)
			}
		}
	}
	if !create && len(fields) == 0 {
		return invalid("body")
	}
	for k, v := range fields {
		v = strings.TrimSpace(v)
		fields[k] = v
		if k == "school_id" || k == "class_id" {
			if _, e := ID(v); e != nil {
				return invalid(k)
			}
			continue
		}
		max, ok := limits[k]
		if !ok || !utf8.ValidString(v) || utf8.RuneCountInString(v) > max || (k != "address" && fieldValidator.Var(v, "required") != nil) {
			return invalid(k)
		}
	}
	return nil
}
func singular(kind string) string {
	return map[string]string{"schools": "SCHOOL", "classes": "CLASS", "students": "STUDENT"}[kind]
}
func missing(kind string) error { return problem(codes.NotFound, singular(kind)+"_NOT_FOUND", "") }
func convert(err error, kind string) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "request canceled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")
	}
	if dao.IsNotFound(err) {
		return missing(kind)
	}
	if n := dao.MySQLNumber(err); n != 0 {
		switch n {
		case 1062:
			r := map[string]string{"schools": "SCHOOL_CODE_CONFLICT", "classes": "CLASS_CODE_CONFLICT", "students": "STUDENT_NO_CONFLICT"}[kind]
			return problem(codes.AlreadyExists, r, "")
		case 1451:
			return problem(codes.FailedPrecondition, singular(kind)+"_NOT_EMPTY", "")
		case 1452:
			return problem(codes.NotFound, "PARENT_NOT_FOUND", "")
		}
	}
	logrus.WithField("operation", kind).Error("database operation failed")
	return problem(codes.Internal, "INTERNAL_ERROR", "")
}

// pagination validates explicit presence separately from the default values.
func pagination(page, size *int32) (int32, int32, error) {
	p, z := int32(1), int32(20)
	if page != nil {
		p = *page
	}
	if size != nil {
		z = *size
	}
	if p < 1 || z < 1 || z > 100 {
		return p, z, problem(codes.InvalidArgument, "INVALID_PAGINATION", "page")
	}
	return p, z, nil
}
func filterID(value, field string) (uint64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	n, e := ID(value)
	if e != nil {
		return 0, invalid(field)
	}
	return n, nil
}

// Only missing parents become business errors inside transactions. Database
// failures remain intact until DAO retry handling has finished.
func parentError(err error, kind string) error {
	if dao.IsNotFound(err) {
		return missing(kind)
	}
	return err
}
