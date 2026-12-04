.PHONY: all build build-backend build-frontend test clean train web-dev web-build docker-build docker-run docker-run-args try-curriculum

# Default target
all: build

# Build all (backend + frontend)
build: build-backend build-frontend

# Build Go backend
build-backend:
	go build -o dist/train ./cmd/train

# Build frontend for production
build-frontend:
	cd web && npm install && npm run build

# Run all tests
test:
	timeout 60 go test ./pkg/... -v

# Run tests with coverage
cover:
	go test ./pkg/... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf dist/
	rm -f coverage.out coverage.html
	rm -rf runs/
	rm -rf web/dist web/node_modules

# Quick training run (short episodes for testing)
train-quick: build-backend
	./dist/train --episodes=5 --agents=8 --max-sim-sec=300 --out=./runs/quick

# Full training run
train: build-backend
	./dist/train --episodes=200 --agents=64 --out=./runs/full

# Training with visualization enabled
# Tuned for stability: larger replay, slower eps decay, smoother target updates, lower LR

train-viz: build
	./dist/train \
		--waypoint-mode grid \
		--enable-queues \
		--enable-queue-wait \
		--waypoint-decisions \
		--service-time-mult 0.4 \
		--episodes=300 \
		--agents=64 \
		--replay=300000 \
		--warmup=30000 \
		--eps-start=0.7 --eps-end=0.1 --eps-decay-episodes=250 \
		--target-every=50 \
		--train-every=10 \
		--lr=0.0005 \
		--batch=64 \
		--save-every=25 \
		--walk-path \
		--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
		--min-poi-dist=1 \
		--checkins=16 --securities=16 \
		--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
		--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
		--out=./runs/viz \
		--viz --viz-port=8080 

		# --allow-full-queues \
		# --disable-queue-abandon \

		# --waypoint-mode knn \
		# --episodes=300 \
		# --agents=64 \
		# --replay=400000 \
		# --warmup=30000 \
		# --eps-start=0.7 --eps-end=0.1 --eps-decay-episodes=250 \
		# --target-every=50 \
		# --train-every=10 \
		# --lr=0.0005 \
		# --batch=128 \
		# --save-every=10 \
		# --walk-path \
		# --food0=6 --drink0=6 --food1=8 --drink1=8 \
		# --out=./runs/viz \
		# --viz --viz-port=8080 

