package singleton

import "sync"

type singleton struct{}

var (
	goInstance   *Instance
	ins          *singleton
	once         sync.Once
	instanceOnce sync.Once
)

// GoInstance 使用 sync.Once 实现单例模式，返回全局唯一的 Instance
func GoInstance(name string) *Instance {
	instanceOnce.Do(func() {
		goInstance = &Instance{Name: name}
	})
	return goInstance
}

// 使用go 实现单例模式
func GetIns() *singleton {
	once.Do(func() {
		ins = &singleton{}
	})
	return ins
}
