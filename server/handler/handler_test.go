package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"zest-server/config"
	"zest-server/database"
	"zest-server/model"
	"zest-server/router"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var testToken string

func setupTest(t *testing.T) http.Handler {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	db.AutoMigrate(&model.User{}, &model.TestCase{}, &model.TestSuite{}, &model.SuiteCase{}, &model.TestJob{}, &model.JobResult{})
	database.DB = db

	cfg := config.Load()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "test-secret"
	ginEngine, _ := router.Setup(cfg)
	return ginEngine
}

func authHeader() string {
	if testToken != "" {
		return "Bearer " + testToken
	}
	return ""
}

func jsonBody(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	return string(b)
}

func doRequest(t *testing.T, handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

func parseResp(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	return resp
}

// ── Auth Tests ──

func TestRegister(t *testing.T) {
	h := setupTest(t)
	w := doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"admin","password":"123456"}`, "")
	resp := parseResp(t, w)

	if resp["code"].(float64) != 0 {
		t.Fatalf("register failed: %v", resp["msg"])
	}
	data := resp["data"].(map[string]interface{})
	token := data["token"].(string)
	if token == "" {
		t.Fatal("token is empty")
	}
	testToken = token
}

func TestRegisterDuplicate(t *testing.T) {
	h := setupTest(t)
	doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"admin","password":"123456"}`, "")
	w := doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"admin","password":"123456"}`, "")
	resp := parseResp(t, w)
	if resp["code"].(float64) != 2001 {
		t.Fatalf("expected code 2001, got %v", resp["code"])
	}
}

func TestLogin(t *testing.T) {
	h := setupTest(t)
	doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"admin","password":"123456"}`, "")
	w := doRequest(t, h, "POST", "/api/auth/login",
		`{"username":"admin","password":"123456"}`, "")
	resp := parseResp(t, w)

	if resp["code"].(float64) != 0 {
		t.Fatalf("login failed: %v", resp["msg"])
	}
}

func TestLoginWrongPassword(t *testing.T) {
	h := setupTest(t)
	doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"admin","password":"123456"}`, "")
	w := doRequest(t, h, "POST", "/api/auth/login",
		`{"username":"admin","password":"wrong"}`, "")
	resp := parseResp(t, w)
	if resp["code"].(float64) != 2001 {
		t.Fatalf("expected code 2001, got %v", resp["code"])
	}
}

// ── Case Tests ──

func registerAndLogin(t *testing.T, h http.Handler) string {
	t.Helper()
	doRequest(t, h, "POST", "/api/auth/register",
		`{"username":"user1","password":"123456"}`, "")
	w := doRequest(t, h, "POST", "/api/auth/login",
		`{"username":"user1","password":"123456"}`, "")
	resp := parseResp(t, w)
	return resp["data"].(map[string]interface{})["token"].(string)
}

func TestCreateCase(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	body := `{
		"case_key":"get_ip",
		"name":"test get ip",
		"base_url":"https://httpbin.org",
		"method":"GET",
		"path":"/ip",
		"validate_rules":[{"equals":["status_code",200]},{"exists":["body.origin"]}]
	}`
	w := doRequest(t, h, "POST", "/api/cases", body, token)
	resp := parseResp(t, w)

	if resp["code"].(float64) != 0 {
		t.Fatalf("create case failed: %v", resp["msg"])
	}
	data := resp["data"].(map[string]interface{})
	if data["base_url"] != "https://httpbin.org" {
		t.Fatalf("base_url mismatch: %v", data["base_url"])
	}
}

func TestCreateCaseWithoutAuth(t *testing.T) {
	h := setupTest(t)
	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"x","name":"x","method":"GET","path":"/","validate_rules":[{"equals":["status_code",200]}]}`, "")
	resp := parseResp(t, w)
	if resp["code"].(float64) != 1002 {
		t.Fatalf("expected code 1002, got %v", resp["code"])
	}
}

func TestListCases(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	body := `{
		"case_key":"t1","name":"test1","method":"GET","path":"/a",
		"validate_rules":[{"equals":["status_code",200]}]
	}`
	doRequest(t, h, "POST", "/api/cases", body, token)

	w := doRequest(t, h, "GET", "/api/cases?page=1&page_size=10", "", token)
	resp := parseResp(t, w)

	if resp["code"].(float64) != 0 {
		t.Fatalf("list cases failed: %v", resp["msg"])
	}
	data := resp["data"].(map[string]interface{})
	total := data["total"].(float64)
	if total < 1 {
		t.Fatal("expected at least 1 case")
	}
}

