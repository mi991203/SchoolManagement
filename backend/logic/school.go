package logic

import (
	"context"
	"strings"

	"github.com/mi991203/SchoolManagement/backend/dao"
	"github.com/mi991203/SchoolManagement/backend/model"
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"github.com/mi991203/SchoolManagement/backend/serializer"

	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Server) CreateSchool(ctx context.Context, q *pb.CreateSchoolRequest) (*pb.School, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	f["name"] = q.GetName()
	f["code"] = q.GetCode()
	f["address"] = q.GetAddress()
	r, e := s.createSchool(ctx, f)
	if e != nil {
		return nil, e
	}
	return serializer.School(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.Code, r.Address), nil
}
func (s *Server) UpdateSchool(ctx context.Context, q *pb.UpdateSchoolRequest) (*pb.School, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	if q.Name != nil {
		f["name"] = q.GetName()
	}
	if q.Code != nil {
		f["code"] = q.GetCode()
	}
	if q.Address != nil {
		f["address"] = q.GetAddress()
	}
	r, e := s.updateSchool(ctx, q.Id, f)
	if e != nil {
		return nil, e
	}
	return serializer.School(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.Code, r.Address), nil
}
func (s *Server) GetSchool(ctx context.Context, q *pb.GetSchoolRequest) (*pb.School, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	r, e := s.getSchool(ctx, q.Id)
	if e != nil {
		return nil, e
	}
	return serializer.School(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.Code, r.Address), nil
}
func (s *Server) DeleteSchool(ctx context.Context, q *pb.DeleteSchoolRequest) (*emptypb.Empty, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	e := s.deleteSchool(ctx, q.Id)
	return &emptypb.Empty{}, e
}
func (s *Server) ListSchools(ctx context.Context, q *pb.ListSchoolsRequest) (*pb.ListSchoolsResponse, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	rows, total, page, size, e := s.listSchool(ctx, q)
	if e != nil {
		return nil, e
	}
	o := &pb.ListSchoolsResponse{Items: []*pb.School{}, Total: total, Page: page, PageSize: size}
	for _, r := range rows {
		o.Items = append(o.Items, serializer.School(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.Code, r.Address))
	}
	return o, nil
}

func (s *Server) createSchool(ctx context.Context, f map[string]string) (model.School, error) {
	if e := validate("schools", f, true); e != nil {
		return model.School{}, e
	}
	var r model.School
	e := dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		r = model.School{Name: f["name"], Code: f["code"], Address: f["address"]}
		return dao.NewSchoolDAO(tx).Create(&r).Error
	})
	return r, convert(e, "schools")
}
func (s *Server) getSchool(ctx context.Context, id string) (model.School, error) {
	var r model.School
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	e = dao.NewSchoolDAO(s.DB.WithContext(ctx)).Scopes(dao.ByID(n)).Take(&r).Error
	return r, convert(e, "schools")
}
func (s *Server) updateSchool(ctx context.Context, id string, f map[string]string) (model.School, error) {
	var r model.School
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	if e = validate("schools", f, false); e != nil {
		return r, e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewSchoolDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}
		values := map[string]any{}
		for k, v := range f {
			values[k] = v
		}

		if e := d.Scopes(dao.ByID(n)).Updates(values).Error; e != nil {
			return e
		}
		return d.Scopes(dao.ByID(n)).Take(&r).Error
	})
	return r, convert(e, "schools")
}
func (s *Server) deleteSchool(ctx context.Context, id string) error {
	n, e := ID(id)
	if e != nil {
		return e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		var r model.School
		d := dao.NewSchoolDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}
		var count int64
		if e := dao.NewClassDAO(tx).Scopes(dao.ClassSchool(n)).Count(&count).Error; e != nil {
			return e
		}
		if count > 0 {
			return problem(codes.FailedPrecondition, "SCHOOL_NOT_EMPTY", "")
		}
		return d.Delete(&r).Error
	})
	return convert(e, "schools")
}
func (s *Server) listSchool(ctx context.Context, q *pb.ListSchoolsRequest) ([]model.School, int64, int32, int32, error) {
	p, z, e := pagination(q.Page, q.PageSize)
	if e != nil {
		return nil, 0, p, z, e
	}

	rows := []model.School{}
	var total int64
	e = dao.Snapshot(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewSchoolDAO(tx).Scopes(dao.SchoolName(strings.TrimSpace(q.GetName())))
		if e := d.Count(&total).Error; e != nil {
			return e
		}
		return d.Scopes(dao.Page(p, z)).Find(&rows).Error
	})
	return rows, total, p, z, convert(e, "schools")
}
