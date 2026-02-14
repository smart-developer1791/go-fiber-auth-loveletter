# 💌 Love Letter Auth ~ Unfolding Animation

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-v2.52-00ACD7?style=for-the-badge&logo=go&logoColor=white)](https://gofiber.io/)
[![GSAP](https://img.shields.io/badge/GSAP-3.12-88CE02?style=for-the-badge&logo=greensock&logoColor=white)](https://greensock.com/gsap/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-3.0-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)](https://alpinejs.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)](https://github.com/glebarez/sqlite)
[![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)](https://render.com/deploy)

> 📜 Animated love letter authentication with GSAP seal-breaking animation, paper unfolding effects, ink bottle password strength, and typewriter text. Single-page experience. Valentine's Day 2025.

## ✨ Features

### Animation Effects
- 🔴 **Wax Seal Breaking** — GSAP crack animation on seal click
- 📜 **Letter Unfolding** — 3D rotation perspective unfold
- ✍️ **Typewriter Text** — Greeting appears letter by letter
- 🖋️ **Ink Bottle Strength** — SVG ink level shows password strength
- ✒️ **Quill Animation** — Writing feather moves when typing
- 📄 **Paper Texture** — SVG noise + gradient for aged paper
- 🌹 **Floating Petals** — Ambient rose petal decorations

### Functionality
- ✅ **Real-time Validation** — Instant field checking with debounce
- ☑️ **Remember Me** — Server-side session TTL: 30 days vs 1 day default
- 📱 **Phone Formatting** — Auto US format as you type
- 🔐 **Confirm Password** — Match validation in real-time
- ✏️ **Profile Editing** — Update email, phone, password
- 🍪 **Session Auth** — HTTP-only cookies (+ Secure on HTTPS)
- 💾 **Pure Go SQLite** — No CGO required

### Single Page Architecture
- All views in one `index.html`
- Alpine.js state management
- GSAP transitions between states
- No page reloads

## 🎬 Animation Flow

```text
[Sealed Envelope] 
    ↓ click seal
[Wax Cracks Animation]
    ↓ seal explodes
[Letter Unfolds (3D)]
    ↓ content fades in
[Login/Register Form]
    ↓ success
[Dashboard View]
    ↓ logout
[Letter Folds Back]
    ↓ 
[Sealed Envelope]
```

## 🚀 Quick Start

Clone and run:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-loveletter
cd go-fiber-auth-loveletter
```

Initialize and start:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000) 💌

## 🔑 Demo Account

| Field | Value |
|-------|-------|
| Email | `beloved@loveletter.heart` |
| Password | `love2025` |
| Phone | `+1 (214) 214-2025` |

## 🛠 Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.21+, Fiber v2, GORM |
| Database | SQLite (Pure Go, no CGO) |
| Animation | GSAP 3.12 |
| Frontend | Alpine.js 3.x, Tailwind CSS |
| Fonts | Caveat, EB Garamond |
| Auth | bcrypt + cookies |

## 📁 Structure

```text
go-fiber-auth-loveletter/
├── main.go              # All handlers
├── go.mod               # Dependencies
├── render.yaml          # Deploy config
├── .gitignore
├── README.md
└── templates/
    └── index.html       # Single page app
```

## 🌐 API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Single page app |
| POST | `/api/login` | Authenticate |
| POST | `/api/register` | Create account |
| POST | `/api/validate` | Field validation |
| GET | `/api/user` | Get current user |
| PUT | `/api/user` | Update profile |
| POST | `/api/logout` | End session |
| GET | `/api/check-session` | Verify auth |

## 🎨 Password Strength (Ink Bottle)

| Level | Visual | Description |
|-------|--------|-------------|
| 0 | Empty bottle | No input |
| 1 | 25% ink | < 6 chars |
| 2 | 50% ink | 6+ chars |
| 3 | 75% ink | Mixed case |
| 4 | Full bottle | + numbers + symbols |

## 💕 Valentine's Day 2025

Created with love for Valentine's Day 2025. The letter metaphor represents the timeless tradition of expressing love through written words.

> *"A letter is a soul, so faithful an echo of the speaking voice."*
> — Alphonse de Lamartine

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
