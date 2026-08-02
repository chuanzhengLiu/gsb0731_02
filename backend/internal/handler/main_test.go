package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	mysqldrv "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"succucare/config"
	"succucare/internal/repository"
	"succucare/internal/service"
)

// 集成测试基础设施：httptest 走完整 handler→service→repository→真实 MySQL。
// 需要环境变量 TEST_MYSQL_DSN，例如：
//   root:rootpw@tcp(127.0.0.1:3307)/succucare_test?parseTime=true&charset=utf8mb4
// 未设置时所有集成测试通过 requireDB(t) 自动跳过。

var (
	testEngine *gin.Engine
	testDB     *sqlx.DB
	testSvc    *service.Service
	testUpload string
	uidSeq     int64
)

func TestMain(m *testing.M) {
	dsn := resolveTestDSN()
	if dsn == "" {
		// 无数据库：不初始化，测试自行跳过
		os.Exit(m.Run())
	}
	if err := setupTestDB(dsn); err != nil {
		fmt.Fprintf(os.Stderr, "test setup failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func resolveTestDSN() string {
	if dsn := os.Getenv("TEST_MYSQL_DSN"); dsn != "" {
		return dsn
	}
	host := os.Getenv("TEST_MYSQL_HOST")
	user := os.Getenv("TEST_MYSQL_USER")
	pass := os.Getenv("TEST_MYSQL_PASSWORD")
	if host == "" || user == "" || pass == "" {
		return ""
	}
	port := os.Getenv("TEST_MYSQL_PORT")
	if port == "" {
		port = "3306"
	}
	dbName := os.Getenv("TEST_MYSQL_DATABASE")
	if dbName == "" {
		dbName = "succucare_test"
	}
	mc := mysqldrv.NewConfig()
	mc.User = user
	mc.Passwd = pass
	mc.Net = "tcp"
	mc.Addr = host + ":" + port
	mc.DBName = dbName
	mc.ParseTime = true
	mc.Params = map[string]string{"charset": "utf8mb4"}
	return mc.FormatDSN()
}

func setupTestDB(dsn string) error {
	cfg, err := mysqldrv.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parse dsn: %w", err)
	}
	cfg.ParseTime = true
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["charset"] = "utf8mb4"

	// 先连到服务器（不指定库）创建独立测试库
	dbName := cfg.DBName
	if dbName == "" {
		return fmt.Errorf("TEST_MYSQL_DSN 必须包含库名（建议 succucare_test）")
	}
	cfg.DBName = ""
	srv, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	// 每次运行都重建测试库，保证 schema 与参考数据幂等（迁移里的种子 INSERT 不可重复执行）
	if _, err := srv.Exec("DROP DATABASE IF EXISTS `" + dbName + "`"); err != nil {
		srv.Close()
		return fmt.Errorf("drop test db: %w", err)
	}
	if _, err := srv.Exec("CREATE DATABASE `" + dbName + "` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci"); err != nil {
		srv.Close()
		return fmt.Errorf("create test db: %w", err)
	}
	srv.Close()

	// 连到测试库
	cfg.DBName = dbName
	db, err := sqlx.Connect("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	// 单连接：让 SET FOREIGN_KEY_CHECKS / SET NAMES 等会话设置在串行测试中可靠生效
	db.SetMaxOpenConns(1)

	if err := applySchema(db); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}

	testDB = db
	testUpload, err = os.MkdirTemp("", "succucare-upload-*")
	if err != nil {
		return err
	}

	c := &config.Config{
		JWTSecret:  "test-secret",
		UploadPath: testUpload,
		DevLogin:   true,
	}
	repo := repository.New(db)
	testSvc = service.New(repo, c)

	gin.SetMode(gin.TestMode)
	testEngine = gin.New()
	New(testSvc).RegisterRoutes(testEngine)
	return nil
}

// applySchema 读取迁移脚本，去掉 CREATE DATABASE / USE 语句后逐条执行，
// 从而在测试库里建表并写入 species / diagnosis_rules 参考数据。
func applySchema(db *sqlx.DB) error {
	raw, err := os.ReadFile("../../migrations/001_init.sql")
	if err != nil {
		return err
	}
	for _, chunk := range strings.Split(string(raw), ";") {
		// 去掉 -- 注释行
		var lines []string
		for _, ln := range strings.Split(chunk, "\n") {
			if strings.HasPrefix(strings.TrimSpace(ln), "--") {
				continue
			}
			lines = append(lines, ln)
		}
		stmt := strings.TrimSpace(strings.Join(lines, "\n"))
		if stmt == "" {
			continue
		}
		up := strings.ToUpper(stmt)
		if strings.HasPrefix(up, "CREATE DATABASE") || strings.HasPrefix(up, "USE ") {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("exec %.60q...: %w", stmt, err)
		}
	}
	return nil
}

// requireDB 在未配置测试库时跳过。
func requireDB(t *testing.T) {
	t.Helper()
	if testEngine == nil {
		t.Skip("set TEST_MYSQL_DSN to run integration tests")
	}
}

// resetDB 清空用户数据表并移除自定义品种，保留参考数据（species / diagnosis_rules）。
func resetDB(t *testing.T) {
	t.Helper()
	requireDB(t)
	tables := []string{
		"users", "plants", "care_tasks", "growth_records",
		"propagations", "posts", "comments", "likes", "subscribe_messages",
	}
	testDB.MustExec("SET FOREIGN_KEY_CHECKS=0")
	for _, tb := range tables {
		testDB.MustExec("TRUNCATE TABLE " + tb)
	}
	testDB.MustExec("DELETE FROM species WHERE is_custom=TRUE")
	testDB.MustExec("SET FOREIGN_KEY_CHECKS=1")
}

// --- HTTP 辅助 ---

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func do(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	testEngine.ServeHTTP(rec, req)
	return rec
}

// decode 解析统一响应体（HTTP 恒为 200，业务码在 body.code）。
func decode(t *testing.T, rec *httptest.ResponseRecorder) apiResp {
	t.Helper()
	if rec.Code != 200 {
		t.Fatalf("unexpected http status %d: %s", rec.Code, rec.Body.String())
	}
	var r apiResp
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("decode response: %v (%s)", err, rec.Body.String())
	}
	return r
}

// mustOK 断言业务码为 0 并把 data 反序列化到 out（out 可为 nil）。
func mustOK(t *testing.T, rec *httptest.ResponseRecorder, out interface{}) apiResp {
	t.Helper()
	r := decode(t, rec)
	if r.Code != 0 {
		t.Fatalf("expected code 0, got %d: %s", r.Code, r.Message)
	}
	if out != nil && len(r.Data) > 0 {
		if err := json.Unmarshal(r.Data, out); err != nil {
			t.Fatalf("unmarshal data: %v (%s)", err, string(r.Data))
		}
	}
	return r
}

// --- 数据构造辅助 ---

func newUser(t *testing.T, nickname string) int64 {
	t.Helper()
	seq := atomic.AddInt64(&uidSeq, 1)
	res := testDB.MustExec(
		"INSERT INTO users (openid, nickname) VALUES (?, ?)",
		fmt.Sprintf("openid-%d", seq), nickname)
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("new user: %v", err)
	}
	return id
}

func tokenFor(t *testing.T, uid int64) string {
	t.Helper()
	tok, err := testSvc.GenerateToken(uid)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	return tok
}

// authUser 创建用户并返回其 token 与 id。
func authUser(t *testing.T, nickname string) (string, int64) {
	t.Helper()
	id := newUser(t, nickname)
	return tokenFor(t, id), id
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }
