package manage

import (
	"file-service-go/service/driver"
	"file-service-go/service/entity"
	"file-service-go/service/task"
	"file-service-go/util/provider"
	"log/slog"

	"github.com/bwmarrin/snowflake"
	"github.com/go-kratos/kratos/v2/config"
	"go.uber.org/fx"
)

type StarterParam struct {
	fx.In
	Config        config.Config `name:"file_service_config"`
	TaskService   provider.Provider[*task.Service]
	EntityService provider.Provider[*entity.Service]
	FileDriver    provider.Provider[driver.FileManagerDriver]
}

const SnowFlakeNodeIdKey = "snowflake_node_id"

func Starter(param StarterParam) *FileManageService {
	slog.Info("manage service starter called")
	value := param.Config.Value(SnowFlakeNodeIdKey)
	nodeId, err := value.Int()
	if err != nil {
		slog.Error("manage service starter fail, failed to get snowflake node id from config", "error", err)
		panic(err)
	}
	snowflakeNode, err := snowflake.NewNode(nodeId)
	service := &FileManageService{
		entityService: param.EntityService,
		taskService:   param.TaskService,
		fileDriver:    param.FileDriver,
		snowflakeNode: snowflakeNode,
	}
	if err != nil {
		slog.Error("manage service starter fail, failed to create snowflake node", "error", err)
		panic(err)
	}
	return service
}
