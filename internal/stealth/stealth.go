package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"

	"github.com/sahanahc6s/linkedin-automation/internal/config"
	"github.com/sahanahc6s/linkedin-automation/internal/logger"
)

type Stealth struct {
	cfg *config.Config
	log *logger.Logger
}

func New(cfg *config.Config, log *logger.Logger) *Stealth {
	rand.Seed(time.Now().UnixNano())
	return &Stealth{
		cfg: cfg,
		log: log,
	}
}

// RandomDelay simulates human thinking time
func (s *Stealth) RandomDelay() {
	delay := rand.Intn(
		s.cfg.Limits.MaxDelaySeconds-s.cfg.Limits.MinDelaySeconds+1,
	) + s.cfg.Limits.MinDelaySeconds

	s.log.Debug("Sleeping for " + time.Duration(delay).String())
	time.Sleep(time.Duration(delay) * time.Second)
}

/// RandomScroll simulates human scrolling behavior
func (s *Stealth) RandomScroll(page *rod.Page) {
	scrolls := rand.Intn(3) + 1

	for i := 0; i < scrolls; i++ {
		page.MustEval(`() => {
			window.scrollBy(0, Math.floor(Math.random() * 400) + 200);
		}`)

		time.Sleep(time.Duration(rand.Intn(1000)+500) * time.Millisecond)
	}
}


// Think simulates idle thinking
func (s *Stealth) Think() {
	s.RandomDelay()
}
