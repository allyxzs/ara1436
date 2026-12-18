.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1436-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1436 demo
grafico:
	./bin/ara1436 grafico assets/grafico.svg
serve:
	./bin/ara1436 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1436 grafico /tmp/ara1436-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1436-grafico-check.svg
	./bin/ara1436 demo > /dev/null
	./bin/ara1436 calc exemplo/massas.json > /dev/null
clean:
	rm -f bin/.ara1436-bin
