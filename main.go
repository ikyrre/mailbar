package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/systray"
)

func main() {
	configPath := flag.String("config", "", "配置文件路径")
	flag.Parse()

	// 解析配置文件路径
	cfgFile := *configPath
	if cfgFile == "" {
		// 尝试当前目录
		if _, err := os.Stat("config.toml"); err == nil {
			cfgFile = "config.toml"
		} else {
			cfgFile = filepath.Join(ConfigDir(), "config.toml")
		}
	}

	cfg, err := LoadConfig(cfgFile)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	rules, err := CompileRules(cfg.Rules)
	if err != nil {
		log.Fatalf("编译规则失败: %v", err)
	}

	state := LoadState(StatePath())

	app := &App{
		cfg:    cfg,
		rules:  rules,
		state:  state,
		quitCh: make(chan struct{}),
	}

	systray.Run(app.onReady, app.onExit)
}

// App 应用主结构
type App struct {
	cfg      *Config
	rules    []CompiledRule
	state    *State
	quitCh   chan struct{}
	lastCheck time.Time
}

func (a *App) onReady() {
	systray.SetTemplateIcon(iconNormal, iconNormal)
	systray.SetTitle("")
	systray.SetTooltip("mailbar - 邮件检查器")

	a.rebuildMenu(nil, "")

	// 启动检查循环
	go a.runCheckLoop()

	// 立即执行一次检查
	go a.doCheck()
}

func (a *App) onExit() {
	_ = SaveState(StatePath(), a.state)
}

// rebuildMenu 重建菜单栏内容
func (a *App) rebuildMenu(matches []MatchedEmail, errMsg string) {
	systray.ResetMenu()

	// 状态行
	if errMsg != "" {
		systray.AddMenuItem("⚠ "+errMsg, "")
	} else {
		systray.AddMenuItem("✓ 运行中", "")
	}

	if !a.lastCheck.IsZero() {
		systray.AddMenuItem("上次检查: "+a.lastCheck.Format("15:04:05"), "")
	}

	systray.AddSeparator()

	// 匹配到的邮件
	if len(matches) > 0 {
		for _, m := range matches {
			title := fmt.Sprintf("[%s] %s", m.RuleName, truncate(m.Email.Subject, 30))
			systray.AddMenuItem(title, m.Email.From)
		}
		systray.AddSeparator()
	}

	// 操作按钮
	mCheck := systray.AddMenuItem("立即检查", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "")

	// 菜单点击处理
	go func() {
		for {
			select {
			case <-mCheck.ClickedCh:
				go a.doCheck()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

// runCheckLoop 定时检查循环
func (a *App) runCheckLoop() {
	ticker := time.NewTicker(time.Duration(a.cfg.CheckInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.doCheck()
		case <-a.quitCh:
			return
		}
	}
}

// doCheck 执行一次邮件检查
func (a *App) doCheck() {
	emails, err := FetchNewEmails(a.cfg, a.state)
	a.lastCheck = time.Now()

	if err != nil {
		log.Printf("检查失败: %v", err)
		a.rebuildMenu(nil, err.Error())
		return
	}

	// 匹配规则
	var allMatches []MatchedEmail
	for _, email := range emails {
		matched := MatchEmail(a.rules, email)
		for _, r := range matched {
			allMatches = append(allMatches, MatchedEmail{
				Email:    email,
				RuleName: r.Name,
			})
		}
	}

	// 更新图标和标题
	if len(allMatches) > 0 {
		systray.SetTemplateIcon(iconAlert, iconAlert)
		systray.SetTitle(fmt.Sprintf("%d", len(allMatches)))
	} else {
		systray.SetTemplateIcon(iconNormal, iconNormal)
		systray.SetTitle("")
	}

	a.rebuildMenu(allMatches, "")

	// 发送通知
	if len(allMatches) > 0 {
		go NotifyMatches(allMatches, &a.cfg.Notify)
	}

	// 保存状态
	_ = SaveState(StatePath(), a.state)
}

// truncate 截断字符串到指定长度
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
