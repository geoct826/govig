package service

import (
	localLog "log"
)

func Logger(ctx *ContextDetail, message string) {
	localLog.Printf("FunctionName: %s, TranID: %s, Message: %s", ctx.FunctionName, ctx.TranID, message)
}
