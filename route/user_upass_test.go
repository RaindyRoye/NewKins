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

func setupUserUpassTestDB(t *testing.T) {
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

func createTestUserForUpass(t *testing.T, name, nick, pass string, active int) *model.TUser {
	t.Helper()
	user := &model.TUser{
		Id:        time.Now().Format("20060102150405.000000"),
		Name:      name,
		Nick:      nick,
		Pass:      utils.Md5String(pass),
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

func makeGinContextForUpass(t *testing.T, body interface{}, loggedInUser *model.TUser) (*gin.Context, *httptest.ResponseRecorder) {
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

// TestUserController_upass_EmptyParams tests that empty id or pass returns 400
func TestUserController_upass_EmptyParams(t *testing.T) {
	setupUserUpassTestDB(t)
	
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContextForUpass(t, hbtp.Map{"id": "", "pass": "newpass123"}, adminUser)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{"id": "", "pass": "newpass123"})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// TestUserController_upass_NonAdminOtherUser tests that non-admin cannot change other user's password
func TestUserController_upass_NonAdminOtherUser(t *testing.T) {
	setupUserUpassTestDB(t)
	
	targetUser := createTestUserForUpass(t, "target", "Target User", "oldpass", 1)
	regularUser := &model.TUser{Id: "regular", Name: "regular", Active: 1}
	
	c, w := makeGinContextForUpass(t, hbtp.Map{
		"id": targetUser.Id,
		"pass": "newpass123",
	}, regularUser)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{
		"id": targetUser.Id,
		"pass": "newpass123",
	})

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusMethodNotAllowed, w.Body.String())
	}
}

// TestUserController_upass_AdminChangeOtherPassword tests admin can change other user's password
func TestUserController_upass_AdminChangeOtherPassword(t *testing.T) {
	setupUserUpassTestDB(t)
	
	targetUser := createTestUserForUpass(t, "target", "Target User", "oldpass", 1)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	
	c, w := makeGinContextForUpass(t, hbtp.Map{
		"id": targetUser.Id,
		"pass": "newpass123",
	}, adminUser)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{
		"id": targetUser.Id,
		"pass": "newpass123",
	})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify password was updated
	user := &model.TUser{}
	ok, err := comm.Db.Where("id=?", targetUser.Id).Get(user)
	if err != nil {
		t.Fatalf("query user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	if user.Pass != utils.Md5String("newpass123") {
		t.Error("password not updated correctly")
	}
}

// TestUserController_upass_OwnPasswordWithCorrectOld tests user can change own password with correct old password
func TestUserController_upass_OwnPasswordWithCorrectOld(t *testing.T) {
	setupUserUpassTestDB(t)
	
	user := createTestUserForUpass(t, "testuser", "Test User", "oldpass", 1)
	
	c, w := makeGinContextForUpass(t, hbtp.Map{
		"id": user.Id,
		"olds": "oldpass",
		"pass": "newpass123",
	}, user)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{
		"id": user.Id,
		"olds": "oldpass",
		"pass": "newpass123",
	})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify password was updated
	updated := &model.TUser{}
	ok, err := comm.Db.Where("id=?", user.Id).Get(updated)
	if err != nil {
		t.Fatalf("query user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	if updated.Pass != utils.Md5String("newpass123") {
		t.Error("password not updated correctly")
	}
}

// TestUserController_upass_OwnPasswordWithWrongOld tests user cannot change own password with wrong old password
func TestUserController_upass_OwnPasswordWithWrongOld(t *testing.T) {
	setupUserUpassTestDB(t)
	
	user := createTestUserForUpass(t, "testuser", "Test User", "oldpass", 1)
	
	c, w := makeGinContextForUpass(t, hbtp.Map{
		"id": user.Id,
		"olds": "wrongpass",
		"pass": "newpass123",
	}, user)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{
		"id": user.Id,
		"olds": "wrongpass",
		"pass": "newpass123",
	})

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
}

// TestUserController_upass_OwnPasswordWithoutOld tests user cannot change own password without providing old password
func TestUserController_upass_OwnPasswordWithoutOld(t *testing.T) {
	setupUserUpassTestDB(t)
	
	user := createTestUserForUpass(t, "testuser", "Test User", "oldpass", 1)
	
	c, w := makeGinContextForUpass(t, hbtp.Map{
		"id": user.Id,
		"pass": "newpass123",
	}, user)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{
		"id": user.Id,
		"pass": "newpass123",
	})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}
