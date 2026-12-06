package instruct

// 禁止内联
//
//go:noinline
func Test1() {

}

// 禁止进行竞态检测
//
//go:norace
func Test2() {

}

// 禁止编译器对其做逃逸分析
// 注意：//go:noescape 只能用于没有函数体的函数声明（由汇编或外部实现），
// 普通 Go 函数加上该指令会导致编译失败，这里保留示例说明。
func Test3() {

}

// 禁止内联
//
//go:noinline
func Test4() {

}
