# Airport Simulator 2

A reinforcement learning environment for training airport passenger agents using DQN.

## Overview

This simulator models passengers navigating an airport, managing their physiological needs (hunger, thirst, bathroom), and catching their flights. The agents are trained using Deep Q-Networks (DQN) to make decisions about which actions to take.

## Features

- **Graph-based airport maps** with procedural generation
- **13 agent actions**: Progress, Food, Drink, Pee, Poo, Bench, Social, Calm, and emergency ground actions
- **7 tracked needs**: Hunger, Thirst, Pee, Poo, Tired, Social, Panic
- **Agent profiles**: Food preferences, personality traits (introvert, stress-prone, patience)
- **Weather effects**: Temperature, rain, snow affect agent behavior
- **FIFO queues** at POI nodes with realistic wait times
- **Continuous walking** with progress tracking
- **Flight schedules** with gate assignments
- **Curriculum learning** for progressive training difficulty

## Quick Start

```bash
# Build
make build

# Run tests
make test

# Quick training (5 episodes, for testing)
make train-quick

# Full training
make train
```

## CLI Usage

```bash
# Basic training
./bin/train --episodes=200 --agents=64

# Resume from checkpoint
./bin/train --load=./runs/full/qnet_ep_000100.json --episodes=300

# Specific curriculum phase
./bin/train --phase=checkin --episodes=50

# Custom airport
./bin/train --z0w=300 --z1w=400 --gates=12 --checkins=10
```

## Project Structure

```
├── cmd/
│   └── train/          # Training CLI
├── pkg/
│   ├── airport/        # Map generation, pathfinding
│   ├── agent/          # Agent types, actions, needs
│   ├── env/            # Environment simulation
│   ├── nn/             # Neural network, replay buffer
│   ├── config/         # Configuration
│   └── logging/        # Structured logging
└── Makefile
```

## Architecture

### Agent Stages
1. **ToCheckin** - Navigate to check-in desk
2. **ToSecurity** - Pass through security
3. **ToGate** - Reach departure gate
4. **ToPlane** - Board the plane
5. **Done** - Successfully boarded or missed flight

### Actions
| Action | Description | Location |
|--------|-------------|----------|
| Progress | Move to next stage target | Graph path |
| Food | Buy and eat food | Food stall |
| Drink | Buy and drink | Drink stall |
| Pee | Use bathroom (urinal/stall) | WC/Urinal |
| Poo | Use bathroom (stall only) | WC |
| Bench | Rest on bench | Bench |
| Social | Socialize | Social spot |
| Calm | Calm down | Calm spot |
| PeeOnGround | Emergency pee | Current pos |
| PooOnGround | Emergency poo | Current pos |
| SleepOnGround | Emergency sleep | Current pos |
| TalkToPassenger | Chat with nearby agent | Current pos |
| Wait | Wait in place | Current pos |

### Observation Space
- 14 entities (self + 13 action candidates)
- 24 dimensions per entity
- Total: 336 floats

### Network Architecture
```
Input (336) → Dense (256, LeakyReLU) → Dense (256, LeakyReLU) → Dense (192, LeakyReLU) → Output (13)
```

## Training Parameters

| Parameter | Default | Description |
|-----------|---------|-------------|
| episodes | 200 | Training episodes |
| agents | 64 | Agents per episode |
| replay | 20000 | Replay buffer size |
| batch | 64 | Minibatch size |
| gamma | 0.995 | Discount factor |
| eps-start | 0.7 | Initial exploration |
| eps-end | 0.05 | Final exploration |
| lr | 0.0008 | Learning rate |

## Curriculum Learning

Training proceeds through 4 phases:
1. **Checkin** - Only progress/wait, focus on navigation
2. **Security** - Add security checkpoint milestone
3. **Gate** - Add gate milestone
4. **Full** - All actions and need management

## Output Files

- `runs/{name}/qnet_ep_NNNNNN.json` - Model checkpoints
- `runs/{name}/metrics.jsonl` - Episode metrics
- `runs/{name}/trace_ep_NNNNNN.jsonl` - Agent decision traces (if enabled)
- `runs/{name}/summary.json` - Training summary

## License

MIT

