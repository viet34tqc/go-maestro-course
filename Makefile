.DEFAULT_GOAL := check
MODULES := 01-go-idioms 02-go-project 03-architecture 04-maestro-stack capstone
GO_ENV := GOWORK=off GOTOOLCHAIN=local

.PHONY: check docs format vet test race solutions examples theory-examples exercise-contracts capstone integrations

check: docs format vet test solutions

docs:
	python3 -m unittest discover -s scripts -p 'test_*.py'
	python3 scripts/check_course.py

format:
	python3 scripts/check_course.py --format-only

vet:
	@set -eu; for module in $(MODULES); do \
		(cd "$$module" && env $(GO_ENV) go vet ./...); \
	done

test:
	@set -eu; for module in $(MODULES); do \
		(cd "$$module" && env $(GO_ENV) go test -p 2 -count=1 ./...); \
	done

race:
	@set -eu; for module in $(MODULES); do \
		(cd "$$module" && env $(GO_ENV) go test -p 2 -count=1 -race ./...); \
	done

exercise-contracts:
	python3 scripts/check_exercises.py

solutions:
	python3 scripts/check_solutions.py

examples:
	python3 scripts/run_examples.py

theory-examples:
	python3 scripts/check_theory_examples.py

capstone:
	cd capstone && env $(GO_ENV) go test -p 2 -count=1 -race -timeout 30s ./...

# Library tests can use local test servers. PostgreSQL tests explicitly skip if
# COURSE_DATABASE_DSN is missing; a green target does not prove a database ran.
integrations:
	@set -eu; for module in integrations/database integrations/maestro-stack; do \
		(cd "$$module" && env $(GO_ENV) go test -p 2 -count=1 -v ./...); \
	done
