package main

import (
	"github.com/sahanahc6s/linkedin-automation/internal/browser"
	"github.com/sahanahc6s/linkedin-automation/internal/config"
	"github.com/sahanahc6s/linkedin-automation/internal/logger"
	"github.com/sahanahc6s/linkedin-automation/internal/stealth"
)

func main() {
	cfg, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.Logging.Level)
	log.Info("Application started")

	br, err := browser.Launch(cfg, log)
	if err != nil {
		log.Error(err.Error())
		return
	}
	defer br.Close()

	page := br.MustPage("https://example.com")

	stealthEngine := stealth.New(cfg, log)

	log.Info("Demonstrating human-like behavior")
	stealthEngine.Think()
	stealthEngine.RandomScroll(page)

	log.Info("Stealth demo completed")
}
