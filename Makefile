.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1224-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1224 demo
grafico:
	./bin/ara1224 grafico assets/grafico.svg
serve:
	./bin/ara1224 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1224 grafico /tmp/ara1224-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1224-grafico-check.svg
	./bin/ara1224 demo > /dev/null
	./bin/ara1224 simulate exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1224-bin
