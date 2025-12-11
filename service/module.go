package service

import (
	"file-service-go/service/driver/module"
	"file-service-go/service/entity"
	"file-service-go/service/manage"
	"file-service-go/service/task"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"service",
	module.Module,
	entity.Module,
	manage.Module,
	task.Module,
)
