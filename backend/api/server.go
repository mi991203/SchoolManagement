package api

import (
	"github.com/mi991203/SchoolManagement/backend/logic"
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
)

type Server struct {
	pb.UnimplementedSchoolManagementServiceServer
	Logic *logic.Server
}
