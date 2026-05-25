package harness

// TDDLoop TDD 自动修复循环
// 检测测试失败/build错误 → 通知模型 → 模型修复 → 重试 → 循环直到通过
type TDDLoop struct {
	Active      bool
	Mode        string // "test" or "build"
	MaxRetries  int    // 默认 3
	RetryCount  int
	LastTestCmd string   // 最后一次执行的命令
	FailedTests []string // 失败的测试/错误列表
	ErrorOutput string   // 最后一次失败的详细输出
}

// Reset 重置 TDD 循环状态
func (t *TDDLoop) Reset() {
	t.Active = false
	t.Mode = ""
	t.RetryCount = 0
	t.LastTestCmd = ""
	t.FailedTests = nil
	t.ErrorOutput = ""
}
