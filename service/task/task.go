package task

import (
	"time"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
)

type Task struct {
	FileInfo   *filev1.FileInfo
	CreateTime time.Time
	ExpireTime time.Time
}
