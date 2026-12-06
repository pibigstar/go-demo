package consul

import (
	"net"
	"testing"
	"time"
)

func requireConsul(t *testing.T) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", "127.0.0.1:8500", time.Second)
	if err != nil {
		t.Skipf("Consul 未启动，跳过测试: %v", err)
	}
	_ = conn.Close()
}

func TestRegister(t *testing.T) {
	requireConsul(t)
	Register("10.54.212.69")
}

func TestReadConfig(t *testing.T) {
	requireConsul(t)
	result := ReadConfig("test")
	t.Log(result)
}

func TestDeleteService(t *testing.T) {
	requireConsul(t)
	if err := DeleteService("test"); err != nil {
		t.Error(err)
	}
}

func TestListService(t *testing.T) {
	requireConsul(t)
	if err := ListService(); err != nil {
		t.Error(err)
	}
}
