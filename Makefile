.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1440-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1440 demo
grafico:
	./bin/ara1440 grafico assets/grafico.svg
serve:
	./bin/ara1440 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1440 grafico /tmp/ara1440-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1440-grafico-check.svg
	./bin/ara1440 demo > /dev/null
	./bin/ara1440 log exemplo/registro.json > /dev/null
clean:
	rm -f bin/.ara1440-bin
