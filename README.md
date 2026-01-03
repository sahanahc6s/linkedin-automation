# LinkedIn Automation POC (Go + Rod)

**Disclaimer**  
This project is a proof-of-concept created strictly for educational and evaluation purposes.  
It is not intended for production use and does not attempt to bypass platform security mechanisms such as CAPTCHA or 2FA.


## Overview

This project demonstrates a **Go-based browser automation framework** built using the Rod library.  
The focus is on **clean architecture**, **human-like behavior simulation**, and **responsible automation design**, rather than building a full production bot.


## Key Highlights

- Modular Go project structure
- Config-driven behavior using YAML
- Structured logging with log levels
- Browser lifecycle management using Rod
- Human-like behavior abstractions (random delays, scrolling)
- Ethical and safe authentication design (no automated login)


## Project Structure

linkedin-automation/
├── cmd/app # Application entry point
├── internal/
│ ├── browser # Browser initialization & lifecycle
│ ├── stealth # Human-like behavior abstractions
│ ├── auth # Authentication & session design
│ ├── config # Configuration loader
│ ├── logger # Structured logging
│ └── state # (Planned) persistence layer
├── configs/config.yaml # Runtime configuration
├── .env.example
├── go.mod / go.sum
└── README.md


## Configuration

All runtime behavior is controlled via `configs/config.yaml`.

Example configuration:

```yaml
app:
  name: "LinkedIn Automation POC"
  environment: "development"

browser:
  headless: false
  window_width: 1280
  window_height: 800

limits:
  max_connections_per_day: 10
  min_delay_seconds: 5
  max_delay_seconds: 15

logging:
  level: "info"

Stealth & Human-like Behavior

The stealth module demonstrates techniques such as:

Randomized delays to simulate human thinking time

Human-like scrolling behavior

Configurable timing ranges

These behaviors are abstracted into reusable components and can be applied across different automation flows.

Authentication Strategy (Design Only)

Authentication is intentionally not automated.

Design considerations include:

Session reuse via cookies or local storage

Manual login fallback for CAPTCHA or 2FA

Interface-based design for extensibility

Respect for platform security safeguards

This reflects responsible, real-world automation practices.

Demo

The demo uses https://example.com as a neutral target to safely demonstrate:

Browser launch

Human-like scrolling behavior

Structured logging

Graceful shutdown

No interaction with LinkedIn is performed during the demo.