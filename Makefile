# ARA 723 — Débito Técnico
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara723-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara723 demo

grafico:
	./bin/ara723 grafico assets/grafico.svg

serve:
	./bin/ara723 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara723 grafico /tmp/ara723-grafico-check.svg
	diff assets/grafico.svg /tmp/ara723-grafico-check.svg
	./bin/ara723 demo > /dev/null

clean:
	rm -f bin/.ara723-bin
