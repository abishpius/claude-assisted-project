# Coding Village Builder

A gamified coding platform where players build and upgrade villages by completing programming challenges.

## 🎮 Game Concept

Players progress through the game by:
- Solving coding challenges to earn XP and resources
- Using resources to build and upgrade village structures
- Training troops for defense and optional PvP raids
- Unlocking new challenges and buildings as they level up

## 🏗️ Architecture

```
Frontend (CLI/Web) <--HTTP--> Go API (Cloud Run) <---> Firestore/Redis
                                     |
                                     |---> Code Challenge Evaluator
                                     |---> Resource Calculator
```

## 📁 Project Structure

```
├── cmd/
│   ├── server/          # Main API server
│   └── cli/             # CLI client for testing
├── internal/
│   ├── api/             # HTTP handlers and routes
│   ├── auth/            # Authentication and JWT
│   ├── models/          # Data models
│   ├── database/        # Database connections
│   ├── game/            # Game logic and calculations
│   └── challenges/      # Challenge evaluation system
├── pkg/
│   └── utils/           # Shared utilities
├── configs/             # Configuration files
└── docs/                # Documentation
```

## 🎯 Core Features

### Game Mechanics
- **XP System**: Gain experience by solving challenges
- **Resource Management**: Wood, Stone, Gold, Food, Energy
- **Village Building**: 10+ building types with upgrades
- **Troop Training**: Multiple troop types including special coding units
- **Progressive Difficulty**: 5 difficulty levels with increasing rewards

### Building Types
- **Resource Buildings**: Lumber Mill, Quarry, Mine, Farm
- **Housing**: Increases population and happiness
- **Military**: Barracks for training troops, Walls/Towers for defense
- **Special**: Code Lab (XP bonuses), Library, Data Center

### Challenge System
- **Multiple Languages**: Go, Python, JavaScript, Java, Rust, C, C++
- **Categories**: Algorithms, Data Structures, Web Dev, Security, Math
- **Evaluation**: Sandboxed code execution with test cases
- **Rewards**: XP and resources based on difficulty and performance

## 🚀 Getting Started

### Prerequisites
1. Install Go (1.21+): https://golang.org/doc/install
2. Install golangci-lint: https://golangci-lint.run/usage/install/

### Installation
```bash
# Clone and setup
git clone <repo>
cd coding-village-builder
go mod tidy

# Run server
go run ./cmd/server

# Run CLI client (in another terminal)
go run ./cmd/cli
```

### Development Commands
```bash
# Build
go build -o bin/server ./cmd/server
go build -o bin/cli ./cmd/cli

# Test
go test ./...
go test -v ./...

# Lint
golangci-lint run
go vet ./...
go fmt ./...
```

## 🎲 Game Balance

### XP Progression
- Beginner: 1x multiplier
- Intermediate: 1.5x multiplier
- Advanced: 2x multiplier
- Expert: 3x multiplier
- Master: 5x multiplier

### Resource Rewards
Challenges provide resources based on difficulty, with special buildings providing bonus multipliers.

## 🔮 Future Features

- Web frontend (React/Next.js)
- Real-time multiplayer raids
- Guild system for team challenges
- Leaderboards and tournaments
- Mobile app
- AI-powered hint system

## 🤝 Contributing

This project is built with a focus on:
- Clean, idiomatic Go code
- Comprehensive testing
- Scalable architecture
- Security best practices

---

**Status**: In Development 🚧

*Keep building, keep coding!* 💻🏘️