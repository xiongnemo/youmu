package server

import (
	"slices"

	"youmu/shared"
)

const taskPolicyName = "server-task-allowlist"

func allowedTaskTypes() []uint32 {
	return []uint32{
		shared.CMD_TYPE_SHELL,
		shared.CMD_TYPE_EXIT,
		shared.CMD_TYPE_UPLOAD_START,
		shared.CMD_TYPE_DOWNLOAD,
		shared.CMD_TYPE_LS,
		shared.CMD_TYPE_CD,
		shared.CMD_TYPE_PWD,
		shared.CMD_TYPE_MKDIR,
		shared.CMD_TYPE_RM,
		shared.CMD_TYPE_MV,
		shared.CMD_TYPE_PS,
		shared.CMD_TYPE_KILL,
	}
}

func reservedTaskTypes() []uint32 {
	return []uint32{
		shared.CMD_TYPE_SHELL_ANSI,
		shared.CMD_TYPE_SLEEP,
		shared.CMD_TYPE_UPLOAD_CHUNK,
		shared.CMD_TYPE_CANCEL_DOWNLOAD,
		shared.CMD_TYPE_CP,
		shared.CMD_TYPE_INJECT,
		shared.CMD_TYPE_SPAWN,
		shared.CMD_TYPE_SPAWNAS,
		shared.CMD_TYPE_SPAWNU,
		shared.CMD_TYPE_KEYLOGGER_START,
		shared.CMD_TYPE_KEYLOGGER_STOP,
		shared.CMD_TYPE_KEYLOGGER_DUMP,
		shared.CMD_TYPE_SCREENSHOT,
		shared.CMD_TYPE_STEAL_TOKEN,
		shared.CMD_TYPE_MAKE_TOKEN,
		shared.CMD_TYPE_REV2SELF,
		shared.CMD_TYPE_GETSYSTEM,
		shared.CMD_TYPE_HASHDUMP,
		shared.CMD_TYPE_PORTSCAN,
		shared.CMD_TYPE_NET_VIEW,
		shared.CMD_TYPE_JOB_LIST,
		shared.CMD_TYPE_JOB_KILL,
		shared.CMD_TYPE_BOF_EXECUTE,
		shared.CMD_TYPE_INLINE_EXECUTE,
		shared.CMD_TYPE_EXEC_ASM,
		shared.CMD_TYPE_SOCKS_START,
		shared.CMD_TYPE_SOCKS_STOP,
		shared.CMD_TYPE_LINK,
		shared.CMD_TYPE_UNLINK,
		shared.CMD_TYPE_MODE,
	}
}

func isTaskCommandSupported(cmdType uint32) bool {
	return slices.Contains(allowedTaskTypes(), cmdType)
}
