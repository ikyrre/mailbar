package main

import (
	"testing"
)

func TestCompileRules(t *testing.T) {
	rules := []Rule{
		{Name: "发件人匹配", Sender: "Boss@Company.com"},
		{Name: "标题匹配", Subject: "Urgent"},
		{Name: "正则匹配", Regex: "(?i)build failed"},
		{Name: "组合匹配", Sender: "ci@co.com", Subject: "error"},
	}

	compiled, err := CompileRules(rules)
	if err != nil {
		t.Fatalf("编译规则失败: %v", err)
	}

	if len(compiled) != 4 {
		t.Fatalf("期望 4 条规则，得到 %d", len(compiled))
	}

	// 验证 Sender 已转小写
	if compiled[0].Sender != "boss@company.com" {
		t.Errorf("Sender 应转小写: %s", compiled[0].Sender)
	}

	// 验证 Subject 已转小写
	if compiled[1].Subject != "urgent" {
		t.Errorf("Subject 应转小写: %s", compiled[1].Subject)
	}

	// 验证正则已编译
	if compiled[2].Regex == nil {
		t.Error("正则应已编译")
	}
}

func TestCompileRules_InvalidRegex(t *testing.T) {
	rules := []Rule{
		{Name: "无效正则", Regex: "[invalid"},
	}

	_, err := CompileRules(rules)
	if err == nil {
		t.Error("期望正则编译失败")
	}
}

func TestMatchEmail_SenderOnly(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "老板", Sender: "boss@co.com"},
	})

	email := EmailHeader{From: "Boss <boss@co.com>", Subject: "Hello"}
	matched := MatchEmail(rules, email)

	if len(matched) != 1 {
		t.Fatalf("期望匹配 1 条规则，得到 %d", len(matched))
	}
	if matched[0].Name != "老板" {
		t.Errorf("期望规则名 '老板'，得到 '%s'", matched[0].Name)
	}
}

func TestMatchEmail_SubjectOnly(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "紧急", Subject: "urgent"},
	})

	email := EmailHeader{From: "test@test.com", Subject: "URGENT: Fix this"}
	matched := MatchEmail(rules, email)

	if len(matched) != 1 {
		t.Fatalf("期望匹配 1 条规则，得到 %d", len(matched))
	}
}

func TestMatchEmail_Regex(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "CI告警", Regex: "(?i)(build failed|pipeline.*error)"},
	})

	tests := []struct {
		subject string
		want    int
	}{
		{"Build Failed on main", 1},
		{"pipeline error in stage 3", 1},
		{"All good", 0},
	}

	for _, tt := range tests {
		email := EmailHeader{From: "ci@co.com", Subject: tt.subject}
		matched := MatchEmail(rules, email)
		if len(matched) != tt.want {
			t.Errorf("标题 '%s': 期望 %d 匹配，得到 %d", tt.subject, tt.want, len(matched))
		}
	}
}

func TestMatchEmail_CombinedAND(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "组合", Sender: "ci@co.com", Subject: "error"},
	})

	tests := []struct {
		from    string
		subject string
		want    int
	}{
		{"ci@co.com", "Build error", 1},       // 两者都匹配
		{"ci@co.com", "Build success", 0},      // 仅发件人匹配
		{"boss@co.com", "Build error", 0},      // 仅标题匹配
		{"boss@co.com", "Build success", 0},    // 都不匹配
	}

	for _, tt := range tests {
		email := EmailHeader{From: tt.from, Subject: tt.subject}
		matched := MatchEmail(rules, email)
		if len(matched) != tt.want {
			t.Errorf("From='%s', Subject='%s': 期望 %d 匹配，得到 %d",
				tt.from, tt.subject, tt.want, len(matched))
		}
	}
}

func TestMatchEmail_NoMatch(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "老板", Sender: "boss@co.com"},
		{Name: "紧急", Subject: "urgent"},
	})

	email := EmailHeader{From: "friend@gmail.com", Subject: "Hello world"}
	matched := MatchEmail(rules, email)

	if len(matched) != 0 {
		t.Errorf("期望无匹配，得到 %d", len(matched))
	}
}

func TestMatchEmail_EmptyRule(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "全匹配"},
	})

	email := EmailHeader{From: "anyone@any.com", Subject: "Anything"}
	matched := MatchEmail(rules, email)

	if len(matched) != 1 {
		t.Fatalf("空规则应匹配所有邮件，得到 %d", len(matched))
	}
}

func TestMatchEmail_MultipleRules(t *testing.T) {
	rules, _ := CompileRules([]Rule{
		{Name: "规则A", Sender: "boss@co.com"},
		{Name: "规则B", Subject: "urgent"},
		{Name: "规则C", Sender: "boss@co.com", Subject: "urgent"},
	})

	email := EmailHeader{From: "boss@co.com", Subject: "Urgent: Fix now"}
	matched := MatchEmail(rules, email)

	if len(matched) != 3 {
		t.Errorf("期望 3 条规则匹配，得到 %d", len(matched))
	}
}
