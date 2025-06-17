package branch

import (
	"regexp"
	"strings"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// Matcher 分支匹配器接口
type Matcher interface {
	Match(branchName string) bool
	GetPattern() string
}

// MatcherFactory 匹配器工厂
type MatcherFactory struct{}

// NewMatcherFactory 创建匹配器工厂
func NewMatcherFactory() *MatcherFactory {
	return &MatcherFactory{}
}

// CreateMatcher 根据配置创建匹配器
func (f *MatcherFactory) CreateMatcher(config models.BranchFilterConfig) (Matcher, error) {
	switch config.Type {
	case "exact":
		return NewExactMatcher(config.Pattern), nil
	case "prefix":
		return NewPrefixMatcher(config.Pattern), nil
	case "suffix":
		return NewSuffixMatcher(config.Pattern), nil
	case "regex":
		return NewRegexMatcher(config.Pattern)
	default:
		return nil, errors.ErrBranchFilterInvalidPattern(config.Pattern, nil)
	}
}

// ExactMatcher 精确匹配器
type ExactMatcher struct {
	pattern string
}

// NewExactMatcher 创建精确匹配器
func NewExactMatcher(pattern string) *ExactMatcher {
	return &ExactMatcher{
		pattern: pattern,
	}
}

// Match 执行精确匹配
func (m *ExactMatcher) Match(branchName string) bool {
	return m.pattern == branchName
}

// GetPattern 获取匹配模式
func (m *ExactMatcher) GetPattern() string {
	return m.pattern
}

// PrefixMatcher 前缀匹配器
type PrefixMatcher struct {
	pattern string
}

// NewPrefixMatcher 创建前缀匹配器
func NewPrefixMatcher(pattern string) *PrefixMatcher {
	return &PrefixMatcher{
		pattern: pattern,
	}
}

// Match 执行前缀匹配
func (m *PrefixMatcher) Match(branchName string) bool {
	return strings.HasPrefix(branchName, m.pattern)
}

// GetPattern 获取匹配模式
func (m *PrefixMatcher) GetPattern() string {
	return m.pattern
}

// SuffixMatcher 后缀匹配器
type SuffixMatcher struct {
	pattern string
}

// NewSuffixMatcher 创建后缀匹配器
func NewSuffixMatcher(pattern string) *SuffixMatcher {
	return &SuffixMatcher{
		pattern: pattern,
	}
}

// Match 执行后缀匹配
func (m *SuffixMatcher) Match(branchName string) bool {
	return strings.HasSuffix(branchName, m.pattern)
}

// GetPattern 获取匹配模式
func (m *SuffixMatcher) GetPattern() string {
	return m.pattern
}

// RegexMatcher 正则表达式匹配器
type RegexMatcher struct {
	pattern string
	regex   *regexp.Regexp
}

// NewRegexMatcher 创建正则表达式匹配器
func NewRegexMatcher(pattern string) (*RegexMatcher, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, errors.ErrBranchFilterInvalidPattern(pattern, err)
	}

	return &RegexMatcher{
		pattern: pattern,
		regex:   regex,
	}, nil
}

// Match 执行正则表达式匹配
func (m *RegexMatcher) Match(branchName string) bool {
	return m.regex.MatchString(branchName)
}

// GetPattern 获取匹配模式
func (m *RegexMatcher) GetPattern() string {
	return m.pattern
}

// Filter 分支过滤器
type Filter struct {
	matcher Matcher
	enabled bool
}

// NewFilter 创建分支过滤器
func NewFilter(config models.BranchFilterConfig) (*Filter, error) {
	var matcher Matcher
	var err error

	if config.Enabled {
		factory := NewMatcherFactory()
		matcher, err = factory.CreateMatcher(config)
		if err != nil {
			return nil, err
		}
	}

	return &Filter{
		matcher: matcher,
		enabled: config.Enabled,
	}, nil
}

// ShouldProcess 判断是否应该处理该分支
func (f *Filter) ShouldProcess(branchName string) bool {
	// 如果过滤器未启用，则处理所有分支
	if !f.enabled {
		return true
	}

	// 如果没有匹配器，则不处理任何分支
	if f.matcher == nil {
		return false
	}

	// 使用匹配器判断是否匹配
	return f.matcher.Match(branchName)
}

// GetMatchPattern 获取匹配模式
func (f *Filter) GetMatchPattern() string {
	if f.matcher == nil {
		return ""
	}
	return f.matcher.GetPattern()
}

// IsEnabled 获取过滤器是否启用
func (f *Filter) IsEnabled() bool {
	return f.enabled
}

// ValidateBranch 验证分支并返回错误信息
func (f *Filter) ValidateBranch(branchName string) error {
	if !f.ShouldProcess(branchName) {
		return errors.ErrBranchFilterNotMatched(branchName, f.GetMatchPattern())
	}
	return nil
}

// CreateMatcher 便利函数，直接根据类型和模式创建匹配器
func CreateMatcher(matchType, pattern string) (Matcher, error) {
	config := models.BranchFilterConfig{
		Type:    matchType,
		Pattern: pattern,
		Enabled: true,
	}
	factory := NewMatcherFactory()
	return factory.CreateMatcher(config)
}
