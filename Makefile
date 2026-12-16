.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara862-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara862 demo

grafico:
	./bin/ara862 grafico assets/grafico.svg

serve:
	./bin/ara862 serve

assets:
	python3 tools/make_assets.py

check: test
	TMP=$$(mktemp); ./bin/ara862 grafico $$TMP; diff assets/grafico.svg $$TMP; rm -f $$TMP
	./bin/ara862 demo > /dev/null
	./bin/ara862 sistema exemplo/evento.json > /dev/null

clean:
	rm -f bin/.ara862-bin
