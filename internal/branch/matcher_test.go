package branch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExactMatcher_Match(t *testing.T) {
	matcher := &ExactMatcher{pattern: "main"}

	tests := []struct {
		name     string
		branch   string
		expected bool
	}{
		{
			name:     "完全匹配",
			branch:   "main",
			expected: true,
		},
		{
			name:     "大小写不匹配",
			branch:   "Main",
			expected: false,
		},
		{
			name:     "包含但不完全匹配",
			branch:   "main-feature",
			expected: false,
		},
		{
			name:     "空分支",
			branch:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.Match(tt.branch)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPrefixMatcher_Match(t *testing.T) {
	matcher := &PrefixMatcher{pattern: "feature/"}

	tests := []struct {
		name     string
		branch   string
		expected bool
	}{
		{
			name:     "匹配前缀",
			branch:   "feature/user-auth",
			expected: true,
		},
		{
			name:     "完全等于前缀",
			branch:   "feature/",
			expected: true,
		},
		{
			name:     "不匹配前缀",
			branch:   "bugfix/security",
			expected: false,
		},
		{
			name:     "部分匹配但不是前缀",
			branch:   "my-feature/test",
			expected: false,
		},
		{
			name:     "空分支",
			branch:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.Match(tt.branch)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSuffixMatcher_Match(t *testing.T) {
	matcher := &SuffixMatcher{pattern: "-prod"}

	tests := []struct {
		name     string
		branch   string
		expected bool
	}{
		{
			name:     "匹配后缀",
			branch:   "release-prod",
			expected: true,
		},
		{
			name:     "完全等于后缀",
			branch:   "-prod",
			expected: true,
		},
		{
			name:     "不匹配后缀",
			branch:   "release-dev",
			expected: false,
		},
		{
			name:     "部分匹配但不是后缀",
			branch:   "release-prod-backup",
			expected: false,
		},
		{
			name:     "空分支",
			branch:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.Match(tt.branch)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRegexMatcher_Match(t *testing.T) {
	// 测试有效的正则表达式
	matcher, err := NewRegexMatcher("^(main|develop|release/.*)$")
	require.NoError(t, err)

	tests := []struct {
		name     string
		branch   string
		expected bool
	}{
		{
			name:     "匹配main",
			branch:   "main",
			expected: true,
		},
		{
			name:     "匹配develop",
			branch:   "develop",
			expected: true,
		},
		{
			name:     "匹配release分支",
			branch:   "release/v1.0.0",
			expected: true,
		},
		{
			name:     "不匹配feature分支",
			branch:   "feature/user-auth",
			expected: false,
		},
		{
			name:     "不匹配空分支",
			branch:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.Match(tt.branch)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRegexMatcher_InvalidPattern(t *testing.T) {
	// 测试无效的正则表达式
	_, err := NewRegexMatcher("[invalid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "BRANCH_FILTER_ERROR")
}

func TestCreateMatcher(t *testing.T) {
	tests := []struct {
		name         string
		matchType    string
		pattern      string
		expectedType string
		expectError  bool
	}{
		{
			name:         "创建精确匹配器",
			matchType:    "exact",
			pattern:      "main",
			expectedType: "*branch.ExactMatcher",
			expectError:  false,
		},
		{
			name:         "创建前缀匹配器",
			matchType:    "prefix",
			pattern:      "feature/",
			expectedType: "*branch.PrefixMatcher",
			expectError:  false,
		},
		{
			name:         "创建后缀匹配器",
			matchType:    "suffix",
			pattern:      "-prod",
			expectedType: "*branch.SuffixMatcher",
			expectError:  false,
		},
		{
			name:         "创建正则匹配器",
			matchType:    "regex",
			pattern:      "^main$",
			expectedType: "*branch.RegexMatcher",
			expectError:  false,
		},
		{
			name:         "不支持的匹配类型",
			matchType:    "invalid",
			pattern:      "test",
			expectedType: "",
			expectError:  true,
		},
		{
			name:         "无效的正则表达式",
			matchType:    "regex",
			pattern:      "[invalid",
			expectedType: "",
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matcher, err := CreateMatcher(tt.matchType, tt.pattern)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, matcher)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, matcher)
				// 检查类型（简单的类型检查）
				switch tt.matchType {
				case "exact":
					_, ok := matcher.(*ExactMatcher)
					assert.True(t, ok)
				case "prefix":
					_, ok := matcher.(*PrefixMatcher)
					assert.True(t, ok)
				case "suffix":
					_, ok := matcher.(*SuffixMatcher)
					assert.True(t, ok)
				case "regex":
					_, ok := matcher.(*RegexMatcher)
					assert.True(t, ok)
				}
			}
		})
	}
}

func TestMatcher_Integration(t *testing.T) {
	// 集成测试：测试不同类型的匹配器配合使用
	testCases := []struct {
		name      string
		matchType string
		pattern   string
		branches  map[string]bool // branch -> expected result
	}{
		{
			name:      "生产环境分支策略",
			matchType: "regex",
			pattern:   "^(main|release/.+|hotfix/.+)$",
			branches: map[string]bool{
				"main":                true,
				"release/v1.0.0":      true,
				"release/v2.1.3":      true,
				"hotfix/security-fix": true,
				"develop":             false,
				"feature/new-ui":      false,
				"bugfix/login-issue":  false,
			},
		},
		{
			name:      "开发环境分支策略",
			matchType: "prefix",
			pattern:   "dev",
			branches: map[string]bool{
				"develop":        true,
				"dev-feature":    true,
				"dev/experiment": true,
				"main":           false,
				"feature-dev":    false,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matcher, err := CreateMatcher(tc.matchType, tc.pattern)
			require.NoError(t, err)

			for branch, expected := range tc.branches {
				result := matcher.Match(branch)
				assert.Equal(t, expected, result,
					"分支 '%s' 应该匹配结果为 %v，但得到 %v", branch, expected, result)
			}
		})
	}
}
