package api

import (
	"context"

	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Server) CreateStudent(ctx context.Context, q *pb.CreateStudentRequest) (*pb.Student, error) {
	return s.Logic.CreateStudent(ctx, q)
}
func (s *Server) UpdateStudent(ctx context.Context, q *pb.UpdateStudentRequest) (*pb.Student, error) {
	return s.Logic.UpdateStudent(ctx, q)
}
func (s *Server) GetStudent(ctx context.Context, q *pb.GetStudentRequest) (*pb.Student, error) {
	return s.Logic.GetStudent(ctx, q)
}
func (s *Server) DeleteStudent(ctx context.Context, q *pb.DeleteStudentRequest) (*emptypb.Empty, error) {
	return s.Logic.DeleteStudent(ctx, q)
}
func (s *Server) ListStudents(ctx context.Context, q *pb.ListStudentsRequest) (*pb.ListStudentsResponse, error) {
	return s.Logic.ListStudents(ctx, q)
}
