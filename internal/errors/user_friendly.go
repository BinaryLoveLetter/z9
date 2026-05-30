package errors

import (
	"fmt"
	"strings"
)

// ============================================================================
// 用户友好错误系统
// ============================================================================

// ErrorCategory 错误分类
type ErrorCategory string

const (
	CategoryFile       ErrorCategory = "file"
	CategoryPermission ErrorCategory = "permission"
	CategoryParameter  ErrorCategory = "parameter"
	CategoryNetwork    ErrorCategory = "network"
	CategoryTimeout    ErrorCategory = "timeout"
	CategoryAuth       ErrorCategory = "auth"
	CategorySystem     ErrorCategory = "system"
	CategoryUnknown    ErrorCategory = "unknown"
)

// ErrorCode 错误代码
type ErrorCode string

const (
	// 文件错误 (F001-F099)
	CodeFileNotFound     ErrorCode = "F001"
	CodeFileExists       ErrorCode = "F002"
	CodeFilePermission   ErrorCode = "F003"
	CodeFileReadError    ErrorCode = "F004"
	CodeFileWriteError   ErrorCode = "F005"
	CodeFileDeleteError  ErrorCode = "F006"
	CodeDirNotFound      ErrorCode = "F007"
	CodeDirNotEmpty      ErrorCode = "F008"
	CodePathTraversal    ErrorCode = "F009"

	// 权限错误 (P001-P099)
	CodePermissionDenied  ErrorCode = "P001"
	CodePermissionTimeout ErrorCode = "P002"
	CodePermissionCancel  ErrorCode = "P003"

	// 参数错误 (A001-A099)
	CodeParamRequired  ErrorCode = "A001"
	CodeParamInvalid   ErrorCode = "A002"
	CodeParamType      ErrorCode = "A003"
	CodeParamRange     ErrorCode = "A004"

	// 网络错误 (N001-N099)
	CodeNetworkTimeout  ErrorCode = "N001"
	CodeNetworkRefused  ErrorCode = "N002"
	CodeNetworkDNS      ErrorCode = "N003"
	CodeNetworkProxy    ErrorCode = "N004"

	// 认证错误 (U001-U099)
	CodeAuthRequired    ErrorCode = "U001"
	CodeAuthInvalid     ErrorCode = "U002"
	CodeAuthExpired     ErrorCode = "U003"
	CodeAuthPermission  ErrorCode = "U004"

	// 系统错误 (S001-S099)
	CodeSystemMemory    ErrorCode = "S001"
	CodeSystemDisk      ErrorCode = "S002"
	CodeSystemCPU       ErrorCode = "S003"
	CodeSystemProcess   ErrorCode = "S004"

	// 工具错误 (T001-T099)
	CodeToolNotFound    ErrorCode = "T001"
	CodeToolExecution   ErrorCode = "T002"
	CodeToolTimeout     ErrorCode = "T003"
	CodeToolCancel      ErrorCode = "T004"
)

// UserFriendlyError 用户友好错误
type UserFriendlyError struct {
	Code        ErrorCode     `json:"code"`
	Category    ErrorCategory `json:"category"`
	Title       string        `json:"title"`
	Message     string        `json:"message"`
	Suggestion  string        `json:"suggestion"`
	Context     string        `json:"context,omitempty"`
	OriginalErr error         `json:"-"`
}

func (e *UserFriendlyError) Error() string {
	return e.Message
}

