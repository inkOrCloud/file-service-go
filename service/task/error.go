package task

import "fmt"

type ExistsError struct {
	FileInfoId int64
}

func (e ExistsError) Error() string {
	return "file info already exists, file id:" + fmt.Sprint(e.FileInfoId)
}
