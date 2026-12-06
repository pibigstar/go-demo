package mqtt

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMqtt(t *testing.T) {
	hostname, _ := os.Hostname()
	clientId := hostname
	client := NewClient(clientId)
	if err := client.Connect(); err != nil {
		t.Skipf("MQTT broker 不可用，跳过测试: %v", err)
	}

	received := make(chan *Message, 1)
	if err := client.Subscribe(func(c *Client, msg *Message) {
		fmt.Printf("接收到消息: %+v \n", msg)
		received <- msg
	}, 1, "mqtt"); err != nil {
		t.Fatalf("订阅失败: %v", err)
	}

	msg := &Message{
		ClientID: clientId,
		Type:     "text",
		Data:     "Hello Pibistar",
		Time:     time.Now().Unix(),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}

	if err = client.Publish("mqtt", 1, false, data); err != nil {
		t.Fatalf("发布消息失败: %v", err)
	}

	select {
	case got := <-received:
		if got.Data != msg.Data {
			t.Fatalf("收到的消息与发送的不一致: %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("等待订阅消息超时")
	}
}
