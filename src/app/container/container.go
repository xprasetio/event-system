package container

import (
	"github.com/sarulabs/di"
	"github.com/xprasetio/event-system/src/config"
	"github.com/xprasetio/event-system/src/domain/event/service"
)

func Build(cfg *config.Config) (di.Container, error) {
	builder, _ := di.NewBuilder()
	//Config
	builder.Add(di.Def{
		Name:  "config",
		Scope: di.App,
		Build: func(ctn di.Container) (interface{}, error) {
			return cfg, nil
		},
	})

	// Event Service
	builder.Add(di.Def{
		Name:  "event_service",
		Scope: di.App,
		Build: func(ctn di.Container) (interface{}, error) {
			//repo nanti kit inject setelah db ada
			return service.NewEventService(nil), nil
		},
	})

	return builder.Build(), nil
}
