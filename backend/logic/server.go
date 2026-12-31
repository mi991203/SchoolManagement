package logic

import (
	"github.com/mi991203/SchoolManagement/backend/dao"

	"google.golang.org/protobuf/proto"
)

type Server struct{ DB *dao.DB }

func unknown(m proto.Message) error {
	if len(m.ProtoReflect().GetUnknown()) > 0 {
		return invalid("unknown")
	}
	return nil
}
