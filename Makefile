.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2020-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2020 demo
grafico:
	./bin/ara2020 grafico assets/grafico.svg
serve:
	./bin/ara2020 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2020 grafico /tmp/ara2020-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2020-grafico-check.svg
	./bin/ara2020 demo > /dev/null
	./bin/ara2020 plan exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2020-bin
