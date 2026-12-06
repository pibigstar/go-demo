package ldap

import (
	"net"
	"testing"
	"time"
)

func requireLDAP(t *testing.T) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", "127.0.0.1:389", time.Second)
	if err != nil {
		t.Skipf("LDAP 服务未启动，跳过测试: %v", err)
	}
	_ = conn.Close()
}

func TestLogin(t *testing.T) {
	requireLDAP(t)
	if _, err := LoginBind("hello", "123456"); err != nil {
		t.Error(err)
	}
}

func TestAddUser(t *testing.T) {
	requireLDAP(t)
	// 登录管理员账号
	conn, err := LoginBind("admin", "123456")
	if err != nil {
		t.Fatalf("管理员登录失败: %v", err)
	}
	defer conn.Close()

	username := "xiao ming"
	// 创建新用户
	if err = AddUser(conn, username, "123456"); err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}

	// 验证新增用户登录
	if _, err = LoginBind(username, "123456"); err != nil {
		t.Error(err)
	}

	// 删除新用户
	if err = DeleteUser(conn, username); err != nil {
		t.Error(err)
	}
}

func TestListUser(t *testing.T) {
	requireLDAP(t)
	// 登录管理员账号
	conn, err := LoginBind("admin", "pibigstar")
	if err != nil {
		t.Fatalf("管理员登录失败: %v", err)
	}
	defer conn.Close()

	users, err := ListUser(conn)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(users)
}
