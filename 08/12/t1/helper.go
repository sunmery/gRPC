package helper

import "encoding/gob"

type Args struct {
	X int
	Y int
}

func init() {
	gob.Register(&Args{}) // 包被导入时自动执行
}