# Curriculum training with visualization enabled (serial phases)
# Uses --resume between phases and a shared output folder.
# NOTE: --resume only loads qnet_ep_*.json, so we ensure checkpoints are saved each phase.
train-curriculum-viz: build
	OUT=./runs/curriculum_v1 && \
	echo "=== Curriculum (viz) out=$$OUT ===" && \
	# echo "Clearing previous model data..." && \
	# mkdir -p $$OUT && (rm $$OUT/*.json 2>/dev/null || true) && \
	# echo "Phase 1/5: checkin" && \
	# ./dist/train \
	# 	--waypoint-mode grid \
	# 	--phase=checkin \
	# 	--episodes=30 \
	# 	--agents=64 \
	# 	--max-sim-sec=900 \
	# 	--depart-after-sec=900 \
	# 	--replay=50000 \
	# 	--warmup=1500 \
	# 	--eps-start=0.20 --eps-end=0.10 --eps-decay-episodes=30 \
	# 	--target-every=500 \
	# 	--train-every=10 \
	# 	--lr=0.0005 \
	# 	--batch=64 \
	# 	--save-every=10 \
	# 	--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
	# 	--min-poi-dist=1 \
	# 	--checkins=14 --securities=14 \
	# 	--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
	# 	--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
	# 	--out=$$OUT --viz --viz-port=8080 --walk-path && \
	# echo "Phase 2/5: security" && \
	# ./dist/train \
	# 	--resume \
	# 	--waypoint-mode grid \
	# 	--phase=security \
	# 	--episodes=30 \
	# 	--agents=64 \
	# 	--max-sim-sec=1500 \
	# 	--depart-after-sec=1500 \
	# 	--replay=50000 \
	# 	--warmup=2000 \
	# 	--eps-start=0.20 --eps-end=0.10 --eps-decay-episodes=30 --eps-offset=0 \
	# 	--target-every=500 \
	# 	--train-every=10 \
	# 	--lr=0.0005 \
	# 	--batch=64 \
	# 	--save-every=10 \
	# 	--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
	# 	--min-poi-dist=1 \
	# 	--checkins=14 --securities=14 \
	# 	--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
	# 	--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
	# 	--out=$$OUT --viz --viz-port=8080 --walk-path && \
	# echo "Phase 3/5: gate" && \
	# ./dist/train \
	# 	--resume \
	# 	--waypoint-mode grid \
	# 	--phase=gate \
	# 	--episodes=30 \
	# 	--agents=64 \
	# 	--max-sim-sec=2400 \
	# 	--depart-after-sec=2400 \
	# 	--replay=100000 \
	# 	--warmup=3000 \
	# 	--eps-start=0.40 --eps-end=0.05 --eps-decay-episodes=30 --eps-offset=0 \
	# 	--target-every=500 \
	# 	--train-every=10 \
	# 	--lr=0.0005 \
	# 	--batch=64 \
	# 	--save-every=10 \
	# 	--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
	# 	--min-poi-dist=1 \
	# 	--checkins=10 --securities=10 \
	# 	--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
	# 	--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
	# 	--out=$$OUT --viz --viz-port=8080 --walk-path && \
	# echo "Phase 4/5: full" && \
	# ./dist/train \
	# 	--waypoint-mode grid \
	# 	--resume \
	# 	--phase=full \
	# 	--episodes=350 \
	# 	--agents=64 \
	# 	--max-sim-sec=3600 \
	# 	--depart-after-sec=3600 \
	# 	--replay=200000 \
	# 	--warmup=20000 \
	# 	--eps-start=0.65 --eps-end=0.05 --eps-decay-episodes=300 --eps-offset=0 \
	# 	--target-every=500 \
	# 	--train-every=10 \
	# 	--save-every=10 \
	# 	--lr=0.0005 \
	# 	--batch=64 \
	# 	--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
	# 	--min-poi-dist=1 \
	# 	--checkins=10 --securities=10 \
	# 	--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
	# 	--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
	# 	--out=./runs/curriculum_v1 --viz --viz-port=8080 --walk-path \
	echo "Phase 5/5: full with dest change penalty" && \
	./dist/train \
		--waypoint-mode grid \
		--waypoint-decisions \
		--dest-change-penalty \
		--dest-change-threshold=2 \
		--resume \
		--phase=full \
		--episodes=150 \
		--agents=64 \
		--max-sim-sec=3600 \
		--depart-after-sec=3600 \
		--replay=200000 \
		--warmup=20000 \
		--eps-start=0.35 --eps-end=0.05 --eps-decay-episodes=130 --eps-offset=0 \
		--target-every=500 \
		--train-every=10 \
		--save-every=10 \
		--lr=0.0005 \
		--batch=64 \
		--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
		--min-poi-dist=1 \
		--checkins=10 --securities=10 \
		--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
		--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
		--out=./runs/curriculum_v1 --viz --viz-port=8080 --walk-path

# ./dist/train --episodes=500 --agents=64 \
# 	--replay=500000 \
# 	--eps-start=0.7 --eps-end=0.05 --eps-decay-episodes=150 \
# 	--target-every=500 \
# 	--train-every=10 \
# 	--warmup=20000 \
# 	--lr=0.0005 \
# 	--batch=64 \
# 	--food0=6 --drink0=6 --food1=8 --drink1=8 \
# 	--out=./runs/viz --viz --viz-port=8080 --walk-path
# train-viz: build
# 	./dist/train --episodes=350 --agents=64 \
# 		--replay=50000 \
# 		--eps-start=0.7 --eps-end=0.10 --eps-decay-episodes=250 \
# 		--target-every=500 \
# 		--lr=0.0005 \
# 		--batch=64 \
# 		--max-sim-sec=7200 \
# 		--depart-after-sec=7200 \
# 		--out=./runs/viz --viz --viz-port=8080 --walk-path

