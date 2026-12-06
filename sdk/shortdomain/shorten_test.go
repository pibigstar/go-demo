package shortdomain

import "testing"

func TestGetShortURL(t *testing.T) {
	url, err := GetShortURL("https://pibigstar.github.io")
	if err != nil {
		t.Skipf("短链接口不可用，跳过测试: %v", err)
	}
	t.Log(url)
}
