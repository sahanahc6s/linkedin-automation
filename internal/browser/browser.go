package browser

import (
	"fmt"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"github.com/sahanahc6s/linkedin-automation/internal/config"
	"github.com/sahanahc6s/linkedin-automation/internal/logger"
)

func Launch(cfg *config.Config, log *logger.Logger) (*rod.Browser, error) {
	log.Info("Launching browser")

	l := launcher.New().
	Leakless(false). // 🔑 disable leakless to avoid Windows Defender issue
	Headless(cfg.Browser.Headless).
	Set(
		"window-size",
		fmt.Sprintf("%d,%d", cfg.Browser.WindowWidth, cfg.Browser.WindowHeight),
	)


	if cfg.Browser.UserAgent != "" {
		l = l.Set("user-agent", cfg.Browser.UserAgent)
	}

	url, err := l.Launch()
	if err != nil {
		return nil, err
	}

	browser := rod.New().ControlURL(url)

	if err := browser.Connect(); err != nil {
		return nil, err
	}

	log.Info("Browser launched successfully")
	return browser, nil
}
