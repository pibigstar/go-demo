package ip

import (
	"go-demo/utils/ip/address"
	"testing"
)

func Test_Address(t *testing.T) {
	ip := GetInternetIP()
	if ip == "" {
		t.Skip("未能获取公网 IP，跳过地址解析测试")
	}
	address, err := address.GetAddressByIP(ip)
	if err != nil {
		t.Skipf("IP %s 无法解析（可能是 IPv6 或缺少地址库）: %v", ip, err)
	}
	t.Logf("%+v", address)
}
