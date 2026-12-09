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

func setupUserTestDB(t *testing.T) {
	t.Helper()
	origDb := comm.Db
	t.Cleanup(func() { comm.Db = origDb })

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to init test DB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Create the t_user table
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

	// Create the t_user_info table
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

func generateTestID() string {
	return time.Now().Format("20060102150405.000000")
}

func createUserForTest(t *testing.T, name, nick, pass string, active int) *model.TUser {
	t.Helper()
	user := &model.TUser{
		Id:        generateTestID(),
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

func makeGinContext(t *testing.T, body interface{}, loggedInUser *model.TUser) (*gin.Context, *httptest.ResponseRecorder) {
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

func TestUserController_page_EmptyDB(t *testing.T) {
	setupUserTestDB(t)
	ctrl := UserController{}
	m := &hbtp.Map{}
	m.Set("q", "")
	m.Set("page", int64(1))
	c, w := makeGinContext(t, m, nil)
	ctrl.page(c, m)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestUserController_page_WithUsers(t *testing.T) {
	setupUserTestDB(t)
	createUserForTest(t, "alice", "Alice", "hash1", 1)
	createUserForTest(t, "bob", "Bob", "hash2", 1)

	m := &hbtp.Map{}
	m.Set("q", "")
	m.Set("page", int64(1))
	c, w := makeGinContext(t, m, nil)
	ctrl := UserController{}
	ctrl.page(c, m)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestUserController_page_WithSearch(t *testing.T) {
	setupUserTestDB(t)
	createUserForTest(t, "alice", "Alice Smith", "hash1", 1)
	createUserForTest(t, "bob", "Bob Jones", "hash2", 1)

	m := &hbtp.Map{}
	m.Set("q", "alice")
	m.Set("page", int64(1))
	c, w := makeGinContext(t, m, nil)
	ctrl := UserController{}
	ctrl.page(c, m)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestUserController_info_MissingID(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": ""}, nil)
	ctrl := UserController{}
	ctrl.info(c, &hbtp.Map{"id": ""})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_info_UserNotFound(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": "nonexistent"}, nil)
	ctrl := UserController{}
	ctrl.info(c, &hbtp.Map{"id": "nonexistent"})

	if w.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUserController_info_Success(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "testuser", "Test User", "hash", 1)

	c, w := makeGinContext(t, hbtp.Map{"id": user.Id}, nil)
	ctrl := UserController{}
	ctrl.info(c, &hbtp.Map{"id": user.Id})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestUserController_upinfo_MissingParams(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": "", "nick": "Updated"}, nil)
	ctrl := UserController{}
	ctrl.upinfo(c, &hbtp.Map{"id": "", "nick": "Updated"})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_upinfo_UserNotFound(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{
		"id": "nonexistent", "nick": "Updated",
		"phone": "123", "email": "test@example.com",
	}, nil)
	ctrl := UserController{}
	ctrl.upinfo(c, &hbtp.Map{
		"id": "nonexistent", "nick": "Updated",
		"phone": "123", "email": "test@example.com",
	})

	if w.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUserController_upass_MissingParams(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": "", "pass": ""}, nil)
	ctrl := UserController{}
	ctrl.upass(c, &hbtp.Map{"id": "", "pass": ""})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_active_MissingParams(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": "", "act": ""}, nil)
	ctrl := UserController{}
	ctrl.active(c, &hbtp.Map{"id": "", "act": ""})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_perm_MissingID(t *testing.T) {
	setupUserTestDB(t)
	c, w := makeGinContext(t, hbtp.Map{"id": ""}, nil)
	ctrl := UserController{}
	ctrl.perm(c, &hbtp.Map{"id": ""})

	if w.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_perm_UserNotFound(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	c, w := makeGinContext(t, hbtp.Map{"id": "nonexistent", "permUser": true}, adminUser)
	ctrl := UserController{}
	ctrl.perm(c, &hbtp.Map{"id": "nonexistent", "permUser": true})

	if w.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUserController_active_Success(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "actuser", "Active User", "hash", 0)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	c, w := makeGinContext(t, hbtp.Map{"id": user.Id, "act": "1"}, adminUser)
	ctrl := UserController{}
	ctrl.active(c, &hbtp.Map{"id": user.Id, "act": "1"})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify the user is now active
	updated := &model.TUser{}
	ok, err := comm.Db.Where("id=?", user.Id).Get(updated)
	if err != nil {
		t.Fatalf("query updated user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	if updated.Active != 1 {
		t.Errorf("user active = %d, want 1", updated.Active)
	}
}

func TestUserController_perm_Success(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "permuser", "Perm User", "hash", 1)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	c, w := makeGinContext(t, hbtp.Map{
		"id": user.Id, "permUser": true, "permOrg": false, "permPipe": true,
	}, adminUser)
	ctrl := UserController{}
	ctrl.perm(c, &hbtp.Map{
		"id": user.Id, "permUser": true, "permOrg": false, "permPipe": true,
	})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify user info was created with correct permissions
	uinfo := &model.TUserInfo{}
	ok, err := comm.Db.Where("id=?", user.Id).Get(uinfo)
	if err != nil {
		t.Fatalf("query user info: %v", err)
	}
	if !ok {
		t.Fatal("user info not found after perm update")
	}
	if uinfo.PermUser != 1 {
		t.Errorf("PermUser = %d, want 1", uinfo.PermUser)
	}
	if uinfo.PermOrg != 0 {
		t.Errorf("PermOrg = %d, want 0", uinfo.PermOrg)
	}
	if uinfo.PermPipe != 1 {
		t.Errorf("PermPipe = %d, want 1", uinfo.PermPipe)
	}
}

func TestUserController_upinfo_Success(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "upuser", "Old Nick", "hash", 1)
	loggedInUser := &model.TUser{Id: user.Id, Name: user.Name, Active: 1}

	c, w := makeGinContext(t, hbtp.Map{
		"id": user.Id, "nick": "New Nick",
		"phone": "555-1234", "email": "test@example.com", "remark": "A remark",
	}, loggedInUser)
	ctrl := UserController{}
	ctrl.upinfo(c, &hbtp.Map{
		"id": user.Id, "nick": "New Nick",
		"phone": "555-1234", "email": "test@example.com", "remark": "A remark",
	})

	if w.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify nick was updated
	updated := &model.TUser{}
	ok, err := comm.Db.Where("id=?", user.Id).Get(updated)
	if err != nil {
		t.Fatalf("query updated user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	if updated.Nick != "New Nick" {
		t.Errorf("user nick = %q, want %q", updated.Nick, "New Nick")
	}
}

// ===== new =====

func TestUserController_new_MissingParams(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	tests := []struct {
		name string
		m    *hbtp.Map
	}{
		{"empty name", &hbtp.Map{"name": "", "nick": "Nick", "pass": "pass"}},
		{"empty nick", &hbtp.Map{"name": "name", "nick": "", "pass": "pass"}},
		{"empty pass", &hbtp.Map{"name": "name", "nick": "Nick", "pass": ""}},
		{"all empty", &hbtp.Map{"name": "", "nick": "", "pass": ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := makeGinContext(t, tt.m, adminUser)
			ctrl := UserController{}
			ctrl.new(c, tt.m)

			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}
}

func TestUserController_new_DuplicateUser(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}
	createUserForTest(t, "existinguser", "Existing", "hash", 1)

	m := &hbtp.Map{}
	m.Set("name", "existinguser")
	m.Set("nick", "New Nick")
	m.Set("pass", "newpass")

	c, w := makeGinContext(t, m, adminUser)
	ctrl := UserController{}
	ctrl.new(c, m)

	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d (duplicate user)", w.Code, http.StatusConflict)
	}
}

func TestUserController_new_NoPermission(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "noperm", "NoPerm", "hash", 1)
	// Create user_info with perm_user=0
	ui := &model.TUserInfo{Id: user.Id, PermUser: 0}
	if _, err := comm.Db.InsertOne(ui); err != nil {
		t.Fatalf("insert user info: %v", err)
	}

	m := &hbtp.Map{}
	m.Set("name", "newuser")
	m.Set("nick", "New User")
	m.Set("pass", "pass123")

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.new(c, m)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d (no permission)", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestUserController_new_Success_Admin(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	m := &hbtp.Map{}
	m.Set("name", "newadminuser")
	m.Set("nick", "New Admin User")
	m.Set("pass", "securepass")

	c, w := makeGinContext(t, m, adminUser)
	ctrl := UserController{}
	ctrl.new(c, m)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify user was created
	usr := &model.TUser{}
	ok, err := comm.Db.Where("name=?", "newadminuser").Get(usr)
	if err != nil {
		t.Fatalf("query new user: %v", err)
	}
	if !ok {
		t.Fatal("new user not found")
	}
	if usr.Nick != "New Admin User" {
		t.Errorf("nick = %q, want %q", usr.Nick, "New Admin User")
	}
	if usr.Active != 1 {
		t.Errorf("active = %d, want 1", usr.Active)
	}
}

func TestUserController_new_Success_WithPermission(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "hasperm", "HasPerm", "hash", 1)
	ui := &model.TUserInfo{Id: user.Id, PermUser: 1}
	if _, err := comm.Db.InsertOne(ui); err != nil {
		t.Fatalf("insert user info: %v", err)
	}

	m := &hbtp.Map{}
	m.Set("name", "createdbyperm")
	m.Set("nick", "Created By Perm User")
	m.Set("pass", "pass123")

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.new(c, m)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}
}

// ===== upass =====

func TestUserController_upass_MissingAllParams(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	tests := []struct {
		name string
		m    *hbtp.Map
	}{
		{"empty id", &hbtp.Map{"id": "", "pass": "newpass"}},
		{"empty pass", &hbtp.Map{"id": "someid", "pass": ""}},
		{"both empty", &hbtp.Map{"id": "", "pass": ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := makeGinContext(t, tt.m, adminUser)
			ctrl := UserController{}
			ctrl.upass(c, tt.m)

			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d, body: %s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}
}

func TestUserController_upass_UserNotFound(t *testing.T) {
	setupUserTestDB(t)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	m := &hbtp.Map{}
	m.Set("id", "nonexistent-user")
	m.Set("pass", "newpass123")

	c, w := makeGinContext(t, m, adminUser)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d (user not found)", w.Code, http.StatusNotFound)
	}
}

func TestUserController_upass_NotUpPass_NonAdmin(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "regularuser", "Regular", "hash", 1)

	// Set NotUpPass flag
	oldNotUpPass := comm.NotUpPass
	comm.NotUpPass = true
	t.Cleanup(func() { comm.NotUpPass = oldNotUpPass })

	m := &hbtp.Map{}
	m.Set("id", user.Id)
	m.Set("pass", "newpass")
	m.Set("olds", "")

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d (NotUpPass prevents change)", w.Code, http.StatusForbidden)
	}
}

func TestUserController_upass_SelfChange_MissingOldPassword(t *testing.T) {
	setupUserTestDB(t)
	user := createUserForTest(t, "selfuser", "Self", "oldpasshash", 1)

	m := &hbtp.Map{}
	m.Set("id", user.Id)
	m.Set("pass", "newpass")
	m.Set("olds", "") // Missing old password

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d (missing old password)", w.Code, http.StatusBadRequest)
	}
}

func TestUserController_upass_SelfChange_WrongOldPassword(t *testing.T) {
	setupUserTestDB(t)
	// Create user with known password hash
	plainPass := "correctpassword"
	passHash := utils.Md5String(plainPass)
	user := &model.TUser{
		Id:        generateTestID(),
		Name:      "wrongold",
		Nick:      "Wrong Old",
		Pass:      passHash,
		Active:    1,
		Created:   time.Now(),
		LoginTime: time.Now(),
	}
	if _, err := comm.Db.InsertOne(user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	m := &hbtp.Map{}
	m.Set("id", user.Id)
	m.Set("pass", "newpass")
	m.Set("olds", "wrongpassword") // Wrong old password

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d (wrong old password)", w.Code, http.StatusUnauthorized)
	}
}

func TestUserController_upass_SelfChange_Success(t *testing.T) {
	setupUserTestDB(t)
	plainPass := "myoldpass"
	passHash := utils.Md5String(plainPass)
	user := &model.TUser{
		Id:        generateTestID(),
		Name:      "selfsuccess",
		Nick:      "Self Success",
		Pass:      passHash,
		Active:    1,
		Created:   time.Now(),
		LoginTime: time.Now(),
	}
	if _, err := comm.Db.InsertOne(user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	m := &hbtp.Map{}
	m.Set("id", user.Id)
	m.Set("pass", "mynewpass")
	m.Set("olds", plainPass) // Correct old password

	c, w := makeGinContext(t, m, user)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify password was changed
	updated := &model.TUser{}
	ok, err := comm.Db.Where("id=?", user.Id).Get(updated)
	if err != nil {
		t.Fatalf("query updated user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	expectedHash := utils.Md5String("mynewpass")
	if updated.Pass != expectedHash {
		t.Errorf("password hash = %q, want %q", updated.Pass, expectedHash)
	}
}

func TestUserController_upass_AdminChange_Success(t *testing.T) {
	setupUserTestDB(t)
	targetUser := createUserForTest(t, "targetuser", "Target", "oldhash", 1)
	adminUser := &model.TUser{Id: "admin", Name: "admin", Active: 1}

	m := &hbtp.Map{}
	m.Set("id", targetUser.Id)
	m.Set("pass", "adminsetpass")
	m.Set("olds", "") // Admin doesn't need old password

	c, w := makeGinContext(t, m, adminUser)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	// Verify password was changed
	updated := &model.TUser{}
	ok, err := comm.Db.Where("id=?", targetUser.Id).Get(updated)
	if err != nil {
		t.Fatalf("query updated user: %v", err)
	}
	if !ok {
		t.Fatal("user not found after update")
	}
	expectedHash := utils.Md5String("adminsetpass")
	if updated.Pass != expectedHash {
		t.Errorf("password hash = %q, want %q", updated.Pass, expectedHash)
	}
}

func TestUserController_upass_NonAdminChangeOtherUser(t *testing.T) {
	setupUserTestDB(t)
	otherUser := createUserForTest(t, "otheruser", "Other", "hash", 1)
	regularUser := createUserForTest(t, "regular", "Regular", "hash", 1)

	m := &hbtp.Map{}
	m.Set("id", otherUser.Id)
	m.Set("pass", "hackedpass")
	m.Set("olds", "")

	c, w := makeGinContext(t, m, regularUser)
	ctrl := UserController{}
	ctrl.upass(c, m)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d (non-admin can't change other user)", w.Code, http.StatusMethodNotAllowed)
	}
}
