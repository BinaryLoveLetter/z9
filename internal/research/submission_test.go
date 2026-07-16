package research_test

import (
	"reflect"
	"testing"

	"github.com/alaric-ai/alaric/internal/research"
)

func TestParseSubmissionInputNormalizesOnlyUnambiguousCoverageAliases(t *testing.T) {
	input := validLocalizedSubmissionInput()
	submission, err := research.ParseSubmissionInput(input)
	if err != nil {
		t.Fatalf("ParseSubmissionInput() error = %v", err)
	}

	got := make([]string, 0, len(submission.Coverage))
	for _, item := range submission.Coverage {
		got = append(got, item.Area)
	}
	want := []string{
		"profile",
		"profile",
		"profile",
		"content_samples",
		"content_samples",
		"performance_patterns",
		"audience",
		"next_content",
		"账号定位与受众",
		"页面结构与内容分区",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalized coverage areas = %#v, want %#v", got, want)
	}
}

func TestParseSubmissionInputAcceptsOptionalVerifiableSampleLocators(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		fields map[string]any
	}{
		{name: "stable id", fields: map[string]any{"stable_id": "work-1"}},
		{name: "permalink", fields: map[string]any{"permalink": "https://www.douyin.com/video/work-1"}},
		{name: "evidence locator", fields: map[string]any{"evidence_locator": "read-1#work-card-1"}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			input := validLocalizedSubmissionInput()
			sample := input["samples"].([]any)[0].(map[string]any)
			for key, value := range testCase.fields {
				sample[key] = value
			}
			if _, err := research.ParseSubmissionInput(input); err != nil {
				t.Fatalf("verifiable sample locator was rejected: %v", err)
			}
		})
	}
}

func TestParseSubmissionInputRejectsInvalidOrUnboundSampleLocators(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		fields map[string]any
	}{
		{name: "invalid permalink", fields: map[string]any{"permalink": "javascript:alert(1)"}},
		{name: "unbound evidence locator", fields: map[string]any{"evidence_locator": "read-unknown#work-card-1"}},
		{name: "empty evidence locator suffix", fields: map[string]any{"evidence_locator": "read-1#"}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			input := validLocalizedSubmissionInput()
			sample := input["samples"].([]any)[0].(map[string]any)
			for key, value := range testCase.fields {
				sample[key] = value
			}
			if _, err := research.ParseSubmissionInput(input); err == nil {
				t.Fatalf("invalid sample locator was accepted: %#v", sample)
			}
		})
	}
}

func validLocalizedSubmissionInput() map[string]any {
	return map[string]any{
		"coverage": []any{
			map[string]any{"area": "账号定位", "summary": "账号定位", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "账号基本信息", "summary": "账号基本信息", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "账号信息", "summary": "账号信息", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "作品样本", "summary": "代表作品", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "作品样本采集", "summary": "样本采集", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "表现规律", "summary": "表现模式", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "受众画像", "summary": "受众推断", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "下一条视频", "summary": "下一条内容", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "账号定位与受众", "summary": "组合领域保持原样", "evidence_refs": []any{"read-1"}},
			map[string]any{"area": "页面结构与内容分区", "summary": "非 canonical 领域保持原样", "evidence_refs": []any{"read-1"}},
		},
		"facts":        []any{map[string]any{"statement": "可观察事实", "evidence_refs": []any{"read-1"}}},
		"inferences":   []any{map[string]any{"statement": "基于事实的推断", "evidence_refs": []any{"read-1"}}},
		"missing_data": []any{"缺少完整后台数据"},
		"samples": []any{
			map[string]any{"title": "作品一", "observation": "作品观察", "evidence_refs": []any{"read-1"}},
		},
		"synthesis":       "综合不同页面观察形成内容规律，同时保留公开页面无法验证的数据限制。",
		"recommendations": []any{map[string]any{"type": "next_content", "action": "制作下一条内容", "rationale": "延续已观察规律", "evidence_refs": []any{"read-1"}}},
	}
}
