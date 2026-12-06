package goleak

import (
	"testing"

	"go.uber.org/goleak"
)

// newLeak 启动一个会一直阻塞的 goroutine，返回停止函数用于清理
func newLeak() (stop func()) {
	ch := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ch
	}()
	return func() {
		close(ch)
		<-done
	}
}

// 直接执行并不能发现goroutine泄漏问题
func TestLeak(t *testing.T) {
	stop := newLeak()
	defer stop()
}

// goroutine 泄漏检测：先用 Find 检测到泄漏，清理后再确认无泄漏
func TestGoLeak(t *testing.T) {
	stop := newLeak()

	if err := goleak.Find(); err == nil {
		stop()
		t.Fatal("应检测到未退出的 goroutine")
	}

	stop()
	goleak.VerifyNone(t)
}

// 集成到TestMain中
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
