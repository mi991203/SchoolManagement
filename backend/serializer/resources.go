package serializer

import (
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"strconv"
	"time"
)

func number(n uint64) string { return strconv.FormatUint(n, 10) }
func School(ID uint64, CreatedAt time.Time, UpdatedAt time.Time, Name string, Code string, Address string) *pb.School {
	return &pb.School{Id: number(ID), CreatedAt: CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: UpdatedAt.UTC().Format(time.RFC3339Nano), Name: Name, Code: Code, Address: Address}
}
func Class(ID uint64, CreatedAt time.Time, UpdatedAt time.Time, SchoolID uint64, Grade string, Name string, Code string) *pb.Class {
	return &pb.Class{Id: number(ID), CreatedAt: CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: UpdatedAt.UTC().Format(time.RFC3339Nano), SchoolId: number(SchoolID), Grade: Grade, Name: Name, Code: Code}
}
func Student(ID uint64, CreatedAt time.Time, UpdatedAt time.Time, Name string, StudentNo string, ClassID uint64, SchoolID uint64) *pb.Student {
	return &pb.Student{Id: number(ID), CreatedAt: CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: UpdatedAt.UTC().Format(time.RFC3339Nano), Name: Name, StudentNo: StudentNo, ClassId: number(ClassID), SchoolId: number(SchoolID)}
}
