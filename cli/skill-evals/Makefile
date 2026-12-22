MODEL ?= claude-sonnet-4-20250514
SKILL ?= ../skills/funneler/SKILL.md
FUNNEL_BIN ?= ../bin/funnel

.PHONY: build eval eval-self-test check-eval-patterns check-skill-drift

build:
	mkdir -p ../bin
	go build -o $(FUNNEL_BIN) ../cmd/funnel

eval: build
	./run --model $(MODEL) --skill $(SKILL) --funnel-bin $(FUNNEL_BIN)

eval-self-test: build
	./run --self-test --skill $(SKILL) --funnel-bin $(FUNNEL_BIN)

check-eval-patterns:
	./run --check-patterns

check-skill-drift: build
	./check-skill-drift
