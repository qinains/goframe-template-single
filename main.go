package main

import (
	_ "goframe-template-single/internal/boot"
	_ "goframe-template-single/internal/packed"

	_ "goframe-template-single/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	// _ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	// When the target is a 32-bit Windows system, the cgo version needs to be used.
	// _ "github.com/gogf/gf/contrib/drivers/sqlitecgo/v2"

	// _ "github.com/gogf/gf/contrib/nosql/redis/v2"

	"github.com/gogf/gf/v2/os/gctx"

	"goframe-template-single/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
