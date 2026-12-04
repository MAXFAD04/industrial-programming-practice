.PHONY: test bench build
build:
	mkdir -p bin artifacts
	go build -o bin/pprof-lab ./cmd/api
	go build -o bin/load ./cmd/load
test:
	go test ./... -v
bench:
	go test ./internal/work -run '^$$' -bench '^BenchmarkFib(Fast)?$$' -benchmem -benchtime=1s -count=5 -cpu=1
