.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1776-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1776 demo
grafico:
	./bin/ara1776 grafico assets/grafico.svg
serve:
	./bin/ara1776 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1776 grafico /tmp/ara1776-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1776-grafico-check.svg
	./bin/ara1776 demo > /dev/null
	./bin/ara1776 analyze exemplo/pecas.json > /dev/null
clean:
	rm -f bin/.ara1776-bin
