package robot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	_RobotURL = "https://oapi.dingtalk.com/robot/send?access_token=a3c088934af0b084d1d7f18f98ffacfcdd18f560752711e2d37044b943bc21d4"
)

type Content struct {
	Level  string `json:"level,omitempty"`
	Method string `json:"method,omitempty"`
	Msg    string `json:"msg,omitempty"`
	Svc    string `json:"svc,omitempty"`
	Code   int    `json:"code,omitempty"`
	Tid    string `json:"tid,omitempty"`
}

type Markdown struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type ActionCard struct {
	Title          string `json:"title"`
	Text           string `json:"text"`
	HideAvatar     string `json:"hideAvatar"`
	BtnOrientation string `json:"btnOrientation"`
	SingleTitle    string `json:"singleTitle"`
	SingleURL      string `json:"singleURL"`
	Btns           []Btn  `json:"btns"`
}

type Btn struct {
	Title     string `json:"title"`
	ActionURL string `json:"actionURL"`
}

type atMobiles struct {
	// 导出字段，否则 json.Marshal 会忽略该字段，@指定手机号将不生效
	Phones []string `json:"atMobiles"`
}

type Link struct {
	Title      string `json:"title"`
	Text       string `json:"text"`
	PicURL     string `json:"PicUrl"`
	MessageURL string `json:"messageUrl"`
}

type RobotMsg struct {
	Msgtype    string     `json:"msgtype"`
	Markdown   Markdown   `json:"markdown"`
	ActionCard ActionCard `json:"actionCard"`
	Link       Link       `json:"link"`
	At         atMobiles  `json:"at"`
	IsAtAll    bool       `json:"isAtAll"`
}

func Send(msg *RobotMsg) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	resp, err := http.Post(_RobotURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("send robot message failed, status: %s", resp.Status)
	}

	return nil
}
