package main

import (
	"log"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app/commands"
	jsonstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/json_store"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
)

func main() {
	js, err := jsonstore.NewJsonStorage("orders.json")
	if err != nil {
		log.Fatalf("ERROR: INTERNAL_ERROR: cannot init json storage: %s", err)
	}

	defer js.Close()

	cacheCfg := app.DefaultCacheConfig()
	orderCache := mycache.New[string, any](cacheCfg.Size, cacheCfg.TTL)
	orderUC := usecase.NewOrderUseCase(js, orderCache)
	handler := app.NewPVZHandler(js, orderUC)
	cmdSet := commands.InitCommands(handler)
	rootCommand := commands.NewRootCommand(cmdSet)

	app.Run(rootCommand)
}
