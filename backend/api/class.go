package api

import (
	"context"

	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Server) CreateClass(ctx context.Context, q *pb.CreateClassRequest) (*pb.Class, error) {
	return s.Logic.CreateClass(ctx, q)
}
func (s *Server) UpdateClass(ctx context.Context, q *pb.UpdateClassRequest) (*pb.Class, error) {
	return s.Logic.UpdateClass(ctx, q)
}
func (s *Server) GetClass(ctx context.Context, q *pb.GetClassRequest) (*pb.Class, error) {
	return s.Logic.GetClass(ctx, q)
}
func (s *Server) DeleteClass(ctx context.Context, q *pb.DeleteClassRequest) (*emptypb.Empty, error) {
	return s.Logic.DeleteClass(ctx, q)
}
func (s *Server) ListClasses(ctx context.Context, q *pb.ListClassesRequest) (*pb.ListClassesResponse, error) {
	return s.Logic.ListClasses(ctx, q)
}