# Try the latest trained model from curriculum_v1 (eval mode, no training)
try-curriculum: build
	./dist/train \
		--eval --resume --out=./runs/curriculum_v1 \
		--waypoint-mode grid \
		--waypoint-decisions \
		--episodes=1 \
		--agents=64 \
		--max-sim-sec=3600 \
		--depart-after-sec=3600 \
		--zoutw=5 --zouth=50 --z0w=50 --z1w=50 --height=50 \
		--min-poi-dist=1 \
		--checkins=16 --securities=16 \
		--food0=16 --drink0=16 --wc0=16 --bench0=16 --social0=16 --calm0=16 \
		--food1=16 --drink1=16 --wc1=16 --bench1=16 --social1=16 --calm1=16 \
		--viz --viz-port=8080 --walk-path

# Quick training with visualization
train-quick-viz: build
	./dist/train --episodes=10 --agents=16 --max-sim-sec=600 --out=./runs/quick-viz --viz --viz-port=8080

# Resume training from last checkpoint with visualization
resume-viz: build
	./dist/train --resume --episodes=500 --agents=64 \
		--replay=50000 \
		--eps-start=0.7 --eps-end=0.15 --eps-decay-episodes=250 \
		--target-every=500 \
		--lr=0.0005 \
		--batch=64 \
		--out=./runs/viz --viz --viz-port=8080 --walk-path

# Resume training from last checkpoint (no visualization)
resume: build-backend
	./dist/train --resume --episodes=200 --agents=64 --out=./runs/full

# Start frontend dev server (for development, connects to backend on 8080)
web-dev:
	cd web && npm install && npm run dev

# Build frontend
web-build:
	cd web && npm install && npm run build

# Lint (requires golangci-lint)
lint:
	golangci-lint run ./...

# Format code
fmt:
	go fmt ./...

# Download dependencies
deps:
	go mod download
	go mod tidy
	cd web && npm install

# Run backend with visualization and frontend dev server together (requires two terminals)
# Terminal 1: make train-viz
# Terminal 2: make web-dev

# Docker image name
DOCKER_IMAGE ?= airport-simulator
DOCKER_TAG ?= latest

# Build Docker image (distroless with pre-built static content)
docker-build:
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# Run Docker container with visualization
docker-run:
	docker run --rm -it \
		-p 8080:8080 \
		-v $(PWD)/runs:/app/runs \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

# Run Docker container with custom arguments
# Usage: make docker-run-args ARGS="--episodes=50 --agents=16"
docker-run-args:
	docker run --rm -it \
		-p 8080:8080 \
		-v $(PWD)/runs:/app/runs \
		$(DOCKER_IMAGE):$(DOCKER_TAG) \
		--viz --viz-port=8080 $(ARGS)

help:
	@echo "Available targets:"
	@echo "  build           - Build backend and frontend"
	@echo "  build-backend   - Build Go backend only"
	@echo "  build-frontend  - Build React frontend for production"
	@echo "  train           - Run full training (500 episodes)"
	@echo "  train-quick     - Run quick training (5 episodes)"
	@echo "  train-viz       - Run training with visualization server"
	@echo "  train-quick-viz - Run quick training with visualization"
	@echo "  try-curriculum  - Try latest curriculum_v1 model (eval mode)"
	@echo "  resume          - Resume training from last checkpoint"
	@echo "  resume-viz      - Resume training with visualization"
	@echo "  web-dev         - Start frontend dev server"
	@echo "  web-build       - Build frontend for production"
	@echo "  docker-build    - Build distroless Docker image"
	@echo "  docker-run      - Run Docker container with visualization"
	@echo "  docker-run-args - Run Docker with custom args (ARGS=\"...\")"
	@echo "  test            - Run tests"
	@echo "  clean           - Remove build artifacts"
	@echo "  deps            - Install all dependencies"
	@echo "  help            - Show this help"
