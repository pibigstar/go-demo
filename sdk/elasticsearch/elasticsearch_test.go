package elastic

import (
	"encoding/json"
	"testing"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestElasticSearch(t *testing.T) {
	if client == nil {
		t.Skip("Elasticsearch 未启动或连接失败，跳过测试")
	}

	user := &User{Name: "pibigstar", Age: 18}

	response, err := client.Insert("test", user)
	if err != nil {
		t.Fatalf("插入文档失败: %v", err)
	}
	t.Logf("%+v", response)

	bytes, err := client.GetById("test", response.Id)
	if err != nil {
		t.Fatalf("查询文档失败: %v", err)
	}
	result := new(User)
	if err = json.Unmarshal(bytes, result); err != nil {
		t.Fatalf("反序列化文档失败: %v", err)
	}
	t.Logf("%+v", result)
}
