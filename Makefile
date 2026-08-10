.PHONY: api web dev gen test

export GOPROXY := https://goproxy.cn,direct

api:
	pnpm --filter @fruit-music/api dev

web:
	pnpm --filter @fruit-music/web dev

dev: api

gen:
	go run ./tools/portgen -src ../api-enhanced/module -out ./services/api/internal/module

test:
	cd services/api && go test ./internal/crypto/
