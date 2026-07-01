package main

import (
	"regexp"
	"strings"
)

// CompiledRule 编译后的规则，正则预编译，字符串预转小写
type CompiledRule struct {
	Name    string
	Sender  string         // 已转小写
	Subject string         // 已转小写
	Regex   *regexp.Regexp // nil 表示无正则
}

// CompileRules 预编译规则列表，启动时调用一次
func CompileRules(rules []Rule) ([]CompiledRule, error) {
	compiled := make([]CompiledRule, 0, len(rules))
	for _, r := range rules {
		cr := CompiledRule{
			Name:    r.Name,
			Sender:  strings.ToLower(r.Sender),
			Subject: strings.ToLower(r.Subject),
		}
		if r.Regex != "" {
			re, err := regexp.Compile(r.Regex)
			if err != nil {
				return nil, err
			}
			cr.Regex = re
		}
		compiled = append(compiled, cr)
	}
	return compiled, nil
}

// MatchEmail 返回所有匹配的规则
func MatchEmail(rules []CompiledRule, email EmailHeader) []CompiledRule {
	fromLower := strings.ToLower(email.From)
	subjLower := strings.ToLower(email.Subject)

	var matched []CompiledRule
	for _, r := range rules {
		if matchRule(r, fromLower, subjLower) {
			matched = append(matched, r)
		}
	}
	return matched
}

// matchRule 判断单条规则是否匹配（各字段为 AND 关系）
func matchRule(r CompiledRule, fromLower, subjLower string) bool {
	if r.Sender != "" && !strings.Contains(fromLower, r.Sender) {
		return false
	}
	if r.Subject != "" && !strings.Contains(subjLower, r.Subject) {
		return false
	}
	if r.Regex != nil && !r.Regex.MatchString(subjLower) {
		return false
	}
	// 规则所有字段都为空则匹配所有邮件
	return true
}