// ErrorMessages 错误消息映射
var ErrorMessages = map[ErrorCode]struct {
	Title      string
	Message    string
	Suggestion string
}{
	// 文件错误
	CodeFileNotFound: {
		Title:      "文件不存在",
		Message:    "找不到指定的文件或目录",
		Suggestion: "请检查文件路径是否正确，或确认文件是否存在",
	},
	CodeFileExists: {
		Title:      "文件已存在",
		Message:    "目标文件已存在",
		Suggestion: "请使用不同的文件名，或先删除现有文件",
	},
	CodeFilePermission: {
		Title:      "文件权限不足",
		Message:    "没有权限访问该文件",
		Suggestion: "请检查文件权限，或以管理员身份运行",
	},
	CodeFileReadError: {
		Title:      "文件读取失败",
		Message:    "无法读取文件内容",
		Suggestion: "请检查文件是否存在且有读取权限",
	},
	CodeFileWriteError: {
		Title:      "文件写入失败",
		Message:    "无法写入文件内容",
		Suggestion: "请检查磁盘空间和写入权限",
	},
	CodeFileDeleteError: {
		Title:      "文件删除失败",
		Message:    "无法删除文件",
		Suggestion: "请检查文件是否被占用或有删除权限",
	},
	CodeDirNotFound: {
		Title:      "目录不存在",
		Message:    "找不到指定的目录",
		Suggestion: "请检查目录路径是否正确，或创建该目录",
	},
	CodeDirNotEmpty: {
		Title:      "目录不为空",
		Message:    "目标目录不为空",
		Suggestion: "请先清空目录，或使用强制删除选项",
	},
	CodePathTraversal: {
		Title:      "路径遍历攻击",
		Message:    "检测到路径遍历攻击",
		Suggestion: "请使用安全的路径，避免使用 .. 等特殊字符",
	},

	// 权限错误
	CodePermissionDenied: {
		Title:      "权限被拒绝",
		Message:    "操作被用户拒绝",
		Suggestion: "请在权限弹窗中点击允许，或修改权限设置",
	},
	CodePermissionTimeout: {
		Title:      "权限超时",
		Message:    "权限请求超时",
		Suggestion: "请在规定时间内响应权限请求",
	},
	CodePermissionCancel: {
		Title:      "权限取消",
		Message:    "权限请求被取消",
		Suggestion: "操作已取消，如需继续请重新执行",
	},

	// 参数错误
	CodeParamRequired: {
		Title:      "缺少必需参数",
		Message:    "缺少必需的参数",
		Suggestion: "请提供所有必需的参数",
	},
	CodeParamInvalid: {
		Title:      "参数无效",
		Message:    "参数值无效",
		Suggestion: "请检查参数值是否符合要求",
	},
	CodeParamType: {
		Title:      "参数类型错误",
		Message:    "参数类型不匹配",
		Suggestion: "请提供正确类型的参数",
	},
	CodeParamRange: {
		Title:      "参数超出范围",
		Message:    "参数值超出允许范围",
		Suggestion: "请提供在允许范围内的参数值",
	},

	// 网络错误
	CodeNetworkTimeout: {
		Title:      "网络超时",
		Message:    "网络请求超时",
		Suggestion: "请检查网络连接，或稍后重试",
	},
	CodeNetworkRefused: {
		Title:      "连接被拒绝",
		Message:    "无法连接到服务器",
		Suggestion: "请检查服务器地址和端口是否正确",
	},
	CodeNetworkDNS: {
		Title:      "DNS 解析失败",
		Message:    "无法解析域名",
		Suggestion: "请检查域名是否正确，或检查 DNS 设置",
	},
	CodeNetworkProxy: {
		Title:      "代理错误",
		Message:    "代理连接失败",
		Suggestion: "请检查代理设置，或尝试直接连接",
	},

	// 认证错误
	CodeAuthRequired: {
		Title:      "需要认证",
		Message:    "需要登录或提供认证信息",
		Suggestion: "请登录或提供 API Key",
	},
	CodeAuthInvalid: {
		Title:      "认证无效",
		Message:    "认证信息无效",
		Suggestion: "请检查 API Key 或登录凭据是否正确",
	},
	CodeAuthExpired: {
		Title:      "认证过期",
		Message:    "认证信息已过期",
		Suggestion: "请重新登录或更新 API Key",
	},
	CodeAuthPermission: {
		Title:      "权限不足",
		Message:    "没有执行此操作的权限",
		Suggestion: "请确认账号有足够权限，或联系管理员",
	},

	// 系统错误
	CodeSystemMemory: {
		Title:      "内存不足",
		Message:    "系统内存不足",
		Suggestion: "请关闭其他程序释放内存，或增加系统内存",
	},
	CodeSystemDisk: {
		Title:      "磁盘空间不足",
		Message:    "磁盘空间不足",
		Suggestion: "请清理磁盘空间，或使用其他磁盘",
	},
	CodeSystemCPU: {
		Title:      "CPU 负载过高",
		Message:    "系统 CPU 负载过高",
		Suggestion: "请等待系统负载降低，或减少并发任务",
	},
	CodeSystemProcess: {
		Title:      "进程错误",
		Message:    "进程执行失败",
		Suggestion: "请检查进程是否正常运行，或重启程序",
	},

	// 工具错误
	CodeToolNotFound: {
		Title:      "工具不存在",
		Message:    "找不到指定的工具",
		Suggestion: "请检查工具名称是否正确，或查看可用工具列表",
	},
	CodeToolExecution: {
		Title:      "工具执行失败",
		Message:    "工具执行过程中发生错误",
		Suggestion: "请检查工具参数是否正确，或查看详细错误信息",
	},
	CodeToolTimeout: {
		Title:      "工具执行超时",
		Message:    "工具执行超时",
		Suggestion: "请检查任务是否过于复杂，或增加超时时间",
	},
	CodeToolCancel: {
		Title:      "工具执行取消",
		Message:    "工具执行被取消",
		Suggestion: "操作已取消，如需继续请重新执行",
	},
}

