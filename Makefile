.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara604-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara604 demo

grafico:
	./bin/ara604 grafico assets/grafico.svg

serve:
	./bin/ara604 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara604 grafico /tmp/ara604-grafico-check.svg
	diff assets/grafico.svg /tmp/ara604-grafico-check.svg
	./bin/ara604 demo > /dev/null

clean:
	rm -f bin/.ara604-bin
