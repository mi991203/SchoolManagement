package api

import (
	"context"

	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Server) CreateSchool(ctx context.Context, q *pb.CreateSchoolRequest) (*pb.School, error) {
	return s.Logic.CreateSchool(ctx, q)
}
func (s *Server) UpdateSchool(ctx context.Context, q *pb.UpdateSchoolRequest) (*pb.School, error) {
	return s.Logic.UpdateSchool(ctx, q)
}
func (s *Server) GetSchool(ctx context.Context, q *pb.GetSchoolRequest) (*pb.School, error) {
	return s.Logic.GetSchool(ctx, q)
}
func (s *Server) DeleteSchool(ctx context.Context, q *pb.DeleteSchoolRequest) (*emptypb.Empty, error) {
	return s.Logic.DeleteSchool(ctx, q)
}
func (s *Server) ListSchools(ctx context.Context, q *pb.ListSchoolsRequest) (*pb.ListSchoolsResponse, error) {
	return s.Logic.ListSchools(ctx, q)
}
