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

func (s *Server) CreateClass(ctx context.Context, q *pb.CreateClassRequest) (*pb.Class, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	f["school_id"] = q.GetSchoolId()
	f["grade"] = q.GetGrade()
	f["name"] = q.GetName()
	f["code"] = q.GetCode()
	r, e := s.createClass(ctx, f)
	if e != nil {
		return nil, e
	}
	return serializer.Class(r.ID, r.CreatedAt, r.UpdatedAt, r.SchoolID, r.Grade, r.Name, r.Code), nil
}
func (s *Server) UpdateClass(ctx context.Context, q *pb.UpdateClassRequest) (*pb.Class, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	if q.SchoolId != nil {
		f["school_id"] = q.GetSchoolId()
	}
	if q.Grade != nil {
		f["grade"] = q.GetGrade()
	}
	if q.Name != nil {
		f["name"] = q.GetName()
	}
	if q.Code != nil {
		f["code"] = q.GetCode()
	}
	r, e := s.updateClass(ctx, q.Id, f)
	if e != nil {
		return nil, e
	}
	return serializer.Class(r.ID, r.CreatedAt, r.UpdatedAt, r.SchoolID, r.Grade, r.Name, r.Code), nil
}
func (s *Server) GetClass(ctx context.Context, q *pb.GetClassRequest) (*pb.Class, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	r, e := s.getClass(ctx, q.Id)
	if e != nil {
		return nil, e
	}
	return serializer.Class(r.ID, r.CreatedAt, r.UpdatedAt, r.SchoolID, r.Grade, r.Name, r.Code), nil
}
func (s *Server) DeleteClass(ctx context.Context, q *pb.DeleteClassRequest) (*emptypb.Empty, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	e := s.deleteClass(ctx, q.Id)
	return &emptypb.Empty{}, e
}
func (s *Server) ListClasses(ctx context.Context, q *pb.ListClassesRequest) (*pb.ListClassesResponse, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	rows, total, page, size, e := s.listClass(ctx, q)
	if e != nil {
		return nil, e
	}
	o := &pb.ListClassesResponse{Items: []*pb.Class{}, Total: total, Page: page, PageSize: size}
	for _, r := range rows {
		o.Items = append(o.Items, serializer.Class(r.ID, r.CreatedAt, r.UpdatedAt, r.SchoolID, r.Grade, r.Name, r.Code))
	}
	return o, nil
}

func (s *Server) createClass(ctx context.Context, f map[string]string) (model.Class, error) {
	if e := validate("classes", f, true); e != nil {
		return model.Class{}, e
	}
	var r model.Class
	e := dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		schoolID, _ := ID(f["school_id"])
		var school model.School
		if e := dao.NewSchoolDAO(tx).Scopes(dao.ByID(schoolID), dao.ForUpdate).Take(&school).Error; e != nil {
			return parentError(e, "schools")
		}
		r = model.Class{SchoolID: schoolID, Grade: f["grade"], Name: f["name"], Code: f["code"]}
		return dao.NewClassDAO(tx).Create(&r).Error
	})
	return r, convert(e, "classes")
}
func (s *Server) getClass(ctx context.Context, id string) (model.Class, error) {
	var r model.Class
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	e = dao.NewClassDAO(s.DB.WithContext(ctx)).Scopes(dao.ByID(n)).Take(&r).Error
	return r, convert(e, "classes")
}
func (s *Server) updateClass(ctx context.Context, id string, f map[string]string) (model.Class, error) {
	var r model.Class
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	if e = validate("classes", f, false); e != nil {
		return r, e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewClassDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}
		values := map[string]any{}
		for k, v := range f {
			values[k] = v
		}
		if v, ok := f["school_id"]; ok {
			schoolID, _ := ID(v)
			if schoolID != r.SchoolID {
				return problem(codes.FailedPrecondition, "CLASS_SCHOOL_IMMUTABLE", "")
			}
			delete(values, "school_id")
		}
		if e := d.Scopes(dao.ByID(n)).Updates(values).Error; e != nil {
			return e
		}
		return d.Scopes(dao.ByID(n)).Take(&r).Error
	})
	return r, convert(e, "classes")
}
func (s *Server) deleteClass(ctx context.Context, id string) error {
	n, e := ID(id)
	if e != nil {
		return e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		var r model.Class
		d := dao.NewClassDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}
		var count int64
		if e := dao.NewStudentDAO(tx).Scopes(dao.StudentClass(n)).Count(&count).Error; e != nil {
			return e
		}
		if count > 0 {
			return problem(codes.FailedPrecondition, "CLASS_NOT_EMPTY", "")
		}
		return d.Delete(&r).Error
	})
	return parentError(e, "classes")
}
func (s *Server) listClass(ctx context.Context, q *pb.ListClassesRequest) ([]model.Class, int64, int32, int32, error) {
	p, z, e := pagination(q.Page, q.PageSize)
	if e != nil {
		return nil, 0, p, z, e
	}
	schoolID, e := filterID(q.GetSchoolId(), "school_id")
	if e != nil {
		return nil, 0, p, z, e
	}
	rows := []model.Class{}
	var total int64
	e = dao.Snapshot(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewClassDAO(tx).Scopes(dao.ClassSchool(schoolID), dao.ClassGrade(strings.TrimSpace(q.GetGrade())))
		if e := d.Count(&total).Error; e != nil {
			return e
		}
		return d.Scopes(dao.Page(p, z)).Find(&rows).Error
	})
	return rows, total, p, z, convert(e, "classes")
}