func TestGetCase(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	body := `{
		"case_key":"t1","name":"test1","method":"GET","path":"/b",
		"validate_rules":[{"equals":["status_code",200]}]
	}`
	w := doRequest(t, h, "POST", "/api/cases", body, token)
	resp := parseResp(t, w)
	id := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "GET", "/api/cases/"+itoa(id), "", token)
	resp = parseResp(t, w)
	if resp["code"].(float64) != 0 {
		t.Fatalf("get case failed: %v", resp["msg"])
	}
}

func TestUpdateCase(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"t1","name":"old","method":"GET","path":"/old","validate_rules":[{"equals":["status_code",200]}]}`, token)
	resp := parseResp(t, w)
	id := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "PUT", "/api/cases/"+itoa(id), `{"name":"new","path":"/new"}`, token)
	resp = parseResp(t, w)
	data := resp["data"].(map[string]interface{})
	if data["name"] != "new" {
		t.Fatalf("name not updated: %v", data["name"])
	}
}

func TestDeleteCase(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"t1","name":"x","method":"GET","path":"/x","validate_rules":[{"equals":["status_code",200]}]}`, token)
	resp := parseResp(t, w)
	id := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "DELETE", "/api/cases/"+itoa(id), "", token)
	resp = parseResp(t, w)
	if resp["code"].(float64) != 0 {
		t.Fatalf("delete failed: %v", resp["msg"])
	}
}

// ── Suite Tests ──

func TestCreateSuite(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/suites",
		`{"name":"smoke test","description":"basic checks"}`, token)
	resp := parseResp(t, w)

	if resp["code"].(float64) != 0 {
		t.Fatalf("create suite failed: %v", resp["msg"])
	}
	data := resp["data"].(map[string]interface{})
	if data["name"] != "smoke test" {
		t.Fatalf("name mismatch: %v", data["name"])
	}
}

func TestAddCaseToSuite(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"c1","name":"case 1","method":"GET","path":"/a","validate_rules":[{"equals":["status_code",200]}]}`, token)
	resp := parseResp(t, w)
	caseID := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "POST", "/api/suites",
		`{"name":"my suite"}`, token)
	resp = parseResp(t, w)
	suiteID := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "POST", "/api/suites/"+itoa(suiteID)+"/cases",
		`{"case_id":`+itoa(caseID)+`}`, token)
	resp = parseResp(t, w)
	if resp["code"].(float64) != 0 {
		t.Fatalf("add case to suite failed: %v", resp["msg"])
	}
}

func TestGetSuiteWithCases(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"c2","name":"case 2","method":"GET","path":"/b","validate_rules":[{"equals":["status_code",200]}]}`, token)
	resp := parseResp(t, w)
	caseID := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "POST", "/api/suites", `{"name":"s2"}`, token)
	resp = parseResp(t, w)
	suiteID := int(resp["data"].(map[string]interface{})["id"].(float64))

	doRequest(t, h, "POST", "/api/suites/"+itoa(suiteID)+"/cases",
		`{"case_id":`+itoa(caseID)+`}`, token)

	w = doRequest(t, h, "GET", "/api/suites/"+itoa(suiteID), "", token)
	resp = parseResp(t, w)
	data := resp["data"].(map[string]interface{})
	cases := data["cases"].([]interface{})
	if len(cases) != 1 {
		t.Fatalf("expected 1 case in suite, got %d", len(cases))
	}
}

func TestRunJobBySuite(t *testing.T) {
	h := setupTest(t)
	token := registerAndLogin(t, h)

	w := doRequest(t, h, "POST", "/api/cases",
		`{"case_key":"c3","name":"c3","method":"GET","path":"/c","validate_rules":[{"equals":["status_code",200]}]}`, token)
	resp := parseResp(t, w)
	caseID := int(resp["data"].(map[string]interface{})["id"].(float64))

	w = doRequest(t, h, "POST", "/api/suites", `{"name":"s3"}`, token)
	resp = parseResp(t, w)
	suiteID := int(resp["data"].(map[string]interface{})["id"].(float64))

	doRequest(t, h, "POST", "/api/suites/"+itoa(suiteID)+"/cases",
		`{"case_id":`+itoa(caseID)+`}`, token)

	w = doRequest(t, h, "POST", "/api/jobs/run",
		`{"suite_id":`+itoa(suiteID)+`}`, token)
	resp = parseResp(t, w)
	if resp["code"].(float64) != 0 {
		t.Fatalf("run job by suite failed: %v", resp["msg"])
	}
	jobID := resp["data"].(map[string]interface{})["job_id"]
	if jobID == "" {
		t.Fatal("job_id is empty")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
