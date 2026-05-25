package app

import "github.com/alaric-ai/alaric/internal/vault"

func webSafeRuntimeEvent(evt map[string]any) map[string]any {
	if evt == nil {
		return nil
	}
	out := make(map[string]any, len(evt))
	for key, val := range evt {
		out[key] = webSafeEventValue(val)
	}
	return out
}

func webSafeEventValue(value any) any {
	switch v := value.(type) {
	case string:
		return webSafeEventString(v)
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, val := range v {
			out[key] = webSafeEventValue(val)
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(v))
		for key, val := range v {
			out[key] = webSafeEventString(val)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = webSafeEventValue(val)
		}
		return out
	case []string:
		out := make([]string, len(v))
		for i, val := range v {
			out[i] = webSafeEventString(val)
		}
		return out
	case *webPermissionDiff:
		return webSafePermissionDiff(v)
	case webPermissionDiff:
		return *webSafePermissionDiff(&v)
	case *webTestSummary:
		return webSafeTestSummary(v)
	case webTestSummary:
		return *webSafeTestSummary(&v)
	default:
		return value
	}
}

func webSafeEventString(text string) string {
	return vault.ScrubSecrets(text)
}

func webSafePermissionDiff(diff *webPermissionDiff) *webPermissionDiff {
	if diff == nil {
		return nil
	}
	out := &webPermissionDiff{
		File:      webSafeEventString(diff.File),
		Kind:      webSafeEventString(diff.Kind),
		Summary:   webSafeEventString(diff.Summary),
		Truncated: diff.Truncated,
	}
	if len(diff.Lines) > 0 {
		out.Lines = make([]webPermissionDiffLine, 0, len(diff.Lines))
		for _, line := range diff.Lines {
			out.Lines = append(out.Lines, webPermissionDiffLine{
				Type: webSafeEventString(line.Type),
				Text: webSafeEventString(line.Text),
			})
		}
	}
	return out
}

func webSafeTestSummary(summary *webTestSummary) *webTestSummary {
	if summary == nil {
		return nil
	}
	out := &webTestSummary{
		Command: webSafeEventString(summary.Command),
		Status:  webSafeEventString(summary.Status),
	}
	if len(summary.Packages) > 0 {
		out.Packages = make([]webTestPackageInfo, 0, len(summary.Packages))
		for _, pkg := range summary.Packages {
			out.Packages = append(out.Packages, webTestPackageInfo{
				Package:  webSafeEventString(pkg.Package),
				Status:   webSafeEventString(pkg.Status),
				Duration: webSafeEventString(pkg.Duration),
			})
		}
	}
	if len(summary.Failures) > 0 {
		out.Failures = make([]string, 0, len(summary.Failures))
		for _, failure := range summary.Failures {
			out.Failures = append(out.Failures, webSafeEventString(failure))
		}
	}
	return out
}
