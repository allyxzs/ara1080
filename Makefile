.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1080-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1080 demo
grafico:
	./bin/ara1080 grafico assets/grafico.svg
serve:
	./bin/ara1080 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1080 grafico /tmp/ara1080-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1080-grafico-check.svg
	./bin/ara1080 demo > /dev/null
	./bin/ara1080 monitor exemplo/leituras.json > /dev/null
clean:
	rm -f bin/.ara1080-bin
