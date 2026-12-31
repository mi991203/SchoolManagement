package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	mysql "github.com/go-sql-driver/mysql"
	"github.com/mi991203/SchoolManagement/backend/api"
	database "github.com/mi991203/SchoolManagement/backend/dao"
	service "github.com/mi991203/SchoolManagement/backend/logic"
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"github.com/mi991203/SchoolManagement/libs/go/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestMySQLDualEntry(t *testing.T) {
	dsn := os.Getenv("SCHOOL_TEST_DSN")
	if dsn == "" {
		t.Skip("SCHOOL_TEST_DSN required: real MySQL integration not executed")
	}
	cfg, e := mysql.ParseDSN(dsn)
	if e != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatal("dedicated database name must end in _test; this suite destroys its tables")
	}
	db, e := database.Open(dsn)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := db.DB()
	defer raw.Close()
	ctx := t.Context()
	if e = database.Migrate(ctx, db, true); e != nil {
		t.Fatal(e)
	}
	if e = database.Migrate(ctx, db, false); e != nil {
		t.Fatal(e)
	}
	if e = database.Migrate(ctx, db, false); e != nil {
		t.Fatal(e)
	}
	if e = database.Check(db); e != nil {
		t.Fatal(e)
	}
	srv := &api.Server{Logic: &service.Server{DB: db}}
	h, e := transport.HTTP(ctx, srv)
	if e != nil {
		t.Fatal(e)
	}
	httpServer := httptest.NewServer(h)
	defer httpServer.Close()
	call := func(method, path, body string, want int) map[string]any {
		t.Helper()
		req, _ := http.NewRequest(method, httpServer.URL+"/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, e := http.DefaultClient.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, resp.StatusCode, want, b)
		}
		if want == 204 {
			if len(b) != 0 {
				t.Fatal("204 has body")
			}
			return nil
		}
		var m map[string]any
		if e = json.Unmarshal(b, &m); e != nil {
			t.Fatalf("invalid response %s", b)
		}
		return m
	}
	createSchool := func(code string) string {
		return call("POST", "schools", fmt.Sprintf(`{"name":"学校%%_Name","code":%q}`, code), 201)["id"].(string)
	}
	createClass := func(s, c, g string) string {
		return call("POST", "classes", fmt.Sprintf(`{"school_id":%q,"name":"一班","code":%q,"grade":%q}`, s, c, g), 201)["id"].(string)
	}
	createStudent := func(c, no string) string {
		return call("POST", "students", fmt.Sprintf(`{"class_id":%q,"name":" 张三%%_ ","student_no":%q}`, c, no), 201)["id"].(string)
	}
	a := createSchool("001")
	b := createSchool("002")
	c1 := createClass(a, "001", "一年级")
	c2 := createClass(a, "002", "二年级")
	c3 := createClass(b, "001", "一年级")
	s := createStudent(c1, "001")
	createStudent(c3, "001")
	call("POST", "schools", `{"name":"dup","code":" 001 "}`, 409)
	call("POST", "classes", fmt.Sprintf(`{"school_id":%q,"grade":"x","name":"x","code":"001"}`, a), 409)
	call("POST", "students", fmt.Sprintf(`{"class_id":%q,"name":"dup","student_no":"001"}`, c2), 409)
	call("PATCH", "schools/"+a, `{"address":"地址","name":"New%_Name"}`, 200)
	call("PATCH", "schools/"+a, `{"address":""}`, 200)
	call("PATCH", "classes/"+c1, `{"grade":"三年级","name":"改班","code":"003"}`, 200)
	call("PATCH", "classes/"+c1, fmt.Sprintf(`{"school_id":%q}`, a), 200)
	call("PATCH", "classes/"+c1, fmt.Sprintf(`{"school_id":%q,"name":"bad"}`, b), 409)
	moved := call("PATCH", "students/"+s, fmt.Sprintf(`{"class_id":%q}`, c2), 200)
	if moved["school_id"] != a {
		t.Fatal(moved)
	}
	call("PATCH", "students/"+s, fmt.Sprintf(`{"class_id":%q,"name":"bad","student_no":"bad"}`, c3), 409)
	unchanged := call("GET", "students/"+s, "", 200)
	if unchanged["name"] != "张三%_" || unchanged["student_no"] != "001" || unchanged["class_id"] != c2 {
		t.Fatal(unchanged)
	}
	for path, body := range map[string]string{"schools/" + a: `{"code":"002"}`, "classes/" + c2: `{"code":"003"}`} {
		call("PATCH", path, body, 409)
	}
	for _, body := range []string{`{}`, `{"name":null}`, `{"id":"1"}`, `{"name":" "}`, `{"unknown":"x"}`, `{"created_at":"x"}`, `{"name":"x","school_id":"1"}`, `{"name":"x","classId":"1"}`} {
		call("PATCH", "students/"+s, body, 400)
	}
	for _, path := range []string{"schools?page=0", "classes?page_size=101", "students?page_size=0", "students?page=x", "students?class_id=01", "schools?unknown=x", "schools?page=1&page=2"} {
		call("GET", path, "", 400)
	}
	for _, resource := range []string{"schools", "classes", "students"} {
		call("GET", resource+"/99999999", "", 404)
		call("DELETE", resource+"/99999999", "", 404)
		call("PATCH", resource+"/99999999", `{"name":"x"}`, 404)
	}
	call("POST", "classes", `{"school_id":"99999999","name":"x","grade":"x","code":"x"}`, 404)
	call("POST", "students", `{"class_id":"99999999","name":"x","student_no":"x"}`, 404)
	call("PATCH", "students/"+s, `{"class_id":"99999999","name":"bad"}`, 404)
	for _, path := range []string{"schools?name=New%25_", "classes?school_id=" + a + "&grade=" + "三年级", "students?school_id=" + a + "&class_id=" + c2 + "&name=%25_&student_no=001"} {
		m := call("GET", path, "", 200)
		if m["total"] != "1" {
			t.Fatal(path, m)
		}
	}
	for _, path := range []string{"students?school_id=" + a + "&class_id=" + c3, "classes?school_id=99999999", "schools?name=missing", "schools?name=new"} {
		m := call("GET", path, "", 200)
		if m["total"] != "0" || len(m["items"].([]any)) != 0 {
			t.Fatal(m)
		}
	}
	for i := 0; i < 21; i++ {
		call("POST", "schools", fmt.Sprintf(`{"name":"page","code":"page%d"}`, i), 201)
	}
	for _, tt := range []struct {
		q string
		n int
	}{{"", 20}, {"&page=2", 1}, {"&page=3", 0}} {
		m := call("GET", "schools?name=page"+tt.q, "", 200)
		if m["total"] != "21" || len(m["items"].([]any)) != tt.n {
			t.Fatal(m)
		}
	}
	call("DELETE", "schools/"+a, "", 409)
	call("DELETE", "classes/"+c2, "", 409)
	call("DELETE", "students/"+s, "", 204)
	call("GET", "students/"+s, "", 404)
	call("DELETE", "students/"+s, "", 404)
	s = createStudent(c2, "001")
	call("DELETE", "students/"+s, "", 204)
	call("DELETE", "classes/"+c2, "", 204)
	call("DELETE", "classes/"+c1, "", 204)
	call("DELETE", "schools/"+a, "", 204)
	createSchool("001")
	// gRPC network transport invokes the same real database-backed service.
	listener := bufconn.Listen(1 << 20)
	gs := grpc.NewServer()
	pb.RegisterSchoolManagementServiceServer(gs, srv)
	go gs.Serve(listener)
	defer gs.Stop()
	conn, e := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	client := pb.NewSchoolManagementServiceClient(conn)
	r, e := client.CreateSchool(ctx, &pb.CreateSchoolRequest{Name: "grpc", Code: "grpc"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = client.GetSchool(ctx, &pb.GetSchoolRequest{Id: r.Id}); e != nil {
		t.Fatal(e)
	}
	if _, e = client.CreateSchool(ctx, &pb.CreateSchoolRequest{Name: "x", Code: "grpc"}); status.Code(e) != codes.AlreadyExists {
		t.Fatal(e)
	}
	if _, e = client.GetStudent(ctx, &pb.GetStudentRequest{Id: "99999999"}); status.Code(e) != codes.NotFound {
		t.Fatal(e)
	}
	invalid := &pb.CreateSchoolRequest{Name: "x", Code: "unknown"}
	invalid.ProtoReflect().SetUnknown([]byte{0xa0, 0x06, 0x01})
	if _, e = client.CreateSchool(ctx, invalid); status.Code(e) != codes.InvalidArgument {
		t.Fatal(e)
	}
	// Simultaneous requests must converge on one unique row.
	var wg sync.WaitGroup
	results := make(chan codes.Code, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := client.CreateSchool(ctx, &pb.CreateSchoolRequest{Name: "race", Code: "race"})
			results <- status.Code(e)
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for c := range results {
		if c == codes.OK {
			ok++
		} else if c != codes.AlreadyExists {
			t.Fatal(c)
		}
	}
	if ok != 1 {
		t.Fatal(ok)
	}
	// Concurrent parent deletion and child creation must never leave an orphan.
	for i := 0; i < 10; i++ {
		parent, e := client.CreateSchool(ctx, &pb.CreateSchoolRequest{Name: "parent", Code: fmt.Sprintf("parent%d", i)})
		if e != nil {
			t.Fatal(e)
		}
		start := make(chan struct{})
		errs := make(chan error, 2)
		go func() { <-start; _, e := client.DeleteSchool(ctx, &pb.DeleteSchoolRequest{Id: parent.Id}); errs <- e }()
		go func() {
			<-start
			_, e := client.CreateClass(ctx, &pb.CreateClassRequest{SchoolId: parent.Id, Grade: "x", Name: "child", Code: "child"})
			errs <- e
		}()
		close(start)
		for j := 0; j < 2; j++ {
			e := <-errs
			c := status.Code(e)
			if c != codes.OK && c != codes.FailedPrecondition && c != codes.NotFound {
				t.Fatal(e)
			}
		}
	}
	var bad int64
	if e = db.Raw("SELECT COUNT(*) FROM classes c LEFT JOIN schools s ON c.school_id=s.id WHERE s.id IS NULL").Scan(&bad).Error; e != nil || bad != 0 {
		t.Fatal(e, bad)
	}
	if e = db.Raw("SELECT COUNT(*) FROM students s LEFT JOIN classes c ON s.class_id=c.id AND s.school_id=c.school_id WHERE c.id IS NULL").Scan(&bad).Error; e != nil || bad != 0 {
		t.Fatal(e, bad)
	}

	// Real collation, Unicode boundaries and stable tie-breaking, beyond mocks.
	createSchool("Case")
	createSchool("case")
	call("POST", "schools", `{"name":"`+strings.Repeat("学", 100)+`","code":"unicode"}`, 201)
	call("POST", "schools", `{"name":"`+strings.Repeat("学", 101)+`","code":"too-long"}`, 400)
	slash := createSchool("slash")
	call("PATCH", "schools/"+slash, `{"name":"Back\\Slash"}`, 200)
	if m := call("GET", "schools?name=%5C", "", 200); m["total"] != "1" {
		t.Fatal(m)
	}
	if e = db.Exec("UPDATE schools SET created_at='2026-01-01 00:00:00' WHERE name='page'").Error; e != nil {
		t.Fatal(e)
	}
	var previous uint64 = ^uint64(0)
	for _, page := range []string{"1", "2"} {
		m := call("GET", "schools?name=page&page="+page, "", 200)
		for _, item := range m["items"].([]any) {
			n, _ := strconv.ParseUint(item.(map[string]any)["id"].(string), 10, 64)
			if n >= previous {
				t.Fatal("unstable created_at/id ordering")
			}
			previous = n
		}
	}
	student2 := createStudent(c3, "002")
	call("PATCH", "students/"+student2, `{"name":"bad","student_no":"001"}`, 409)
	if m := call("GET", "students/"+student2, "", 200); m["name"] != "张三%_" || m["student_no"] != "002" {
		t.Fatal("partial conflict update", m)
	}
	student3 := createStudent(c3, "003")
	updates := make(chan codes.Code, 2)
	barrier := make(chan struct{})
	newNo := "shared"
	newName := "winner"
	for _, id := range []string{student2, student3} {
		go func(id string) {
			<-barrier
			_, e := client.UpdateStudent(ctx, &pb.UpdateStudentRequest{Id: id, Name: &newName, StudentNo: &newNo})
			updates <- status.Code(e)
		}(id)
	}
	close(barrier)
	successes := 0
	for i := 0; i < 2; i++ {
		c := <-updates
		if c == codes.OK {
			successes++
		} else if c != codes.AlreadyExists {
			t.Fatal(c)
		}
	}
	if successes != 1 {
		t.Fatal(successes)
	}
	for _, id := range []string{student2, student3} {
		m := call("GET", "students/"+id, "", 200)
		if (m["student_no"] == "shared") != (m["name"] == "winner") {
			t.Fatal("non-atomic concurrent update", m)
		}
	}
	target := createClass(b, "transfer-target", "一年级")
	transferSource := createStudent(c3, "transfer")
	cross := createSchool("cross")
	crossClass := createClass(cross, "cross", "一年级")
	if _, e = client.UpdateStudent(ctx, &pb.UpdateStudentRequest{Id: transferSource, ClassId: &crossClass}); status.Code(e) != codes.FailedPrecondition {
		t.Fatal(e)
	}
	start := make(chan struct{})
	outcomes := make(chan codes.Code, 2)
	go func() {
		<-start
		_, e := client.UpdateStudent(ctx, &pb.UpdateStudentRequest{Id: transferSource, ClassId: &target})
		outcomes <- status.Code(e)
	}()
	go func() {
		<-start
		_, e := client.DeleteClass(ctx, &pb.DeleteClassRequest{Id: target})
		outcomes <- status.Code(e)
	}()
	close(start)
	for i := 0; i < 2; i++ {
		c := <-outcomes
		if c != codes.OK && c != codes.NotFound && c != codes.FailedPrecondition {
			t.Fatal(c)
		}
	}
	if e = db.Raw("SELECT COUNT(*) FROM students s LEFT JOIN classes c ON s.class_id=c.id AND s.school_id=c.school_id WHERE c.id IS NULL").Scan(&bad).Error; e != nil || bad != 0 {
		t.Fatal(e, bad)
	}
	if _, e = client.CreateStudent(ctx, &pb.CreateStudentRequest{}); status.Code(e) != codes.InvalidArgument {
		t.Fatal(e)
	}
	if _, e = client.DeleteSchool(ctx, &pb.DeleteSchoolRequest{Id: b}); status.Code(e) != codes.FailedPrecondition {
		t.Fatal(e)
	}
	if _, e = client.ListStudents(ctx, &pb.ListStudentsRequest{SchoolId: b}); e != nil {
		t.Fatal(e)
	}
	// Migration checksum/dirty gates fail closed and can be restored in this isolated test.
	if e = db.Exec("UPDATE schema_migrations SET dirty=TRUE WHERE version=1").Error; e != nil {
		t.Fatal(e)
	}
	if database.Check(db) == nil || database.Migrate(ctx, db, false) == nil {
		t.Fatal("dirty migration accepted")
	}
	if e = db.Exec("UPDATE schema_migrations SET dirty=FALSE WHERE version=1").Error; e != nil {
		t.Fatal(e)
	}

	// A new pool proves persistence, rather than reusing in-memory state.
	fresh, e := database.Open(dsn)
	if e != nil {
		t.Fatal(e)
	}
	freshRaw, _ := fresh.DB()
	defer freshRaw.Close()
	var count int64
	if e = fresh.Table("schools").Where("code = ?", "grpc").Count(&count).Error; e != nil || count != 1 {
		t.Fatal(e, count)
	}
	// Invalid composite relationship is rejected directly by the database.
	now := "2026-12-31 00:00:00"
	e = db.Exec("INSERT INTO students(school_id,class_id,name,student_no,created_at,updated_at) VALUES(?,?,?,?,?,?)", 99999999, c3, "invalid", "invalid", now, now).Error
	if e == nil {
		t.Fatal("database accepted inconsistent school")
	}
	if e = database.Migrate(ctx, db, true); e != nil {
		t.Fatal(e)
	}
	if e = database.Migrate(ctx, db, false); e != nil {
		t.Fatal(e)
	}
}
