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

func (s *Server) CreateStudent(ctx context.Context, q *pb.CreateStudentRequest) (*pb.Student, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	f["name"] = q.GetName()
	f["student_no"] = q.GetStudentNo()
	f["class_id"] = q.GetClassId()
	r, e := s.createStudent(ctx, f)
	if e != nil {
		return nil, e
	}
	return serializer.Student(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.StudentNo, r.ClassID, r.SchoolID), nil
}
func (s *Server) UpdateStudent(ctx context.Context, q *pb.UpdateStudentRequest) (*pb.Student, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	f := map[string]string{}
	if q.Name != nil {
		f["name"] = q.GetName()
	}
	if q.StudentNo != nil {
		f["student_no"] = q.GetStudentNo()
	}
	if q.ClassId != nil {
		f["class_id"] = q.GetClassId()
	}
	r, e := s.updateStudent(ctx, q.Id, f)
	if e != nil {
		return nil, e
	}
	return serializer.Student(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.StudentNo, r.ClassID, r.SchoolID), nil
}
func (s *Server) GetStudent(ctx context.Context, q *pb.GetStudentRequest) (*pb.Student, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	r, e := s.getStudent(ctx, q.Id)
	if e != nil {
		return nil, e
	}
	return serializer.Student(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.StudentNo, r.ClassID, r.SchoolID), nil
}
func (s *Server) DeleteStudent(ctx context.Context, q *pb.DeleteStudentRequest) (*emptypb.Empty, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	e := s.deleteStudent(ctx, q.Id)
	return &emptypb.Empty{}, e
}
func (s *Server) ListStudents(ctx context.Context, q *pb.ListStudentsRequest) (*pb.ListStudentsResponse, error) {
	if e := unknown(q); e != nil {
		return nil, e
	}
	rows, total, page, size, e := s.listStudent(ctx, q)
	if e != nil {
		return nil, e
	}
	o := &pb.ListStudentsResponse{Items: []*pb.Student{}, Total: total, Page: page, PageSize: size}
	for _, r := range rows {
		o.Items = append(o.Items, serializer.Student(r.ID, r.CreatedAt, r.UpdatedAt, r.Name, r.StudentNo, r.ClassID, r.SchoolID))
	}
	return o, nil
}
func (s *Server) createStudent(ctx context.Context, f map[string]string) (model.Student, error) {
	if e := validate("students", f, true); e != nil {
		return model.Student{}, e
	}
	var r model.Student
	e := dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		classID, _ := ID(f["class_id"])
		var class model.Class
		if e := dao.NewClassDAO(tx).Scopes(dao.ByID(classID), dao.ForUpdate).Take(&class).Error; e != nil {
			return parentError(e, "classes")
		}
		r = model.Student{SchoolID: class.SchoolID, ClassID: classID, Name: f["name"], StudentNo: f["student_no"]}
		return dao.NewStudentDAO(tx).Create(&r).Error
	})
	return r, convert(e, "students")
}
func (s *Server) getStudent(ctx context.Context, id string) (model.Student, error) {
	var r model.Student
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	e = dao.NewStudentDAO(s.DB.WithContext(ctx)).Scopes(dao.ByID(n)).Take(&r).Error
	return r, convert(e, "students")
}
func (s *Server) updateStudent(ctx context.Context, id string, f map[string]string) (model.Student, error) {
	var r model.Student
	n, e := ID(id)
	if e != nil {
		return r, e
	}
	if e = validate("students", f, false); e != nil {
		return r, e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewStudentDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}
		values := map[string]any{}
		for k, v := range f {
			values[k] = v
		}
		if v, ok := f["class_id"]; ok {
			classID, _ := ID(v)
			var class model.Class
			if e := dao.NewClassDAO(tx).Scopes(dao.ByID(classID), dao.ForUpdate).Take(&class).Error; e != nil {
				return parentError(e, "classes")
			}
			if class.SchoolID != r.SchoolID {
				return problem(codes.FailedPrecondition, "CROSS_SCHOOL_TRANSFER", "")
			}
		}
		if e := d.Scopes(dao.ByID(n)).Updates(values).Error; e != nil {
			return e
		}
		return d.Scopes(dao.ByID(n)).Take(&r).Error
	})
	return r, convert(e, "students")
}
func (s *Server) deleteStudent(ctx context.Context, id string) error {
	n, e := ID(id)
	if e != nil {
		return e
	}
	e = dao.Transaction(ctx, s.DB, func(tx *dao.DB) error {
		var r model.Student
		d := dao.NewStudentDAO(tx)
		if e := d.Scopes(dao.ByID(n), dao.ForUpdate).Take(&r).Error; e != nil {
			return e
		}

		return d.Delete(&r).Error
	})
	return convert(e, "students")
}
func (s *Server) listStudent(ctx context.Context, q *pb.ListStudentsRequest) ([]model.Student, int64, int32, int32, error) {
	p, z, e := pagination(q.Page, q.PageSize)
	if e != nil {
		return nil, 0, p, z, e
	}
	schoolID, e := filterID(q.GetSchoolId(), "school_id")
	if e != nil {
		return nil, 0, p, z, e
	}
	classID, e := filterID(q.GetClassId(), "class_id")
	if e != nil {
		return nil, 0, p, z, e
	}
	rows := []model.Student{}
	var total int64
	e = dao.Snapshot(ctx, s.DB, func(tx *dao.DB) error {
		d := dao.NewStudentDAO(tx).Scopes(dao.StudentSchool(schoolID), dao.StudentClass(classID), dao.StudentName(strings.TrimSpace(q.GetName())), dao.StudentNumber(strings.TrimSpace(q.GetStudentNo())))
		if e := d.Count(&total).Error; e != nil {
			return e
		}
		return d.Scopes(dao.Page(p, z)).Find(&rows).Error
	})
	return rows, total, p, z, convert(e, "students")
}
