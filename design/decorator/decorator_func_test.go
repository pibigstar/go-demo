package decorator

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuth(t *testing.T) {
	handler := Auth(f)

	// 携带正确 token，应返回 Hello World
	req := httptest.NewRequest(http.MethodGet, "/?token=pi", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("期望状态码 200，实际 %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Hello World") {
		t.Fatalf("响应内容不符合预期: %s", rec.Body.String())
	}

	// 未携带 token，应返回 403
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("期望状态码 403，实际 %d", rec.Code)
	}
}

func TestReflectDecorator(t *testing.T) {
	type MyFoo func(int, int, int) int
	var myfoo MyFoo
	Decorator(&myfoo, foo)
	myfoo(1, 2, 3)

	mybar := bar
	Decorator(&mybar, bar)
	mybar("hello", "world!")
}
