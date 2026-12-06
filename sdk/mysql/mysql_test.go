package mysql

import (
	"testing"
)

func TestConnectMysql(t *testing.T) {
	db, err := GetGormDB()
	if err != nil {
		t.Skipf("MySQL 不可用，跳过测试: %v", err)
	}
	defer db.Close()
	if err = db.Exec("SELECT CURRENT_TIMESTAMP();").Error; err != nil {
		t.Skipf("MySQL 不可用，跳过测试: %v", err)
	}
}

func TestMySQLDB(t *testing.T) {
	db, err := GetMySQLDB()
	if err != nil {
		t.Skipf("MySQL 不可用，跳过测试: %v", err)
	}
	defer db.Close()
	if _, err = db.Exec("SELECT CURRENT_TIMESTAMP();"); err != nil {
		t.Skipf("MySQL 不可用，跳过测试: %v", err)
	}
}
