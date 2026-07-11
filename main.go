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
		cfg:      cfg,
		rules:    rules,
		state:    state,
		checkCh:  make(chan struct{}, 1),
	}

	systray.Run(app.onReady, app.onExit)
}

// App 应用主结构
type App struct {
	cfg      *Config
	rules    []CompiledRule
	state    *State
	checkCh  chan struct{} // 手动触发检查的信号

	// 菜单项引用（创建一次，动态更新标题）
	mStatus    *systray.MenuItem
	mLastCheck *systray.MenuItem
	mSlots     []*systray.MenuItem // 匹配邮件的槽位
}

const maxSlots = 5 // 菜单栏最多显示的匹配邮件数

func (a *App) onReady() {
	systray.SetTemplateIcon(iconNormal, iconNormal)
	systray.SetTitle("")
	systray.SetTooltip("mailbar - 邮件检查器")

	// 创建固定的菜单项（仅创建一次）
	a.mStatus = systray.AddMenuItem("✓ 运行中", "")
	a.mLastCheck = systray.AddMenuItem("上次检查: -", "")
	systray.AddSeparator()

	// 预分配邮件槽位（初始隐藏）
	a.mSlots = make([]*systray.MenuItem, maxSlots)
	for i := 0; i < maxSlots; i++ {
		a.mSlots[i] = systray.AddMenuItem("", "")
		a.mSlots[i].Hide()
	}
	systray.AddSeparator()

	mCheck := systray.AddMenuItem("立即检查", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "")

	// 点击处理（单一 goroutine，避免重复创建）
	go func() {
		for {
			select {
			case <-mCheck.ClickedCh:
				select {
				case a.checkCh <- struct{}{}:
				default:
				}
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	// 启动检查循环（包含定时器和手动触发）
	go a.runCheckLoop()

	// 立即执行一次检查
	select {
	case a.checkCh <- struct{}{}:
	default:
	}
}

func (a *App) onExit() {
	_ = SaveState(StatePath(), a.state)
}

// runCheckLoop 定时 + 手动触发的检查循环
func (a *App) runCheckLoop() {
	ticker := time.NewTicker(time.Duration(a.cfg.CheckInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.doCheck()
		case <-a.checkCh:
			a.doCheck()
		}
	}
}

// doCheck 执行一次邮件检查
func (a *App) doCheck() {
	log.Printf("开始检查邮件...")
	emails, err := FetchNewEmails(a.cfg, a.state)

	if err != nil {
		log.Printf("检查失败: %v", err)
		a.mStatus.SetTitle("⚠ " + err.Error())
		a.mLastCheck.SetTitle("上次检查: " + time.Now().Format("15:04:05"))
		a.hideAllSlots()
		return
	}

	log.Printf("获取到 %d 封新邮件", len(emails))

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

	log.Printf("匹配到 %d 条规则命中", len(allMatches))

	// 更新图标和标题
	if len(allMatches) > 0 {
		systray.SetTemplateIcon(iconAlert, iconAlert)
		systray.SetTitle(fmt.Sprintf("%d", len(allMatches)))
	} else {
		systray.SetTemplateIcon(iconNormal, iconNormal)
		systray.SetTitle("")
	}

	// 更新菜单项文本（不重建菜单）
	a.mStatus.SetTitle("✓ 运行中")
	a.mLastCheck.SetTitle("上次检查: " + time.Now().Format("15:04:05"))

	// 更新邮件槽位
	a.updateSlots(allMatches)

	// 发送通知
	if len(allMatches) > 0 {
		go NotifyMatches(allMatches, &a.cfg.Notify)
	}

	// 保存状态
	_ = SaveState(StatePath(), a.state)
}

// updateSlots 更新匹配邮件的槽位显示
func (a *App) updateSlots(matches []MatchedEmail) {
	for i := 0; i < maxSlots; i++ {
		if i < len(matches) {
			m := matches[i]
			title := fmt.Sprintf("[%s] %s", m.RuleName, truncate(m.Email.Subject, 30))
			a.mSlots[i].SetTitle(title)
			a.mSlots[i].SetTooltip(m.Email.From)
			a.mSlots[i].Show()
		} else {
			a.mSlots[i].Hide()
		}
	}
}

// hideAllSlots 隐藏所有邮件槽位
func (a *App) hideAllSlots() {
	for i := 0; i < maxSlots; i++ {
		a.mSlots[i].Hide()
	}
}

// truncate 截断字符串到指定长度
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