// ErrorCategoryNames 错误分类名称
var ErrorCategoryNames = map[ErrorCategory]string{
	CategoryFile:       "文件操作",
	CategoryPermission: "权限",
	CategoryParameter:  "参数",
	CategoryNetwork:    "网络",
	CategoryTimeout:    "超时",
	CategoryAuth:       "认证",
	CategorySystem:     "系统",
	CategoryUnknown:    "未知",
}

// NewUserFriendlyError 创建用户友好错误
func NewUserFriendlyError(code ErrorCode, context string, originalErr error) *UserFriendlyError {
	info, ok := ErrorMessages[code]
	if !ok {
		info = struct {
			Title      string
			Message    string
			Suggestion string
		}{
			Title:      "未知错误",
			Message:    "发生未知错误",
			Suggestion: "请稍后重试，或联系管理员",
		}
	}

	category := getCategoryFromCode(code)

	return &UserFriendlyError{
		Code:        code,
		Category:    category,
		Title:       info.Title,
		Message:     info.Message,
		Suggestion:  info.Suggestion,
		Context:     context,
		OriginalErr: originalErr,
	}
}

// getCategoryFromCode 根据错误代码获取分类
func getCategoryFromCode(code ErrorCode) ErrorCategory {
	switch {
	case strings.HasPrefix(string(code), "F"):
		return CategoryFile
	case strings.HasPrefix(string(code), "P"):
		return CategoryPermission
	case strings.HasPrefix(string(code), "A"):
		return CategoryParameter
	case strings.HasPrefix(string(code), "N"):
		return CategoryNetwork
	case strings.HasPrefix(string(code), "U"):
		return CategoryAuth
	case strings.HasPrefix(string(code), "S"):
		return CategorySystem
	case strings.HasPrefix(string(code), "T"):
		return CategoryUnknown
	default:
		return CategoryUnknown
	}
}

// FormatError 格式化错误
func FormatError(err *UserFriendlyError) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("【%s】%s\n", err.Title, err.Code))
	sb.WriteString(fmt.Sprintf("错误: %s\n", err.Message))

	if err.Context != "" {
		sb.WriteString(fmt.Sprintf("上下文: %s\n", err.Context))
	}

	sb.WriteString(fmt.Sprintf("建议: %s\n", err.Suggestion))

	return sb.String()
}

// FormatErrorJSON 格式化错误为 JSON
func FormatErrorJSON(err *UserFriendlyError) string {
	return fmt.Sprintf(`{
  "code": "%s",
  "category": "%s",
  "title": "%s",
  "message": "%s",
  "suggestion": "%s",
  "context": "%s"
}`, err.Code, err.Category, err.Title, err.Message, err.Suggestion, err.Context)
}

// ClassifyError 分类错误
func ClassifyError(err error) ErrorCode {
	if err == nil {
		return ""
	}

	msg := err.Error()

	switch {
	case strings.Contains(msg, "no such file") || strings.Contains(msg, "not found"):
		return CodeFileNotFound
	case strings.Contains(msg, "permission denied"):
		return CodeFilePermission
	case strings.Contains(msg, "already exists"):
		return CodeFileExists
	case strings.Contains(msg, "timeout"):
		return CodeNetworkTimeout
	case strings.Contains(msg, "connection refused"):
		return CodeNetworkRefused
	case strings.Contains(msg, "invalid") || strings.Contains(msg, "invalid argument"):
		return CodeParamInvalid
	case strings.Contains(msg, "required"):
		return CodeParamRequired
	case strings.Contains(msg, "unauthorized") || strings.Contains(msg, "401"):
		return CodeAuthInvalid
	case strings.Contains(msg, "forbidden") || strings.Contains(msg, "403"):
		return CodeAuthPermission
	default:
		return CodeToolExecution
	}
}

// WrapError 包装错误
func WrapError(err error, context string) *UserFriendlyError {
	if err == nil {
		return nil
	}

	code := ClassifyError(err)
	return NewUserFriendlyError(code, context, err)
}
