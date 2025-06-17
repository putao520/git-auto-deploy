package branch

import (
	"git-auto-deploy/pkg/models"
	"testing"
)

// BenchmarkExactMatcher 测试精确匹配器的性能
func BenchmarkExactMatcher(b *testing.B) {
	matcher := &ExactMatcher{pattern: "main"}
	branch := "main"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matcher.Match(branch)
	}
}

// BenchmarkPrefixMatcher 测试前缀匹配器的性能
func BenchmarkPrefixMatcher(b *testing.B) {
	matcher := &PrefixMatcher{pattern: "feature/"}
	branch := "feature/user-authentication"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matcher.Match(branch)
	}
}

// BenchmarkSuffixMatcher 测试后缀匹配器的性能
func BenchmarkSuffixMatcher(b *testing.B) {
	matcher := &SuffixMatcher{pattern: "-prod"}
	branch := "release-prod"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matcher.Match(branch)
	}
}

// BenchmarkRegexMatcher 测试正则匹配器的性能
func BenchmarkRegexMatcher(b *testing.B) {
	matcher, _ := NewRegexMatcher("^(main|develop|release/.*)$")
	branch := "release/v1.0.0"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matcher.Match(branch)
	}
}

// BenchmarkCreateMatcher 测试匹配器创建的性能
func BenchmarkCreateMatcher(b *testing.B) {
	factory := NewMatcherFactory()
	tests := []struct {
		name      string
		matchType string
		pattern   string
	}{
		{"Exact", "exact", "main"},
		{"Prefix", "prefix", "feature/"},
		{"Suffix", "suffix", "-prod"},
		{"Regex", "regex", "^(main|develop)$"},
	}

	for _, test := range tests {
		b.Run(test.name, func(b *testing.B) {
			config := models.BranchFilterConfig{
				Type:    test.matchType,
				Pattern: test.pattern,
				Enabled: true,
			}
			for i := 0; i < b.N; i++ {
				factory.CreateMatcher(config)
			}
		})
	}
}
