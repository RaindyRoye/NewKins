package route

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core/utils"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	_ "github.com/mattn/go-sqlite3"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"xorm.io/xorm"
)

func setupUserNewTestDB(t *testing.T) {
	t.Helper()
	origDb := comm.Db
	t.Cleanup(func() { comm.Db = origDb })

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to init test DB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`CREATE TABLE t_user (
		id VARCHAR(64) NOT NULL PRIMARY KEY,
		aid BIGINT,
		name VARCHAR(100),
		pass VARCHAR(255),
		nick VARCHAR(100),
		avatar VARCHAR(500),
		created DATETIME,
		login_time DATETIME,
		active INT DEFAULT 0
	)`)
	if err != nil {
		t.Fatalf("failed to create t_user table: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE t_user_info (
		id VARCHAR(64) NOT NULL PRIMARY KEY,
		phone VARCHAR(100),
		email VARCHAR(200),
		birthday DATETIME,
		remark TEXT,
		perm_user INT,
		perm_org INT,
		perm_pipe INT
	)`)
	if err != nil {
		t.Fatalf("failed to create t_user_info table: %v", err)
	}

	comm.Db = db
}

func createTestUserForNew(t *testing.T, name, nick, pass string, active int) *model.TUser {
	t.Helper()
	user := &model.TUser{
		Id:        time.Now().Format("20060102150405.000000"),
		Name:      name,
		Nick:      nick,
		Pass:      pass,
		Active:    active,
		Created:   time.Now(),
		LoginTime: time.Now(),
	}
	_, err := comm.Db.InsertOne(user)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	return user
}

func makeGinContextForNew(t *testing.T, body interface{}, loggedInUser *model.TUser) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	var req *http.Request
	if body != nil {
		bodyBytes, _ := json.Marshal(body)
		req = httptest.NewRequest("POST", "/test", bytes.NewReader(bodyBytes))
	} else {
		req = httptest.NewRequest("POST", "/test", nil)
	}
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	if loggedInUser != nil {
		c.Set(service.LgUserKey, loggedInUser)
	}
	return c, w
}

// TestUserController_new_EmptyName tests that empty name returns 400
func TestUserController_new_EmptyName(t *testing.T) {
	setupUserNewTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": "", "nick": "Test", "pass": "password123",
	}, adminUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": "", "nick": "Test", "pass": "password123"})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// TestUserController_new_EmptyNick tests that empty nick returns 400
func TestUserController_new_EmptyNick(t *testing.T) {
	setupUserNewTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": "testuser", "nick": "", "pass": "password123",
	}, adminUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": "testuser", "nick": "", "pass": "password123"})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// TestUserController_new_EmptyPass tests that empty pass returns 400
func TestUserController_new_EmptyPass(t *testing.T) {
	setupUserNewTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": "testuser", "nick": "Test", "pass": "",
	}, adminUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": "testuser", "nick": "Test", "pass": ""})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// TestUserController_new_DuplicateName tests that duplicate name returns 409
func TestUserController_new_DuplicateName(t *testing.T) {
	setupUserNewTestDB(t)
	existingUser := createTestUserForNew(t, "existinguser", "Existing", "hash", 1)

	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": existingUser.Name, "nick": "New User", "pass": "password123",
	}, adminUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": existingUser.Name, "nick": "New User", "pass": "password123"})

	if w.Code != http.StatusConflict {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}

// TestUserController_new_Success tests successful user creation
func TestUserController_new_Success(t *testing.T) {
	setupUserNewTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": "newuser", "nick": "New User", "pass": "password123",
	}, adminUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": "newuser", "nick": "New User", "pass": "password123"})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify user was created
	user := &model.TUser{}
	ok, err := comm.Db.Where("name=?", "newuser").Get(user)
	if err != nil {
		t.Fatalf("query user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after creation")
	}
	if user.Nick != "New User" {
		t.Errorf("user nick = %q, want %q", user.Nick, "New User")
	}
	if user.Pass != utils.Md5String("password123") {
		t.Error("password not hashed correctly")
	}
	if user.Active != 1 {
		t.Errorf("user active = %d, want 1", user.Active)
	}
}

// TestUserController_new_NonAdminNoPermission tests that non-admin without permission returns 405
func TestUserController_new_NonAdminNoPermission(t *testing.T) {
	setupUserNewTestDB(t)
	regularUser := &model.TUser{Id: "regular", Name: "regular", Active: 1}
	c, w := makeGinContextForNew(t, hbtp.Map{
		"name": "newuser", "nick": "New User", "pass": "password123",
	}, regularUser)
	ctrl := UserController{}
	ctrl.new(c, &hbtp.Map{"name": "newuser", "nick": "New User", "pass": "password123"})

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusMethodNotAllowed, w.Body.String())
	}
}
